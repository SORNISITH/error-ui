# error-ui

![error-ui](screenshot.png)

## Configuration

```go
errors := errorui.New(errorui.Config{
	Brand:       "My app",
	HomeURL:     "/",
	HomeLabel:   "Back to home",
	RoutePrefix: "/errors",
})
errors.Register(router)
```

### `errorui.Config`

| Field | Type | Default / Notes |
| --- | --- | --- |
| `Brand` | `string` | Optional brand text |
| `HomeURL` | `string` | `"/"` |
| `HomeLabel` | `string` | `"Go to homepage"` |
| `RetryURL` | `string` | Retry button URL |
| `RetryLabel` | `string` | `"Try again"` |
| `RoutePrefix` | `string` | `"/errors"` |
| `Pages` | `map[int]errorui.Page` | Per-status overrides (`Title`, `Heading`, `Description`) |
| `Renderer` | `errorui.Renderer` | Custom template renderer |

## API

- `errorui.New(config Config) *Handler`
- `(h *Handler) Register(router *gin.Engine)` (sets `NoRoute`, `NoMethod`, and preview routes)
- `(h *Handler) Render(c *gin.Context, status int)`
- `(h *Handler) Page(status int) Page`
- `(h *Handler) NotFound(c *gin.Context)`
- `(h *Handler) Unauthorized(c *gin.Context)`
- `(h *Handler) Forbidden(c *gin.Context)`
- `(h *Handler) InternalServerError(c *gin.Context)`
- `(h *Handler) TooManyRequests(c *gin.Context)`

## Endpoints

Under `RoutePrefix` (default `/errors`):

| Method | Path | Status |
| --- | --- | ---: |
| `GET` | `/errors/404` | 404 |
| `GET` | `/errors/401` | 401 |
| `GET` | `/errors/403` | 403 |
| `GET` | `/errors/405` | 405 |
| `GET` | `/errors/429` | 429 |
| `GET` | `/errors/500` | 500 |
