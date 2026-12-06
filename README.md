# IMGDD

[![Backend test](https://github.com/ericls/imgdd/actions/workflows/backend.yaml/badge.svg?branch=main)](https://github.com/ericls/imgdd/actions/workflows/backend.yaml)
[![GitHub Release](https://img.shields.io/github/v/release/ericls/imgdd)](https://github.com/ericls/imgdd/releases/)
[![Docker Image Version](https://img.shields.io/docker/v/ericls/imgdd)](https://hub.docker.com/r/ericls/imgdd)

## Introduction
IMGDD is a simple, self-hostable image hosting program.

It powers an image hosting project that began in early 2023. After some users requested the source code, I decided to make it available following a bit of refactoring and cleanup.

As of February 2025, the project handles over 1 TB of traffic and 4.2 million requests per day. Since continued growth may force me to stop accepting new images, I open-sourced IMGDD so that anyone can run their own instance and serve their images.

## Live Instances
- [imgdd.com](https://imgdd.com)

## Features
- **Pluggable storage backends**: S3 (and S3-compatible services like MinIO), local filesystem, WebDAV, and IPFS MFS. Multiple backends can be enabled at once with configurable priority, defined in the database or the config file. Images can be replicated between backends with the `replicate` CLI command.
- **Flexible URL formats**: `canonical` (proxied from the best available backend) and `direct` (routed through a specific backend); per-image delivery chooses the highest-priority enabled backend.
- **Upload pipeline**: automatic EXIF stripping, MIME-type detection with declared/detected mismatch rejection, size limits, and deduplication across stored images. Revisions are linked back to a root image.
- **Optional safe-image check**: delegate NSFW/abuse screening to an external HTTP endpoint.
- **Captcha protection**: Google reCAPTCHA or Cloudflare Turnstile, wired into GraphQL via an `@captchaProtected` directive.
- **Rate limiting** on uploads and other sensitive endpoints.
- **Identity & access control**: email/password auth, organizations, role/permission system with built-in roles, site-owner privilege, and password reset via email.
- **Email backends**: SMTP or a dummy backend for development, with templated messages.
- **HTTP API for uploads**: `POST /api/v1/createImages` works anonymously or with per-user API keys (`Authorization: Bearer …`), managed from the profile page. The API is intentionally intention based (`/api/v1/<intention>`, always `POST`) rather than resource based; full docs are served at `/docs/api`, and as plain markdown at `/docs/api.md` for agents.
- **GraphQL API** (gqlgen) covering images, viewer, users, organizations, roles/permissions, and storage definitions, with `@isAuthenticated` / `@isSiteOwner` directives.
- **Live albums**: group images into albums with a caption per image; an image can be in several albums, and the album page updates live, which suits AI agents sharing screenshots of their work (see below).
- **Image editor**: in-browser editing with watermark support; edits are saved as new images with full lineage tracking (parent/child DAG), so the original is never modified.
- **Web client**: React + Tailwind admin & user UI, including a site-admin area for managing users, roles, and storage definitions.
- **Client plugin hooks**: a lightweight `window.registerPlugin` API lets custom JS inject content into named UI slots without rebuilding the frontend.
- **Low resource usage**: a single Go binary serves the API, web client, and image proxying; Instance with 256M memory has comfortably handled 1 TB of traffic and 4.2 M requests per day in production.
- **Operational toggles**: disable new uploads (`ALLOW_UPLOAD`) or new user signups (`ALLOW_NEW_USER`) at runtime.
- **Background cleanup** of orphaned stored images across backends.
- **Deployment-friendly**: single Go binary, official Docker image, TOML + env configuration, optional migrate-on-start, Nix flake for reproducible dev.
- **CLI tooling**: migrations, user/role management, config generation, test email, storage replication, and dev helpers (`gql`, `jet`, `reset-db`, `dev-server` with hot reload).

## Using imgdd from an AI agent

Coding agents running in a sandbox can use imgdd to share screenshots of their work with the person they work for. The agent creates an album, uploads each screenshot with a caption, and gives the person the album link. The album page updates live while the agent works.

1. Create an API key on your profile's **API keys** page. For a sandbox, make it **upload only**, give it an expiry, and set its images to expire: a leaked key can then only upload into its own albums, and the screenshots clean themselves up. Give the agent `IMGDD_URL` (your instance's URL) and `IMGDD_API_KEY`.
2. Point the agent at `$IMGDD_URL/docs/api.md`, or at `$IMGDD_URL/llms.txt`. It's a plain-text API reference with a quick start for this workflow, filled in with your instance's URL and limits.

```sh
ALBUM=$(curl -s -H "Authorization: Bearer $IMGDD_API_KEY" \
  --data-urlencode "title=Fix login page layout" \
  "$IMGDD_URL/api/v1/createAlbum" | jq -r .album.id)

curl -s -H "Authorization: Bearer $IMGDD_API_KEY" \
  --form-string "album=$ALBUM" \
  --form-string "caption=step 1: before the fix" \
  -F "image=@step-1.png" \
  "$IMGDD_URL/api/v1/createImages"
```

To upload without a temporary file, pipe the image as the raw body: `screenshot-tool | curl -H "Content-Type: image/png" --data-binary @- --url-query "album=$ALBUM" …` (see the API docs).

### MCP server

Agents that support [MCP](https://modelcontextprotocol.io) can use `imgdd-mcp` instead of curl. It is a small stdio MCP server with two tools: `create_album`, and `upload_screenshot`, which takes the path of an image file plus an optional album, caption and expiry. It runs next to the agent, reads the screenshot files there, and calls your instance's API with `IMGDD_URL` and `IMGDD_API_KEY`.

```sh
go install github.com/ericls/imgdd/cmd/imgdd-mcp@latest

# Claude Code:
claude mcp add imgdd --env IMGDD_URL=https://imgdd.example.com --env IMGDD_API_KEY=... -- imgdd-mcp
```

Other clients take the same command and environment variables, for example in a `.mcp.json`:

```json
{
  "mcpServers": {
    "imgdd": {
      "command": "imgdd-mcp",
      "env": { "IMGDD_URL": "https://imgdd.example.com", "IMGDD_API_KEY": "..." }
    }
  }
}
```

`upload_screenshot` only sends PNG, JPEG, GIF, WebP and BMP files, checked by their content, so it can't be used to upload other files from the machine. The API key is only sent over HTTPS, or plain HTTP to the local machine; set `IMGDD_ALLOW_HTTP=1` to allow plain HTTP on a trusted network.

Anyone with an album's link can view it, but only the album's creator can add or remove images. Already-uploaded images can be added to more albums with `addImagesToAlbum`.

An album's link is what grants access to it, so imgdd keeps it out of search engines, referrers and its Google Analytics. If you run your own instance with `CUSTOM_JS` that reports page URLs anywhere (analytics, session recording), keeping album links out of it is up to you: have it do nothing while `window.PRIVATE_LINK` is true. Album pages are always loaded as a page of their own, never by in-app navigation from another page, so where `PRIVATE_LINK` is false your script never sees an album URL, including when it tracks in-app navigation.

## Development

### Prerequisites

- Go 1.25+
- Node.js 20 (for the frontend)
- Docker & Docker Compose (for local services)
- [lefthook](https://github.com/evilmartians/lefthook) (for pre-commit hooks)

> If you use nix, you can just do `nix develop`.

### Setup

1. Copy the environment file and adjust if needed:
   ```bash
   cp .env.template .env
   ```

2. Start local services (PostgreSQL, Redis, MinIO ancient version):
   ```bash
   docker compose up -d
   ```

3. Run database migrations:
   ```bash
   go run . migrate
   ```

4. Populate built-in roles:
   ```bash
   go run . populate-built-in-roles
   ```

5. Create a user:
   ```bash
   go run . create-user --email you@imgdd.com --password yourpassword --is-site-owner
   ```

6. Install pre-commit hooks if you plan to contribute:
   ```bash
   lefthook install
   ```

### Building & Running

```bash
# Build the frontend
cd web_client && pnpm install && pnpm build && cd ..

# Start the server
go run . serve

# Start with auto-reload (requires air)
go run . dev-server
```

### Code Generation

Dev commands are available when running from source:

```bash
# Regenerate GraphQL code (gqlgen)
go run . gql

# Regenerate Jet ORM code (requires running PostgreSQL)
go run . jet

# Regenerate frontend GraphQL types
cd web_client && pnpm gen
```

### Database Commands

```bash
# Run migrations
go run . migrate

# Migrate to a specific version
go run . migrate --version 3

# Create a new migration file
go run . make-migration --name add_some_table

# Reset the database (dev only)
go run . reset-db
```

All commands accept a `-c` / `--config` flag to specify the config file path, and a `--log-level` flag (default: `info`).

## Deployment
See [Start guide in the Wiki](https://github.com/ericls/imgdd/wiki/Start-guide).

## FAQ
See [FAQ in the Wiki](https://github.com/ericls/imgdd/wiki/FAQ).
