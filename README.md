# Initialize error-ui

`error-ui` provides reusable HTML pages for common HTTP errors and integrates
with Gin's catch-all 404 and optional 405 handling. Its default page preserves
the layout and Tailwind utility classes from `default-page-html`'s
`component.Error` template. The CSS for those classes is included in each
response, so styling works without the reference project's missing
`/static/css/x.css`. HTMX scripts and the Inter font are still referenced from
the application's `/static` path; they enhance navigation and typography but
are not required for the page layout. The primary color can be set by defining
`--color-primary` or `--primary` in the host stylesheet. Create one handler and
register it after application routes:

```go
import "net/http"

import errorui "github.com/SORNISITH/error-ui"

errors := errorui.New(errorui.Config{
    HomeURL:     "/",
    HomeLabel:   "Back to home",
    RoutePrefix: "/errors", // optional; this is the default
})
errors.Register(router)
```

`Register` installs `NoRoute` and `NoMethod` handlers, then adds preview pages
for the common statuses. Set `router.HandleMethodNotAllowed = true` if Gin
should invoke the 405 handler for requests that use an unsupported method.
Calling `Register` on a Gin engine replaces any previously registered
`NoRoute` or `NoMethod` handlers.

## Endpoints

The default preview routes render the same pages used by the corresponding
handlers. Change `RoutePrefix` to move these paths:

| Method | Path | Status | Page |
| --- | --- | ---: | --- |
| GET | `/errors/404` | 404 | Not found |
| GET | `/errors/401` | 401 | Sign in required |
| GET | `/errors/403` | 403 | Access denied |
| GET | `/errors/405` | 405 | Method not allowed |
| GET | `/errors/429` | 429 | Too many requests |
| GET | `/errors/500` | 500 | Internal server error |

The module also handles any unmatched route as a 404. When
`HandleMethodNotAllowed` is enabled, unsupported methods use the 405 page.
These catch-all handlers are not individual URL endpoints.

## Customize pages

Set `Pages` to override one or more status pages. Empty fields inherit the
built-in page text and shared configuration:

```go
errors := errorui.New(errorui.Config{
    Pages: map[int]errorui.Page{
        http.StatusNotFound: {
            Title:       "Missing",
            Heading:     "This link has expired",
            Description: "Return home and choose another page.",
        },
    },
})
errors.Register(router)
```

Use `Renderer` to render pages with a different template or UI library. The
renderer receives the Gin context and resolved `errorui.Page`. For individual
routes, call `errors.Render(c, status)` or use a handler such as
`errors.Forbidden` directly. Available handlers are `NotFound`, `Unauthorized`,
`Forbidden`, `InternalServerError`, and `TooManyRequests`.

## Status pages

Built-in pages are defined for 401, 403, 404, 405, 429, and 500. An unlisted
status passed to `Render` receives a generic page. The default renderer sets the
HTTP status and `Content-Type: text/html; charset=utf-8` and escapes configured
text through Go's `html/template` package.
