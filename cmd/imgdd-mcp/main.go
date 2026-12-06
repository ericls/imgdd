// Command imgdd-mcp is an MCP server (stdio) for uploading screenshots to an
// imgdd instance from an AI agent. It reads the instance's URL from
// IMGDD_URL and an API key from IMGDD_API_KEY.
//
// Install it with:
//
//	go install github.com/ericls/imgdd/cmd/imgdd-mcp@latest
//
// and add it to an MCP client, for example Claude Code:
//
//	claude mcp add imgdd --env IMGDD_URL=https://imgdd.example.com --env IMGDD_API_KEY=... -- imgdd-mcp
package main

import (
	"context"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/ericls/imgdd/mcpserver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// version is set at build time with -ldflags "-X main.version=...";
// otherwise it comes from the module version go install recorded.
var version = ""

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "-v", "--version", "version":
			fmt.Println(currentVersion())
			return
		default:
			fmt.Fprintln(os.Stderr, "imgdd-mcp takes no arguments: it is an MCP server that speaks over stdin and stdout.")
			fmt.Fprintln(os.Stderr, "Configure it with IMGDD_URL and IMGDD_API_KEY, and add it to your MCP client.")
			os.Exit(2)
		}
	}
	config, err := mcpserver.ConfigFromEnv(os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, "imgdd-mcp:", err)
		os.Exit(1)
	}
	server := mcpserver.NewServer(config, currentVersion())
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		fmt.Fprintln(os.Stderr, "imgdd-mcp:", err)
		os.Exit(1)
	}
}

func currentVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "dev"
}
