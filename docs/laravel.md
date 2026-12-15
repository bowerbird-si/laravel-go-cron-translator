# Laravel integration

Install the `laravelcrontranslator` subpackage in a Laravel for Go application to register a validated cron translator service and call it from handlers, commands, and jobs.

## Register the package

Add `laravelcrontranslator.New` (or `&laravelcrontranslator.Package{}` for English 12-hour defaults) to `laravel.Options.Packages`:

```go
app, err := laravel.New(laravel.Options{
	Packages: []laravel.Package{
		laravelcrontranslator.New(func(cfg *laravelcrontranslator.Config) {
			cfg.Locale = "fr"
			cfg.TimeFormat24Hours = true
		}),
	},
})
if err != nil {
	return err
}
defer func() { _ = app.Close() }()
```

`Register` validates the configured `Locale` against `Catalog` (or the 20 built-in locales when `Catalog` is nil) before the application starts. An unknown default locale causes `laravel.New` to return an error wrapping `crontranslator.ErrLocaleNotFound`.

## Configuration reference

`laravelcrontranslator.DefaultConfig()` returns a `Config` with the following defaults:

| Field | Type | Default | Purpose |
| --- | --- | --- | --- |
| `Locale` | `string` | `"en"` | Default locale used when callers omit `WithLocale` |
| `TimeFormat24Hours` | `bool` | `false` | Use 24-hour clock output (`22:30`) instead of 12-hour (`10:30pm`) |
| `Catalog` | `*crontranslator.Catalog` | `nil` (20 built-in locales) | Optional cloned catalog for custom phrases or extra locales |

Call `cfg.Validate()` to check a configuration before registering it, and `cfg.Clone()` when copying configs between tests.

## Context helpers and Service methods

Once registered, use the package-level context helpers or retrieve the `*Service` with `From(ctx)`:

- `laravelcrontranslator.Translate(ctx, expr, opts...)` translates `expr` using the application's default locale and time format; caller options override the defaults.
- `laravelcrontranslator.TranslateIn(ctx, expr, locale, opts...)` translates `expr` in `locale` while keeping the application's 24-hour preference unless overridden in `opts`.
- `laravelcrontranslator.From(ctx)` returns the registered `*Service` (panics if the package was not registered, matching `laravel.ServicesOf`).
- `laravelcrontranslator.ConfigFrom(ctx)` returns a cloned copy of the validated `Config`.

`*Service` exposes `Translate`, `TranslateIn`, `Translator()`, `Config()`, `Locales()`, and `HasLocale(locale)`. Because `*Service` and its underlying `*crontranslator.Translator` are immutable, one `*Package` value can be reused across parallel `laraveltest.New` tests without shared mutable state.

## Using the service in HTTP handlers

`*web.Request` implements `context.Context`, so pass `r` directly to `Translate` or `TranslateIn`:

```go
r.Post("/schedules/describe", func(r *web.Request) *web.Response {
	var payload struct {
		Expression string `json:"expression"`
		Locale     string `json:"locale"`
	}
	if err := r.BindInto(&payload); err != nil {
		return web.Abort(http.StatusBadRequest)
	}

	var (
		sentence string
		err      error
	)
	if payload.Locale != "" {
		sentence, err = laravelcrontranslator.TranslateIn(r, payload.Expression, payload.Locale)
	} else {
		sentence, err = laravelcrontranslator.Translate(r, payload.Expression)
	}
	if err != nil {
		msg := "invalid cron expression"
		if errors.Is(err, crontranslator.ErrLocaleNotFound) {
			msg = "unsupported locale"
		}
		resp := web.JSON(map[string]string{"error": msg})
		resp.Status = http.StatusUnprocessableEntity
		return resp
	}
	return web.JSON(map[string]string{"description": sentence})
})
```

For schedule validation and next/previous run date computation alongside human-readable sentences, pair this package with [laravel-go-cron](https://oss.bowerbird.si/go-cron/).
