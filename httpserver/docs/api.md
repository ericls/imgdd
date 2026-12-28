# imgdd HTTP API

Upload images to {{BASE_URL}} from scripts, tools and AI agents. This
reference is written to be read by programs as well as people. It is served as
plain markdown at `{{BASE_URL}}/docs/api.md` and as a web page at
{{WEB_UI_URL}}/docs/api.

- Base URL: `{{BASE_URL}}`
- Every call is a `POST` to `{{BASE_URL}}/api/v1/<intention>`.
- Responses are JSON. Errors have a stable `code` to match on and a `message`
  for people.

## Contents

- [Quick start: screenshots from an AI agent](#quick-start-screenshots-from-an-ai-agent)
- [Design](#design)
- [Authentication](#authentication)
- [createAlbum](#createalbum)
- [createImages](#createimages)
- [addImagesToAlbum](#addimagestoalbum)
- [removeImagesFromAlbum](#removeimagesfromalbum)
- [listAlbums](#listalbums)
- [Error codes](#error-codes)

## Quick start: screenshots from an AI agent

Use this to show a person the screenshots you take while you work, on one page
that updates live.

You need two environment variables from the person you work for:

- `IMGDD_URL`: `{{BASE_URL}}`
- `IMGDD_API_KEY`: an API key, created at `{{WEB_UI_URL}}/profile/api-keys`.
  Albums need a key. Plain uploads work without one. For an agent, an
  **upload-only key that expires** is best, with images set to expire too:
  if the key leaks, it can only upload into its own albums, and the
  screenshots clean themselves up. See [Authentication](#authentication).

1. Create an album once per task. Give its `url` to the person; it is the page
   they watch.

   ```sh
   curl -s -H "Authorization: Bearer $IMGDD_API_KEY" \
     --data-urlencode "title=Fix login page layout" \
     "$IMGDD_URL/api/v1/createAlbum"
   ```

   ```json
   {"album": {"id": "O96EBCnmxZoNOUE4rJDw0A", "url": "{{WEB_UI_URL}}/albums/O96EBCnmxZoNOUE4rJDw0A", "title": "Fix login page layout"}}
   ```

2. Upload each screenshot into the album with a caption that says what it shows.

   ```sh
   curl -s -H "Authorization: Bearer $IMGDD_API_KEY" \
     --form-string "album=O96EBCnmxZoNOUE4rJDw0A" \
     --form-string "caption=step 2: after the fix; the button no longer wraps at 375px" \
     -F "image=@step-2.png" \
     "$IMGDD_URL/api/v1/createImages"
   ```

   The album page shows new images within a few seconds, without a reload.
   Each result also has a `url` to the image itself and a `pageUrl` to share a
   single screenshot.

Tips:

- **Use `--form-string` for text fields** such as `caption` and `album`.
  curl's `-F` treats `;` in a value as a separator, so
  `-F "caption=before; after"` silently uploads only `before`. Use `-F` only
  for files (`image=@file.png`).
- **Look at each screenshot before uploading it.** A blank or wrong image with
  a good caption is worse than no image. Make sure each image shows what its
  caption says.
- **Wait for the page to settle before capturing.** One-shot captures such as
  `chrome --headless --screenshot` can fire before a page finishes rendering
  or scrolling, which gives a blank image. Prefer a real browser session
  (Playwright, Puppeteer or the Chrome DevTools protocol) and wait for content.
- **Set `expires_in`** (seconds) if the screenshots are only needed for a while.
  Keys can carry an image expiry, which applies when you leave it out and is
  the longest you may ask for.
- Upload up to {{MAX_IMAGES}} images per request. Give one `caption` for all of
  them, or one per image in order.
- **Show before and after side by side.** When a screenshot shows the result
  of a change you made, upload it with `parent` set to the `id` of the
  screenshot from before the change, in the same album. The album page then
  shows the two next to each other.

  ```sh
  curl -s -H "Authorization: Bearer $IMGDD_API_KEY" \
    --form-string "album=O96EBCnmxZoNOUE4rJDw0A" \
    --form-string "parent=4a0b6f0e-1c5d-4f3a-9a53-2d1f6b8e0c11" \
    --form-string "caption=after: the button fits at 375px" \
    -F "image=@after.png" \
    "$IMGDD_URL/api/v1/createImages"
  ```
- **Pipe a screenshot without a temporary file** by sending it as the raw
  body: see [One image as the raw body](#one-image-as-the-raw-body).
- **An image can be in several albums.** To also show a screenshot you already
  uploaded in another album, such as a summary of the task, use
  `addImagesToAlbum` with its `id` instead of uploading it again. It can have a
  different caption there. This needs a full-access key.

## Design

The API is intention based, not resource based. Each endpoint is named after
the one thing you want to do, such as `createImages`, and is always called with
`POST` at `/api/v1/<intention>`. There are no resource URLs whose meaning
changes with the HTTP method, so the URL alone tells you what a request does.
New capabilities are added as new intentions rather than by changing existing
ones, and an intention keeps its behavior for the lifetime of its API version.

## Authentication

Send `Authorization: Bearer <api key>`, or no `Authorization` header at all for
an anonymous request.

- Anonymous requests can only call `createImages`, without `album` or `caption`. They use the guest size
  limit, are rate limited per IP address, and are not tied to any account.
- With an API key, images are added to the key owner's account and use their
  size limit. Uploads are rate limited per user: a burst of 60 images, then
  one every 2 seconds. Keys are created and revoked at `{{WEB_UI_URL}}/profile/api-keys`.
- A malformed `Authorization` header, or an unknown, revoked or expired key,
  fails with `401 invalid_api_key`. It is never treated as anonymous.
- Browser session cookies and session tokens are not accepted.

Keep keys secret: anyone with a key can upload to its owner's account and add
to their albums. When creating a key you can limit the damage a leak does:

| Setting | Effect |
| --- | --- |
| Access: full | Every intention. |
| Access: upload only | Only `createImages` and `createAlbum`. Uploads into an album work only for albums created with the same key; other albums give `album_not_found`. Other intentions fail with `403 insufficient_scope`. So a leaked key cannot list the owner's albums, or add to or change albums they have shared. |
| Key expires | The key stops working after the chosen time, as if revoked. |
| Images expire | The lifetime of images uploaded with the key: the default `expires_in`, and the most a request may ask for. A longer `expires_in` fails with `invalid_expires_in`. |

## createAlbum

`POST {{BASE_URL}}/api/v1/createAlbum`

Creates an album: a page that lists images in the order they were added and
updates live. Requires an API key.

### Request

An optional `title`, sent as JSON (`{"title": "..."}`, with
`Content-Type: application/json`), as form data, or omitted entirely. Other
fields are rejected, so JSON sent without the JSON `Content-Type` (curl `-d`
alone sends it as a form) is an `invalid_request`, not an untitled album. So
is a body with no `Content-Type` at all, and a `title` in the query string
(other query parameters are ignored).
Titles are trimmed and can be at most {{MAX_TITLE}} characters. An album
without a title is shown as "Untitled album".

### Response

```json
{
  "album": {
    "id": "O96EBCnmxZoNOUE4rJDw0A",
    "url": "{{WEB_UI_URL}}/albums/O96EBCnmxZoNOUE4rJDw0A",
    "title": "Fix login page layout"
  }
}
```

- `id` is what you pass as the `album` field of `createImages`,
  `addImagesToAlbum` and `removeImagesFromAlbum`.
- `url` is the album page. Anyone with the link can view it, so share it only
  with people who should see the images. Album pages are not indexed by search
  engines.
- Only the album's creator can add images to it or remove them. Images join an
  album when they are uploaded into it, or with `addImagesToAlbum`. An image
  can be in any number of albums, with a different caption in each. An album
  page never shows which other albums its images are in.
- Albums are renamed and deleted at `{{WEB_UI_URL}}/profile/albums`.
  Deleting an album makes its link stop working; its images are kept.

Album creation is rate limited per user.

## createImages

`POST {{BASE_URL}}/api/v1/createImages`

Creates one or more images from uploaded files. Works with or without an API
key.

### Request

A `multipart/form-data` body with these fields, or
[one image as the raw body](#one-image-as-the-raw-body):

| Field | Required | Description |
| --- | --- | --- |
| `image` | yes, repeatable | A file to upload, up to {{MAX_IMAGES}} per request. The file name's extension must match its content; SVG is not supported. EXIF metadata is removed. |
| `expires_in` | no | Seconds until the images expire, from {{MIN_EXPIRES_IN}} to {{MAX_EXPIRES_IN}} (365 days). Applies to every image in the request. Without it, the API key's image expiry applies, if it has one; otherwise images never expire. With a key that has an image expiry, it cannot be longer than that. Expired images are deleted by a periodic task, so they can stay available briefly after expiring. |
| `album` | no | The `id` of an album you created. The images are added to it as they are stored. Requires the API key of the album's creator, and for an upload-only key, the key the album was created with; anyone else gets `album_not_found`. |
| `caption` | no, needs `album` | What each image shows, displayed under it on the album page. Either one value for every image, or exactly one value per image, in the same order as the files. Each is trimmed and at most {{MAX_CAPTION}} characters, with no control characters other than tabs and line breaks. Captions are shown as plain text and belong to the image's place in this album. |
| `parent` | no, needs `album` | The `id` of the image the new one is the "after" of, such as the screenshot from before a fix. The album page shows the two side by side. It must be an image in the same album that is not deleted or expired; otherwise the request fails with `parent_not_found`. Either one value for every image, or exactly one value per image, in the same order as the files. The before image keeps its own place in the album too. |

The `expires_in`, `album`, `caption` and `parent` fields are checked before any file is
stored. If one is invalid, nothing is uploaded. Send them as fields of the
multipart body: in the query string they are rejected with `invalid_request`
(the query string is only for a raw-body upload).

With curl, anonymously, or with an API key and an expiry of one hour:

```sh
curl -F "image=@photo.png" {{BASE_URL}}/api/v1/createImages
curl -H "Authorization: Bearer $IMGDD_API_KEY" -F "image=@photo.png" \
  -F "expires_in=3600" {{BASE_URL}}/api/v1/createImages
```

With JavaScript:

```js
const form = new FormData();
form.append("image", file, file.name);
const res = await fetch("{{BASE_URL}}/api/v1/createImages", {
  method: "POST",
  headers: { Authorization: `Bearer ${apiKey}` }, // omit for anonymous
  body: form,
});
const { results } = await res.json();
```

### One image as the raw body

To upload a single image without building a multipart request, for example
straight from a screenshot tool's output, send the image itself as the body
with its type as the `Content-Type`, such as `image/png` or `image/jpeg`. The
other fields go in the query string, along with an optional `filename`:

| Query parameter | Description |
| --- | --- |
| `filename` | The image's name. Without it, the image is named `image` with the extension of its type, such as `image.png`. A name without an extension gets one; a name whose extension is for another type fails with `mime_type_mismatch`. Only the last path element is kept. |
| `expires_in`, `album`, `caption`, `parent` | As above. `caption` and `parent` can be given once. |

Any other query parameter, or a query string that does not parse (such as
an unencoded `%` or a `;` separator), is rejected with `invalid_request`, so
a misspelled `album` cannot put the image outside its album. The body can be at most the
instance's upload size limit. The `Content-Type` must match the content: a
PNG sent as `image/jpeg` fails with `mime_type_mismatch`.

Use `--data-binary`, not `-d`, which would strip newlines from the image, and
always set the `Content-Type`: curl otherwise sends
`application/x-www-form-urlencoded`, which is rejected. `--url-query` (curl
7.87 or later) encodes each value, so captions can hold any text:

```sh
screenshot-tool | curl -s -H "Authorization: Bearer $IMGDD_API_KEY" \
  -H "Content-Type: image/png" --data-binary @- \
  --url-query "album=$ALBUM" \
  --url-query "caption=step 3: the dialog after saving" \
  --url-query "filename=step-3.png" \
  "$IMGDD_URL/api/v1/createImages"
```

The response is the same as for a multipart request, with one result.

The query string is part of the URL, so the album `id`, which opens the
album, travels in it. imgdd leaves API query strings out of its request log,
but a proxy in front of it may log full URLs. If that matters, use a
multipart request, which sends every field in the body.

### Response

One entry in `results` per uploaded file, in request order. Each entry has
either an `image` or an `error`; one file failing does not stop the others.

```json
{
  "results": [
    {
      "filename": "step-2.png",
      "image": {
        "id": "4a0b6f0e-1c5d-4f3a-9a53-2d1f6b8e0c11",
        "filename": "step-2.png",
        "url": "{{EXAMPLE_IMAGE_URL}}",
        "mimeType": "image/png",
        "width": 1280,
        "height": 720,
        "byteSize": 183204,
        "expiresAt": null,
        "pageUrl": "{{WEB_UI_URL}}/images/4a0b6f0e-1c5d-4f3a-9a53-2d1f6b8e0c11",
        "caption": "step 2: after the fix; the button no longer wraps at 375px",
        "albumUrl": "{{WEB_UI_URL}}/albums/O96EBCnmxZoNOUE4rJDw0A",
        "parent": null
      }
    },
    {
      "filename": "notes.jpg",
      "error": {"code": "mime_type_mismatch", "message": "Declared MIME type does not match detected MIME type"}
    }
  ]
}
```

- `url` is the image file. `pageUrl` is its page in the web UI. Use both as
  returned rather than building links yourself.
- `byteSize` is the stored size, after EXIF removal.
- `id` is what you pass to `addImagesToAlbum` and `removeImagesFromAlbum`, and
  as `parent` of a later "after" screenshot.
- `parent` is the `id` of the image this one is the "after" of.
- `expiresAt` (UTC, RFC 3339), `caption`, `albumUrl` and `parent` are `null` when not set.

### Status codes

- `200` when at least one image was created. Check each entry for errors.
- When no image was created, the status of the first failure, such as `400`
  or `429`.
- When the request as a whole is rejected, there is no `results`; the body is
  `{"error": {"code": "...", "message": "..."}}`.

## addImagesToAlbum

`POST {{BASE_URL}}/api/v1/addImagesToAlbum`

Adds images you already uploaded to an album, each with its own caption there.
Requires an API key that owns both the album and every image.

### Request

A JSON body:

```json
{
  "album": "O96EBCnmxZoNOUE4rJDw0A",
  "images": [
    {"id": "4a0b6f0e-1c5d-4f3a-9a53-2d1f6b8e0c11", "caption": "the wrapping bug, before the fix"}
  ]
}
```

- `images` holds 1 to {{MAX_ALBUM_IMAGES}} distinct image `id`s, as returned by `createImages`.
  `caption` is optional, trimmed, and at most {{MAX_CAPTION}} characters.
- The whole body can be at most {{MAX_ALBUM_BODY_MIB}} MiB. That fits
  {{MAX_ALBUM_IMAGES}} images with full-length captions in any script when the
  JSON carries them as UTF-8. Escaping non-ASCII characters as `\uXXXX` (what
  Python's `json.dumps` does by default) takes 6 bytes per character, or 12
  for one outside the Basic Multilingual Plane such as an emoji, and can go
  over: send UTF-8 (`json.dumps(body, ensure_ascii=False)`), or fewer
  images per call, if you get `request_too_large`.
- New images go to the end of the album, in the order given. Images already
  in the album are left as they are, caption included, so the call is safe to
  repeat.
- The request is all or nothing: if any image is not yours, or has expired,
  nothing is added.

```sh
curl -s -H "Authorization: Bearer $IMGDD_API_KEY" -H "Content-Type: application/json" \
  -d '{"album": "O96EBCnmxZoNOUE4rJDw0A", "images": [{"id": "4a0b6f0e-1c5d-4f3a-9a53-2d1f6b8e0c11"}]}' \
  "$IMGDD_URL/api/v1/addImagesToAlbum"
```

### Response

```json
{"album": {"id": "O96EBCnmxZoNOUE4rJDw0A", "url": "{{WEB_UI_URL}}/albums/O96EBCnmxZoNOUE4rJDw0A", "title": "Fix login page layout"}, "added": 1}
```

`added` counts only images that were not in the album yet.

## removeImagesFromAlbum

`POST {{BASE_URL}}/api/v1/removeImagesFromAlbum`

Removes images from an album. The images are not deleted and stay in any other
albums. Requires the API key of the album's creator.

### Request

```json
{"album": "O96EBCnmxZoNOUE4rJDw0A", "images": ["4a0b6f0e-1c5d-4f3a-9a53-2d1f6b8e0c11"]}
```

`images` holds 1 to {{MAX_ALBUM_IMAGES}} distinct image `id`s. Ids that are not in the album are
ignored.

### Response

```json
{"album": {"id": "O96EBCnmxZoNOUE4rJDw0A", "url": "{{WEB_UI_URL}}/albums/O96EBCnmxZoNOUE4rJDw0A", "title": "Fix login page layout"}, "removed": 1}
```

## listAlbums

`POST {{BASE_URL}}/api/v1/listAlbums`

Lists the albums you created, newest first, {{LIST_ALBUMS_PAGE}} per page, so
you can find an album again. Requires an API key.

### Request

No body for the first page. For the next one, send the previous response's
`next` as `after`:

```json
{"after": "MjAyNi0xMi0wNlQxMDowMDowMFp8..."}
```

with `Content-Type: application/json`. Other fields, and `after` in the query
string, are rejected.

### Response

```json
{
  "albums": [
    {
      "id": "O96EBCnmxZoNOUE4rJDw0A",
      "url": "{{WEB_UI_URL}}/albums/O96EBCnmxZoNOUE4rJDw0A",
      "title": "Fix login page layout",
      "createdAt": "2026-12-06T10:00:00Z",
      "imageCount": 3
    }
  ],
  "next": null
}
```

- `imageCount` counts images that have not been deleted or expired.
- `next` is `null` on the last page.

## Error codes

Match on `code`; `message` may change.

| Code | Status | Endpoint | Meaning |
| --- | --- | --- | --- |
| `method_not_allowed` | 405 | all | The request did not use `POST`. |
| `invalid_api_key` | 401 | all | The `Authorization` header is malformed or the key is unknown, revoked or expired. For every call but `createImages`, also when no key was sent. |
| `invalid_request` | 400 | all | The body could not be parsed: for `createImages`, neither multipart nor an image `Content-Type`, a multipart body with `album`, `caption`, `expires_in`, `parent` or `filename` in the query string, or a raw body with a query string that does not parse, an unknown query parameter, or more than one `filename`; not JSON or form data with at most one `title` and no other fields, or with `title` in the query string, for `createAlbum`; not JSON (with `Content-Type: application/json`) in the documented shape, or with unknown fields, for `addImagesToAlbum` and `removeImagesFromAlbum`; anything but no body or JSON with `after`, or `after` in the query string, for `listAlbums`. In JSON, field names are case-sensitive and each may appear only once. |
| `insufficient_scope` | 403 | all but createImages and createAlbum | The API key is upload-only. Use a full-access key. |
| `rate_limited` | 429 | all | Too many requests: uploads, per IP when anonymous and per user with an API key (reported per image), or album calls per user. Slow down. |
| `internal_error` | 500 | all | Something went wrong on the server. |
| `invalid_cursor` | 400 | listAlbums | `after` is not a `next` value from a previous `listAlbums` response. |
| `invalid_title` | 400 | createAlbum | The title is longer than {{MAX_TITLE}} characters, or contains control characters other than tabs and line breaks. |
| `upload_disabled` | 403 | createImages | This instance is not accepting new images. |
| `request_too_large` | 413 | all | The request body is larger than the instance allows. For `addImagesToAlbum` and `removeImagesFromAlbum` the limit is {{MAX_ALBUM_BODY_MIB}} MiB. |
| `no_images` | 400 | createImages | No files were sent in the `image` field, or a raw-body upload had an empty body. |
| `too_many_images` | 400 | createImages | More than {{MAX_IMAGES}} files were sent. |
| `invalid_expires_in` | 400 | createImages | `expires_in` is not a whole number between {{MIN_EXPIRES_IN}} and {{MAX_EXPIRES_IN}}, is longer than the API key's image expiry, or was sent more than once. |
| `invalid_album` | 400 | createImages, addImagesToAlbum, removeImagesFromAlbum | `album` is empty or missing (in createImages, an empty value; usually an unset variable), or was sent more than once (createImages). |
| `invalid_parent` | 400 | createImages | `parent` was sent without `album`, was empty, or the number of parents is neither one nor one per image. |
| `parent_not_found` | 404 | createImages | A `parent` is not an image in the album, or it was deleted or has expired. |
| `album_not_found` | 404 | createImages, addImagesToAlbum, removeImagesFromAlbum | The album does not exist, the API key does not belong to its creator, or the key is upload-only and the album was not created with it. |
| `invalid_caption` | 400 | createImages, addImagesToAlbum | A caption is too long or contains control characters other than tabs and line breaks, the number of captions is neither one nor one per image, or captions were sent without `album`. |
| `invalid_images` | 400 | addImagesToAlbum, removeImagesFromAlbum | `images` is empty, has more than {{MAX_ALBUM_IMAGES}} entries, repeats an id, or has an id that is not an image id. |
| `image_not_found` | 404 | addImagesToAlbum | An image does not exist, was deleted, has expired, or does not belong to the API key's owner. Nothing was added. |
| `file_too_large` | 400, per image | createImages | The image exceeds your size limit. |
| `invalid_filename` | 400, per image | createImages | A file name is empty, longer than 255 characters, not valid UTF-8, or contains control or bidirectional formatting characters. For a raw body's `filename`, the whole request fails. |
| `mime_type_mismatch` | 400, per image | createImages | The file extension, or a raw body's `Content-Type`, does not match the content, e.g. a PNG named `photo.jpg`. A raw body's `filename` with an extension for another type than its `Content-Type` fails the whole request. |
| `empty_file` | 400, per image | createImages | The file is empty. |
| `invalid_image` | 400, per image | createImages | The file is corrupt, truncated or not a supported image. |
| `unreadable_file` | 400, per image | createImages | The file could not be read. |
| `bad_image` | 400, per image | createImages | The instance's content check rejected the image. |
