// Package mcpserver is an MCP server (stdio) that lets AI agents upload
// screenshots to an imgdd instance through its HTTP API. It runs next to the
// agent, so it can read the screenshot files the agent saved, and talks to
// imgdd like any other API client: it needs only the instance's URL and,
// for albums, an API key.
//
// It deliberately imports nothing from the rest of imgdd, so its binary
// stays small and installs without the server's dependencies.
package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// maxFileBytes caps how much of a file is read for upload. The instance
// enforces its own, usually lower, limit; this only keeps a huge file from
// being read into memory.
const maxFileBytes = 64 << 20

// uploadableTypes are the image types imgdd accepts, as detected from a
// file's content, with the extensions imgdd itself maps to that type. The
// first is the one a file of that type gets when its name has none of them.
// Only these are kept: the server decides a name's type from its own MIME
// table, which may not know extensions this machine does, such as .jfif.
var uploadableTypes = map[string][]string{
	"image/png":  {".png"},
	"image/jpeg": {".jpg", ".jpeg"},
	"image/gif":  {".gif"},
	"image/webp": {".webp"},
	"image/bmp":  {".bmp"},
}

// Config is what the server needs to reach imgdd.
type Config struct {
	// BaseURL is the instance's URL, such as https://imgdd.example.com.
	BaseURL *url.URL
	// APIKey is sent as a bearer token; "" for anonymous uploads, which
	// cannot use albums.
	APIKey string
	// HTTPClient defaults to a client with a timeout.
	HTTPClient *http.Client
	// UserAgent identifies the server to imgdd.
	UserAgent string
}

// ConfigFromEnv reads IMGDD_URL and IMGDD_API_KEY. An API key is only sent
// over HTTPS, or plain HTTP to the local machine, unless IMGDD_ALLOW_HTTP is
// "1": over plain HTTP anyone on the network path could read it.
func ConfigFromEnv(getenv func(string) string) (*Config, error) {
	raw := strings.TrimSpace(getenv("IMGDD_URL"))
	if raw == "" {
		return nil, errors.New("IMGDD_URL is not set: set it to your imgdd instance's URL, such as https://imgdd.example.com")
	}
	base, err := url.Parse(raw)
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") || base.Host == "" {
		return nil, fmt.Errorf("IMGDD_URL must be an http or https URL, such as https://imgdd.example.com; got %q", raw)
	}
	base.RawQuery = ""
	base.Fragment = ""
	apiKey := strings.TrimSpace(getenv("IMGDD_API_KEY"))
	if apiKey != "" && base.Scheme == "http" && !isLoopback(base.Hostname()) && getenv("IMGDD_ALLOW_HTTP") != "1" {
		return nil, errors.New("IMGDD_URL uses plain http, which would send IMGDD_API_KEY unencrypted; use https, or set IMGDD_ALLOW_HTTP=1 if the network is trusted")
	}
	return &Config{BaseURL: base, APIKey: apiKey}, nil
}

func isLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// apiError is an error answered by the API, with its stable code.
type apiError struct {
	Status  int
	Code    string
	Message string
}

func (e *apiError) Error() string {
	return fmt.Sprintf("imgdd refused the request (%s): %s", e.Code, e.Message)
}

// client calls imgdd's HTTP API.
type client struct {
	config *Config
	http   *http.Client
}

func newClient(config *Config) *client {
	httpClient := &http.Client{Timeout: 2 * time.Minute}
	if config.HTTPClient != nil {
		copied := *config.HTTPClient
		httpClient = &copied
	}
	// Redirects are not followed: Go's client would resend the API key on a
	// same-host redirect from https to http, and turn the POST into a GET.
	httpClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return fmt.Errorf("imgdd redirected the request to %s; set IMGDD_URL to the address it should use", req.URL.Redacted())
	}
	return &client{config: config, http: httpClient}
}

// statusError is a response with an unexpected status that carries no API
// error.
type statusError struct {
	Status string
}

func (e *statusError) Error() string {
	return fmt.Sprintf("imgdd answered %s; is IMGDD_URL right?", e.Status)
}

func (c *client) endpoint(intention string) string {
	return c.config.BaseURL.JoinPath("api", "v1", intention).String()
}

// post sends body to an API intention and decodes the response into dest.
// It returns the API's error when the response is one, and a *statusError
// for any other response whose status is not 2xx, after still decoding it
// into dest when it is JSON, since createImages reports a failed image in
// its results with an error status.
func (c *client) post(ctx context.Context, intention string, contentType string, body io.Reader, dest any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint(intention), body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", contentType)
	if c.config.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	}
	if c.config.UserAgent != "" {
		req.Header.Set("User-Agent", c.config.UserAgent)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("could not reach imgdd at %s: %w", c.config.BaseURL, err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return fmt.Errorf("could not read imgdd's response: %w", err)
	}
	var envelope struct {
		Error *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(data, &envelope) != nil {
		return fmt.Errorf("imgdd answered %s with a response that is not JSON; is IMGDD_URL right?", res.Status)
	}
	if envelope.Error != nil {
		return &apiError{Status: res.StatusCode, Code: envelope.Error.Code, Message: envelope.Error.Message}
	}
	decodeErr := json.Unmarshal(data, dest)
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return &statusError{Status: res.Status}
	}
	if decodeErr != nil {
		return fmt.Errorf("could not read imgdd's response: %w", decodeErr)
	}
	return nil
}

// Album is an album as createAlbum returns it.
type Album struct {
	ID    string `json:"id"`
	URL   string `json:"url"`
	Title string `json:"title"`
}

func (c *client) createAlbum(ctx context.Context, title string) (*Album, error) {
	if c.config.APIKey == "" {
		return nil, errors.New("creating an album needs an API key: set IMGDD_API_KEY")
	}
	body, err := json.Marshal(map[string]string{"title": title})
	if err != nil {
		return nil, err
	}
	var out struct {
		Album Album `json:"album"`
	}
	if err := c.post(ctx, "createAlbum", "application/json", bytes.NewReader(body), &out); err != nil {
		return nil, err
	}
	if out.Album.ID == "" || out.Album.URL == "" {
		return nil, errors.New("imgdd's answer has no album id or url; is IMGDD_URL right?")
	}
	return &out.Album, nil
}

// Image is an uploaded image as createImages returns it.
type Image struct {
	ID        string     `json:"id"`
	Filename  string     `json:"filename"`
	URL       string     `json:"url"`
	PageURL   string     `json:"pageUrl"`
	Width     int        `json:"width"`
	Height    int        `json:"height"`
	ExpiresAt *time.Time `json:"expiresAt"`
	Caption   *string    `json:"caption"`
	AlbumURL  *string    `json:"albumUrl"`
}

// uploadOptions are createImages' optional fields.
type uploadOptions struct {
	Album     string
	Caption   string
	ExpiresIn int
}

// readImageFile reads the image at path and returns its content and the
// file name to upload it as. Only images are read in full and sent: a file
// whose content is not an image of a type imgdd accepts is refused before
// anything leaves the machine, so the tool cannot be used to upload
// arbitrary files.
func readImageFile(path string) ([]byte, string, error) {
	path = filepath.Clean(path)
	info, err := os.Stat(path)
	if err != nil {
		return nil, "", fmt.Errorf("cannot read %s: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return nil, "", fmt.Errorf("%s is not a regular file", path)
	}
	if info.Size() > maxFileBytes {
		return nil, "", fmt.Errorf("%s is %d bytes, more than the %d this tool uploads", path, info.Size(), maxFileBytes)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, "", fmt.Errorf("cannot read %s: %w", path, err)
	}
	defer f.Close()
	head := make([]byte, 512)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return nil, "", fmt.Errorf("cannot read %s: %w", path, err)
	}
	if n == 0 {
		return nil, "", fmt.Errorf("%s is empty", path)
	}
	detected := http.DetectContentType(head[:n])
	exts, ok := uploadableTypes[detected]
	if !ok {
		return nil, "", fmt.Errorf("%s is not a PNG, JPEG, GIF, WebP or BMP image (its content looks like %s); only images can be uploaded", path, detected)
	}
	rest, err := io.ReadAll(io.LimitReader(f, maxFileBytes))
	if err != nil {
		return nil, "", fmt.Errorf("cannot read %s: %w", path, err)
	}
	return append(head[:n], rest...), uploadName(filepath.Base(path), exts), nil
}

// uploadName returns the name to upload a file as. imgdd requires a
// multipart file name's extension to match the content, so a name keeps its
// extension only if it is one of exts, the extensions imgdd knows for the
// content's type. Otherwise the first of exts replaces it, or is added when
// the name has none.
func uploadName(name string, exts []string) string {
	current := filepath.Ext(name)
	for _, ext := range exts {
		if strings.EqualFold(current, ext) {
			return name
		}
	}
	if current == "" || mimeTypeOf(current) == "" {
		// No extension, or a part of the name like "v1.2": keep it.
		return name + exts[0]
	}
	return strings.TrimSuffix(name, current) + exts[0]
}

func mimeTypeOf(ext string) string {
	mediaType, _, _ := mime.ParseMediaType(mime.TypeByExtension(strings.ToLower(ext)))
	return mediaType
}

func (c *client) uploadImage(ctx context.Context, path string, opts uploadOptions) (*Image, error) {
	if opts.Album != "" && c.config.APIKey == "" {
		return nil, errors.New("uploading into an album needs an API key: set IMGDD_API_KEY")
	}
	if opts.ExpiresIn < 0 {
		return nil, fmt.Errorf("expires_in must be a positive number of seconds, not %d", opts.ExpiresIn)
	}
	content, name, err := readImageFile(path)
	if err != nil {
		return nil, err
	}
	// Multipart rather than a raw body: fields in the body stay out of the
	// URL, which proxies may log, and the album id opens the album.
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	fields := [][2]string{{"album", opts.Album}, {"caption", opts.Caption}}
	if opts.ExpiresIn > 0 {
		fields = append(fields, [2]string{"expires_in", strconv.Itoa(opts.ExpiresIn)})
	}
	for _, field := range fields {
		if field[1] == "" {
			continue
		}
		if err := form.WriteField(field[0], field[1]); err != nil {
			return nil, err
		}
	}
	part, err := form.CreateFormFile("image", name)
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(content); err != nil {
		return nil, err
	}
	if err := form.Close(); err != nil {
		return nil, err
	}
	var out struct {
		Results []struct {
			Image *Image `json:"image"`
			Error *struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		} `json:"results"`
	}
	// A request-level failure (bad album, rate limit) comes back as an error
	// envelope; a failed image as an error in its result, with the status of
	// that error.
	err = c.post(ctx, "createImages", form.FormDataContentType(), &body, &out)
	var statusErr *statusError
	if errors.As(err, &statusErr) && len(out.Results) == 1 && out.Results[0].Error != nil {
		err = nil
	}
	if err != nil {
		return nil, err
	}
	if len(out.Results) != 1 {
		return nil, fmt.Errorf("imgdd answered with %d results for one image", len(out.Results))
	}
	result := out.Results[0]
	if result.Error != nil {
		return nil, &apiError{Code: result.Error.Code, Message: result.Error.Message}
	}
	if result.Image == nil {
		return nil, errors.New("imgdd answered without the uploaded image")
	}
	return result.Image, nil
}
