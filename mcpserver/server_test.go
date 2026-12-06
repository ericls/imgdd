package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

func pngFile(t *testing.T, dir, name string) string {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 3))))
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, buf.Bytes(), 0o600))
	return path
}

func TestConfigFromEnv(t *testing.T) {
	env := func(vars map[string]string) func(string) string {
		return func(key string) string { return vars[key] }
	}
	for name, tc := range map[string]struct {
		vars    map[string]string
		wantErr string
		wantURL string
	}{
		"no url":             {map[string]string{}, "IMGDD_URL is not set", ""},
		"not a url":          {map[string]string{"IMGDD_URL": "imgdd.example.com"}, "must be an http or https URL", ""},
		"other scheme":       {map[string]string{"IMGDD_URL": "ftp://imgdd.example.com"}, "must be an http or https URL", ""},
		"https":              {map[string]string{"IMGDD_URL": "https://imgdd.example.com/", "IMGDD_API_KEY": "k"}, "", "https://imgdd.example.com/"},
		"http without key":   {map[string]string{"IMGDD_URL": "http://imgdd.example.com"}, "", "http://imgdd.example.com"},
		"http with key":      {map[string]string{"IMGDD_URL": "http://imgdd.example.com", "IMGDD_API_KEY": "k"}, "unencrypted", ""},
		"http allowed":       {map[string]string{"IMGDD_URL": "http://imgdd.lan", "IMGDD_API_KEY": "k", "IMGDD_ALLOW_HTTP": "1"}, "", "http://imgdd.lan"},
		"http to localhost":  {map[string]string{"IMGDD_URL": "http://localhost:8000", "IMGDD_API_KEY": "k"}, "", "http://localhost:8000"},
		"http to loopback":   {map[string]string{"IMGDD_URL": "http://127.0.0.1:8000", "IMGDD_API_KEY": "k"}, "", "http://127.0.0.1:8000"},
		"query is dropped":   {map[string]string{"IMGDD_URL": "https://imgdd.example.com/?x=1#y"}, "", "https://imgdd.example.com/"},
		"served from a path": {map[string]string{"IMGDD_URL": "https://example.com/imgdd"}, "", "https://example.com/imgdd"},
	} {
		config, err := ConfigFromEnv(env(tc.vars))
		if tc.wantErr != "" {
			require.ErrorContains(t, err, tc.wantErr, name)
			continue
		}
		require.NoError(t, err, name)
		require.Equal(t, tc.wantURL, config.BaseURL.String(), name)
	}
}

func TestUploadName(t *testing.T) {
	png := uploadableTypes["image/png"]
	for name, want := range map[string]string{
		"shot.png":   "shot.png",
		"SHOT.PNG":   "SHOT.PNG",
		"shot":       "shot.png",
		"shot.jpg":   "shot.png",
		"shot.txt":   "shot.png",
		"step.2.png": "step.2.png",
		// ".2" is not an extension any type uses: keep it as part of the name.
		"v1.2": "v1.2.png",
	} {
		require.Equal(t, want, uploadName(name, png), name)
	}
	jpeg := uploadableTypes["image/jpeg"]
	require.Equal(t, "photo.jpeg", uploadName("photo.jpeg", jpeg))
	require.Equal(t, "photo.JPG", uploadName("photo.JPG", jpeg))
	// Extensions this machine may map to JPEG but imgdd's server does not
	// know are replaced (or kept as part of the name where unknown here).
	for _, name := range []string{"photo.jfif", "photo.jpe", "photo.pjpeg"} {
		require.Regexp(t, `^photo(\.jfif|\.jpe|\.pjpeg)?\.jpg$`, uploadName(name, jpeg), name)
	}
}

func TestResolvePath(t *testing.T) {
	home, err := os.UserHomeDir()
	require.NoError(t, err)
	wd, err := os.Getwd()
	require.NoError(t, err)
	for path, want := range map[string]string{
		"~":               home,
		"~/Desktop/a.png": filepath.Join(home, "Desktop", "a.png"),
		"/tmp/a.png":      "/tmp/a.png",
		"shots/a.png":     filepath.Join(wd, "shots", "a.png"),
		"~other/a.png":    filepath.Join(wd, "~other", "a.png"),
		"./~/a.png":       filepath.Join(wd, "~", "a.png"),
	} {
		got, err := resolvePath(path)
		require.NoError(t, err, path)
		require.Equal(t, want, got, path)
	}
}

func TestReadImageFile(t *testing.T) {
	dir := t.TempDir()
	content, name, err := readImageFile(pngFile(t, dir, "screen"))
	require.NoError(t, err)
	require.Equal(t, "screen.png", name)
	require.True(t, bytes.HasPrefix(content, []byte("\x89PNG")))

	secret := filepath.Join(dir, "id_ed25519")
	require.NoError(t, os.WriteFile(secret, []byte("-----BEGIN OPENSSH PRIVATE KEY-----\n"), 0o600))
	_, _, err = readImageFile(secret)
	require.ErrorContains(t, err, "only images can be uploaded")

	svg := filepath.Join(dir, "logo.svg")
	require.NoError(t, os.WriteFile(svg, []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), 0o600))
	_, _, err = readImageFile(svg)
	require.ErrorContains(t, err, "only images can be uploaded")

	empty := filepath.Join(dir, "empty.png")
	require.NoError(t, os.WriteFile(empty, nil, 0o600))
	_, _, err = readImageFile(empty)
	require.ErrorContains(t, err, "is empty")

	_, _, err = readImageFile(dir)
	require.ErrorContains(t, err, "not a regular file")
	_, _, err = readImageFile(filepath.Join(dir, "missing.png"))
	require.ErrorContains(t, err, "cannot read")
}

// fakeAPI records requests to an imgdd API and answers with canned
// responses.
type fakeAPI struct {
	mu       sync.Mutex
	requests []recordedRequest
	respond  func(r *http.Request) (int, any)
}

type recordedRequest struct {
	Path          string
	Authorization string
	UserAgent     string
	ContentType   string
	JSON          map[string]string
	Fields        map[string][]string
	Filename      string
	FileBytes     int
}

func (f *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rec := recordedRequest{
		Path:          r.URL.Path,
		Authorization: r.Header.Get("Authorization"),
		UserAgent:     r.Header.Get("User-Agent"),
		ContentType:   r.Header.Get("Content-Type"),
	}
	if strings.HasPrefix(rec.ContentType, "multipart/") {
		if err := r.ParseMultipartForm(1 << 20); err == nil {
			rec.Fields = r.MultipartForm.Value
			if files := r.MultipartForm.File["image"]; len(files) == 1 {
				rec.Filename = files[0].Filename
				rec.FileBytes = int(files[0].Size)
			}
		}
	} else {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &rec.JSON)
	}
	f.mu.Lock()
	f.requests = append(f.requests, rec)
	f.mu.Unlock()
	status, body := f.respond(r)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func (f *fakeAPI) last(t *testing.T) recordedRequest {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	require.NotEmpty(t, f.requests)
	return f.requests[len(f.requests)-1]
}

func (f *fakeAPI) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.requests)
}

func connect(t *testing.T, api *fakeAPI, apiKey string) *mcp.ClientSession {
	t.Helper()
	server := httptest.NewServer(api)
	t.Cleanup(server.Close)
	base, err := url.Parse(server.URL + "/imgdd")
	require.NoError(t, err)
	mcpServer := NewServer(&Config{BaseURL: base, APIKey: apiKey}, "test")
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	ctx := context.Background()
	serverSession, err := mcpServer.Connect(ctx, serverTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { serverSession.Close() })
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { session.Close() })
	return session
}

func callTool(t *testing.T, session *mcp.ClientSession, name string, args map[string]any) (*mcp.CallToolResult, map[string]any, string) {
	t.Helper()
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	require.NoError(t, err)
	var text []string
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			text = append(text, tc.Text)
		}
	}
	var structured map[string]any
	if res.StructuredContent != nil {
		data, err := json.Marshal(res.StructuredContent)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(data, &structured))
	}
	return res, structured, strings.Join(text, "\n")
}

func TestTools(t *testing.T) {
	api := &fakeAPI{respond: func(r *http.Request) (int, any) {
		switch r.URL.Path {
		case "/imgdd/api/v1/createAlbum":
			return 200, map[string]any{"album": map[string]any{"id": "ALBUM1", "url": "https://imgdd.example.com/albums/ALBUM1", "title": "Fix login"}}
		case "/imgdd/api/v1/createImages":
			if r.FormValue("album") == "missing" {
				return 404, map[string]any{"error": map[string]any{"code": "album_not_found", "message": "Album not found"}}
			}
			if r.FormValue("caption") == "too big" {
				return 400, map[string]any{"results": []any{map[string]any{"filename": "a.png", "error": map[string]any{"code": "file_too_large", "message": "File too large"}}}}
			}
			caption := r.FormValue("caption")
			return 200, map[string]any{"results": []any{map[string]any{"filename": "a.png", "image": map[string]any{
				"id": "IMG1", "url": "https://img.example.com/IMG1.png", "pageUrl": "https://imgdd.example.com/images/IMG1",
				"width": 4, "height": 3, "expiresAt": "2026-12-07T10:00:00Z", "caption": caption,
				"albumUrl": "https://imgdd.example.com/albums/ALBUM1",
			}}}}
		}
		return 404, map[string]any{"error": map[string]any{"code": "not_found", "message": "no"}}
	}}
	session := connect(t, api, "secret-key")
	dir := t.TempDir()
	shot := pngFile(t, dir, "after fix")

	t.Run("lists both tools with schemas", func(t *testing.T) {
		res, err := session.ListTools(context.Background(), nil)
		require.NoError(t, err)
		names := map[string]*mcp.Tool{}
		for _, tool := range res.Tools {
			names[tool.Name] = tool
		}
		require.Len(t, names, 2)
		schema, err := json.Marshal(names["upload_screenshot"].InputSchema)
		require.NoError(t, err)
		require.Contains(t, string(schema), `"required":["path"]`)
		require.NotNil(t, names["create_album"].OutputSchema)
		require.NotEmpty(t, session.InitializeResult().Instructions)
	})

	t.Run("create_album", func(t *testing.T) {
		res, out, text := callTool(t, session, "create_album", map[string]any{"title": "  Fix login  "})
		require.False(t, res.IsError, text)
		require.Equal(t, "ALBUM1", out["id"])
		require.Equal(t, "https://imgdd.example.com/albums/ALBUM1", out["url"])
		require.Contains(t, text, "https://imgdd.example.com/albums/ALBUM1")
		req := api.last(t)
		require.Equal(t, "/imgdd/api/v1/createAlbum", req.Path)
		require.Equal(t, "Bearer secret-key", req.Authorization)
		require.Equal(t, "imgdd-mcp/test", req.UserAgent)
		require.Equal(t, "application/json", req.ContentType)
		require.Equal(t, map[string]string{"title": "Fix login"}, req.JSON)
	})

	t.Run("upload_screenshot", func(t *testing.T) {
		res, out, text := callTool(t, session, "upload_screenshot", map[string]any{
			"path": shot, "album": "ALBUM1", "caption": "step 2: after the fix", "expires_in": 3600,
		})
		require.False(t, res.IsError, text)
		require.Equal(t, "IMG1", out["id"])
		require.Equal(t, "https://imgdd.example.com/images/IMG1", out["page_url"])
		require.Equal(t, "https://imgdd.example.com/albums/ALBUM1", out["album_url"])
		require.Equal(t, "step 2: after the fix", out["caption"])
		require.Equal(t, "2026-12-07T10:00:00Z", out["expires_at"])
		require.Contains(t, text, "https://imgdd.example.com/images/IMG1")
		req := api.last(t)
		require.Equal(t, "/imgdd/api/v1/createImages", req.Path)
		require.Equal(t, "Bearer secret-key", req.Authorization)
		// The name gets the extension of its content, which imgdd requires.
		require.Equal(t, "after fix.png", req.Filename)
		require.Positive(t, req.FileBytes)
		require.Equal(t, map[string][]string{
			"album": {"ALBUM1"}, "caption": {"step 2: after the fix"}, "expires_in": {"3600"},
		}, req.Fields)

		// Optional fields left out are not sent.
		res, _, text = callTool(t, session, "upload_screenshot", map[string]any{"path": shot})
		require.False(t, res.IsError, text)
		require.Empty(t, api.last(t).Fields)
	})

	t.Run("relative paths resolve against the working directory", func(t *testing.T) {
		t.Chdir(dir)
		res, _, text := callTool(t, session, "upload_screenshot", map[string]any{"path": "after fix"})
		require.False(t, res.IsError, text)
		require.Equal(t, "after fix.png", api.last(t).Filename)
	})

	t.Run("errors are tool errors the agent can read", func(t *testing.T) {
		res, _, text := callTool(t, session, "upload_screenshot", map[string]any{"path": shot, "album": "missing"})
		require.True(t, res.IsError)
		require.Contains(t, text, "album_not_found")
		res, _, text = callTool(t, session, "upload_screenshot", map[string]any{"path": shot, "caption": "too big"})
		require.True(t, res.IsError)
		require.Contains(t, text, "file_too_large")
		res, _, text = callTool(t, session, "upload_screenshot", map[string]any{})
		require.True(t, res.IsError, text)
		before := api.count()
		res, _, text = callTool(t, session, "upload_screenshot", map[string]any{"path": shot, "expires_in": -1})
		require.True(t, res.IsError)
		require.Contains(t, text, "expires_in must be a positive number")
		require.Equal(t, before, api.count())
	})

	t.Run("files that are not images never leave the machine", func(t *testing.T) {
		secret := filepath.Join(dir, ".env")
		require.NoError(t, os.WriteFile(secret, []byte("API_TOKEN=hunter2\n"), 0o600))
		before := api.count()
		res, _, text := callTool(t, session, "upload_screenshot", map[string]any{"path": secret})
		require.True(t, res.IsError)
		require.Contains(t, text, "only images can be uploaded")
		require.Equal(t, before, api.count())
	})
}

func TestToolsWithoutAPIKey(t *testing.T) {
	api := &fakeAPI{respond: func(r *http.Request) (int, any) {
		return 200, map[string]any{"results": []any{map[string]any{"image": map[string]any{"id": "IMG2", "url": "u", "pageUrl": "p"}}}}
	}}
	session := connect(t, api, "")
	res, _, text := callTool(t, session, "create_album", map[string]any{"title": "x"})
	require.True(t, res.IsError)
	require.Contains(t, text, "IMGDD_API_KEY")
	require.Zero(t, api.count())

	res, out, text := callTool(t, session, "upload_screenshot", map[string]any{"path": pngFile(t, t.TempDir(), "a.png")})
	require.False(t, res.IsError, text)
	require.Equal(t, "IMG2", out["id"])
	require.Empty(t, api.last(t).Authorization)

	// An album needs a key; say so rather than pass on album_not_found.
	before := api.count()
	res, _, text = callTool(t, session, "upload_screenshot", map[string]any{"path": pngFile(t, t.TempDir(), "b.png"), "album": "ALBUM1"})
	require.True(t, res.IsError)
	require.Contains(t, text, "IMGDD_API_KEY")
	require.Equal(t, before, api.count())
}

func TestUnexpectedResponses(t *testing.T) {
	serve := func(handler http.HandlerFunc) *client {
		t.Helper()
		server := httptest.NewServer(handler)
		t.Cleanup(server.Close)
		base, _ := url.Parse(server.URL)
		return newClient(&Config{BaseURL: base, APIKey: "k"})
	}
	shot := pngFile(t, t.TempDir(), "a.png")

	// A proxy's JSON error is an error, not an album with no id.
	c := serve(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"detail":"upstream unavailable"}`))
	})
	_, err := c.createAlbum(context.Background(), "x")
	require.ErrorContains(t, err, "502")
	_, err = c.uploadImage(context.Background(), shot, uploadOptions{})
	require.ErrorContains(t, err, "502")

	// So is a successful answer that is not an album.
	c = serve(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	_, err = c.createAlbum(context.Background(), "x")
	require.ErrorContains(t, err, "no album id or url")

	// Redirects are refused, so the key is never resent elsewhere.
	var redirected atomic.Bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirected.Store(true)
	}))
	defer target.Close()
	c = serve(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+r.URL.Path, http.StatusFound)
	})
	_, err = c.createAlbum(context.Background(), "x")
	require.ErrorContains(t, err, "redirected the request to "+target.URL)
	require.False(t, redirected.Load())

	// Cancelling the tool call cancels the request.
	release := make(chan struct{})
	defer close(release)
	c = serve(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := c.uploadImage(ctx, shot, uploadOptions{})
		done <- err
	}()
	cancel()
	select {
	case err := <-done:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(5 * time.Second):
		t.Fatal("the upload was not cancelled")
	}
}

func TestNonJSONResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html>not imgdd</html>"))
	}))
	defer server.Close()
	base, _ := url.Parse(server.URL)
	_, err := newClient(&Config{BaseURL: base, APIKey: "k"}).createAlbum(context.Background(), "x")
	require.ErrorContains(t, err, "is IMGDD_URL right?")
}
