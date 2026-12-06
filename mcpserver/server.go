package mcpserver

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// instructions tell the agent how the tools fit together.
const instructions = `Show the person you work for the screenshots you take, on one page that updates live.

1. Call create_album once per task, and give its url to the person; it is the page they watch.
2. Upload each screenshot with upload_screenshot, with that album and a caption that says what the screenshot shows, such as "step 2: after the fix, the button no longer wraps at 375px".

Look at each screenshot before uploading it: a blank or wrong image is worse than none. Each upload returns a url to the image and a page_url to share a single screenshot.`

// CreateAlbumInput is create_album's input.
type CreateAlbumInput struct {
	Title string `json:"title,omitempty" jsonschema:"What the album is about, such as the task, e.g. 'Fix login page layout'. At most 255 characters."`
}

// CreateAlbumOutput is create_album's output.
type CreateAlbumOutput struct {
	ID    string `json:"id" jsonschema:"The album's id: pass it as album to upload_screenshot."`
	URL   string `json:"url" jsonschema:"The album page. Give it to the person you work for; anyone with it can view the album."`
	Title string `json:"title"`
}

// UploadScreenshotInput is upload_screenshot's input.
type UploadScreenshotInput struct {
	Path      string `json:"path" jsonschema:"Path to the image file: PNG, JPEG, GIF, WebP or BMP. Relative paths are resolved against the server's working directory, and ~ against the home directory."`
	Album     string `json:"album,omitempty" jsonschema:"The id of an album from create_album, to show the screenshot on its page. Needs an API key."`
	Caption   string `json:"caption,omitempty" jsonschema:"What the screenshot shows, displayed under it on the album page. Needs album. At most 2000 characters."`
	ExpiresIn int    `json:"expires_in,omitempty" jsonschema:"Seconds until the image is deleted, from 60 to 31536000 (365 days). Without it, the API key's image expiry applies, if it has one; otherwise the image is kept."`
}

// UploadScreenshotOutput is upload_screenshot's output.
type UploadScreenshotOutput struct {
	ID        string  `json:"id" jsonschema:"The image's id."`
	URL       string  `json:"url" jsonschema:"The image file."`
	PageURL   string  `json:"page_url" jsonschema:"The image's page, for sharing a single screenshot."`
	AlbumURL  string  `json:"album_url,omitempty" jsonschema:"The album page, when uploaded into an album."`
	Width     int     `json:"width"`
	Height    int     `json:"height"`
	Caption   string  `json:"caption,omitempty"`
	ExpiresAt *string `json:"expires_at,omitempty" jsonschema:"When the image will be deleted (RFC 3339), if it expires."`
}

// NewServer returns the MCP server with its tools, calling the imgdd API
// described by config.
func NewServer(config *Config, version string) *mcp.Server {
	if config.UserAgent == "" {
		config.UserAgent = "imgdd-mcp/" + version
	}
	api := newClient(config)
	server := mcp.NewServer(&mcp.Implementation{Name: "imgdd", Title: "imgdd screenshots", Version: version}, &mcp.ServerOptions{
		Instructions: instructions,
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:  "create_album",
		Title: "Create a screenshot album",
		Description: "Create an album: one page that shows the screenshots uploaded into it, in order, " +
			"and updates live. Create one per task and give its url to the person you work for. Needs an API key.",
		Annotations: &mcp.ToolAnnotations{OpenWorldHint: ptr(true)},
	}, func(ctx context.Context, req *mcp.CallToolRequest, in CreateAlbumInput) (*mcp.CallToolResult, CreateAlbumOutput, error) {
		album, err := api.createAlbum(ctx, strings.TrimSpace(in.Title))
		if err != nil {
			return nil, CreateAlbumOutput{}, err
		}
		out := CreateAlbumOutput{ID: album.ID, URL: album.URL, Title: album.Title}
		return textResult(fmt.Sprintf("Created album %s. Give the person this link: %s", out.ID, out.URL)), out, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:  "upload_screenshot",
		Title: "Upload a screenshot",
		Description: "Upload an image file, such as a screenshot you took, to imgdd, and get links to it. " +
			"With album, it appears on that album's page with its caption. Only image files can be uploaded.",
		Annotations: &mcp.ToolAnnotations{OpenWorldHint: ptr(true)},
	}, func(ctx context.Context, req *mcp.CallToolRequest, in UploadScreenshotInput) (*mcp.CallToolResult, UploadScreenshotOutput, error) {
		path := strings.TrimSpace(in.Path)
		if path == "" {
			return nil, UploadScreenshotOutput{}, fmt.Errorf("path is required")
		}
		path, err := resolvePath(path)
		if err != nil {
			return nil, UploadScreenshotOutput{}, err
		}
		image, err := api.uploadImage(ctx, path, uploadOptions{
			Album:     strings.TrimSpace(in.Album),
			Caption:   strings.TrimSpace(in.Caption),
			ExpiresIn: in.ExpiresIn,
		})
		if err != nil {
			return nil, UploadScreenshotOutput{}, err
		}
		out := UploadScreenshotOutput{
			ID:      image.ID,
			URL:     image.URL,
			PageURL: image.PageURL,
			Width:   image.Width,
			Height:  image.Height,
		}
		if image.AlbumURL != nil {
			out.AlbumURL = *image.AlbumURL
		}
		if image.Caption != nil {
			out.Caption = *image.Caption
		}
		if image.ExpiresAt != nil {
			expires := image.ExpiresAt.UTC().Format(time.RFC3339)
			out.ExpiresAt = &expires
		}
		text := fmt.Sprintf("Uploaded %s (%dx%d): %s", filepath.Base(path), out.Width, out.Height, out.PageURL)
		if out.AlbumURL != "" {
			text += "\nIt is on the album page: " + out.AlbumURL
		}
		return textResult(text), out, nil
	})

	return server
}

// resolvePath makes path absolute: "~" and "~/..." are in the home
// directory, and other relative paths are in the working directory.
func resolvePath(path string) (string, error) {
	if path == "~" || strings.HasPrefix(path, "~/") || strings.HasPrefix(path, "~"+string(filepath.Separator)) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("cannot find the home directory for %s: %w", path, err)
		}
		path = filepath.Join(home, path[1:])
	}
	if filepath.IsAbs(path) {
		return path, nil
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("cannot resolve %s: %w", path, err)
	}
	return filepath.Join(wd, path), nil
}

func textResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}
}

func ptr[T any](v T) *T { return &v }
