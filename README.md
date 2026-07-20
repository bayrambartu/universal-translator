# Gin + Validator + Universal-Translator — Practice Project

A minimal Go API built step by step to learn how Gin, `go-playground/validator`,
and `go-playground/universal-translator` work together to produce localized
validation error messages.

## Requirements

- Go installed (module targets `go 1.25.6`)
- No external services needed — everything runs locally

## Run

```bash
go run main.go
```

By default the server listens on `:8080` and validation messages are in
**English**.

### Choosing a language

Set `APP_LANG` before starting the server. Supported values: `en`, `tr`, `es`.
Anything else falls back to `en`.

```bash
APP_LANG=tr go run main.go
APP_LANG=es go run main.go
APP_LANG=en go run main.go
```

> Language is fixed for the whole process — there's no per-request language
> switching in this version (that would require picking the translator based
> on an `Accept-Language` header instead of an env var).

## Endpoints

### `GET /hello`

Returns a plain text greeting. Useful as a smoke test.

```bash
curl http://localhost:8080/hello
```

### `POST /person`

Validates a JSON body against:

```go
type Person struct {
    Name string `json:"name" binding:"required"`
    Age  int    `json:"age" binding:"required"`
}
```

**Valid request:**

```bash
curl -X POST http://localhost:8080/person \
  -H "Content-Type: application/json" \
  -d '{"name": "Bartu", "age": 25}'
```

**Invalid request (triggers localized errors):**

```bash
curl -X POST http://localhost:8080/person \
  -H "Content-Type: application/json" \
  -d '{"name": "", "age": 0}'
```

Example response with `APP_LANG=tr`:

```json
{"errors":{"age":"age zorunlu bir alandır","name":"name zorunlu bir alandır"}}
```

> Note: `binding:"required"` on an `int` treats `0` as "empty," so
> `{"age": 0}` fails validation even if `0` is meant to be a legitimate value.
> Use `min=0` or a pointer type (`*int`) if zero should be accepted.

## Key concepts covered

- **`net/http` basics** — `http.HandleFunc` registers routes on the global
  `DefaultServeMux`; passing `nil` to `ListenAndServe` tells it to use that
  default router.
- **Gin** — `gin.Engine` replaces `DefaultServeMux` with a richer router.
  `gin.Context` merges request + response handling into one object.
  `gin.Default()` adds Logger + Recovery middleware automatically.
- **Validator reuse, not recreation** — Gin already owns a
  `*validator.Validate` instance. Fetch it via
  `binding.Validator.Engine().(*validator.Validate)` instead of calling
  `validator.New()`, otherwise your customizations (translations, tag name
  func) won't apply to the instance Gin actually uses during
  `ShouldBindJSON`.
- **`RegisterTagNameFunc`** — makes validation errors report the `json` tag
  name (`name`, `age`) instead of the Go struct field name (`Name`, `Age`).
- **`universal-translator` (`ut`)** — a template engine for turning raw
  validation failures (rule name + field + param) into human sentences.
  - `locales/*` packages supply grammar rules per language (pluralization,
    number formatting) — not the actual sentences.
  - `ut.New(fallback, ...supported)` creates a multi-language translator
    store.
  - `uni.GetTranslator("tr")` fetches an (initially empty) translator for one
    language.
  - `xxTranslations.RegisterDefaultTranslations(v, translator)` fills that
    translator with sentence templates for validator's built-in rules
    (`required`, `email`, `min`, etc.).
  - `fieldError.Translate(translator)` looks up the failed rule in that
    translator and fills in the template.

## Bug we intentionally reproduced (and fixed)

Registering translations for one language, then unconditionally calling
`RegisterDefaultTranslations` for another language on the **same**
translator instance, causes a conflict:

```go
switch lang {
case "tr":
    trTranslations.RegisterDefaultTranslations(v, translator)
    // ...
}

// DON'T do this — conflicts with whatever was just registered above
enTranslations.RegisterDefaultTranslations(v, translator)
```

Depending on the library version this either silently overwrites the
templates (so `tr`/`es` messages quietly become English) or panics with:

```
panic: error: conflicting key 'required' rule 'Unknown' with text
'{0} is a required field' for locale 'tr', value being ignored
```

Fix: only register translations once, inside the `switch`/`default`, never
unconditionally afterward.

## Next steps to explore

- Per-request language via `Accept-Language` header instead of `APP_LANG`
- Graceful shutdown (`http.Server` + `signal.Notify` + `srv.Shutdown(ctx)`)
  instead of `r.Run(":8080")`
- Custom validation rules (`v.RegisterValidation(...)`) with their own
  translated messages