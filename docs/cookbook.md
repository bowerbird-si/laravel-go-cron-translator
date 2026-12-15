# Cookbook

End-to-end recipes for describing cron schedules in HTTP endpoints, customizing missing locale keys, inspecting parsed fields, and rendering localized schedule summaries concurrently.

## Recipe 1: Describe schedules in an HTTP API with per-request locales

**Goal:** Build a JSON endpoint that turns user-submitted cron expressions into human-readable descriptions in the caller's requested locale, with distinct validation responses for unknown locales and invalid syntax.

**Setup:** Register `laravelcrontranslator.New` in `laravel.Options.Packages`.

```go
client := laraveltest.New(t, laravel.Options{
	Packages: []laravel.Package{
		laravelcrontranslator.New(func(cfg *laravelcrontranslator.Config) {
			cfg.Locale = "en"
			cfg.TimeFormat24Hours = true
		}),
	},
	Routes: laravel.Routes{
		API: func(r *routing.Router, _ *config.Config) {
			r.Post("/schedules/describe", func(r *web.Request) *web.Response {
				var req struct {
					Expression string `json:"expression"`
					Locale     string `json:"locale"`
				}
				if err := r.BindInto(&req); err != nil {
					return web.Abort(http.StatusBadRequest)
				}

				locale := req.Locale
				if locale == "" {
					locale = laravelcrontranslator.ConfigFrom(r).Locale
				}
				sentence, err := laravelcrontranslator.TranslateIn(r, req.Expression, locale)
				if err != nil {
					code := "invalid_expression"
					if errors.Is(err, crontranslator.ErrLocaleNotFound) {
						code = "unsupported_locale"
					} else if errors.Is(err, crontranslator.ErrMissingTranslation) {
						code = "missing_locale_phrase"
					}
					resp := web.JSON(map[string]string{"code": code})
					resp.Status = http.StatusUnprocessableEntity
					return resp
				}
				return web.JSON(map[string]string{
					"locale":      locale,
					"description": sentence,
				})
			})
		},
	},
})
```

**How it works and pitfalls:** Every failure from `Translate` and `TranslateIn` matches `crontranslator.ErrCronParsing`. Check `ErrLocaleNotFound` and `ErrMissingTranslation` first so your API can return actionable error codes without exposing raw internal details.

## Recipe 2: Fill upstream locale gaps (`@reboot` in French and weekday lists in Polish)

**Goal:** Support `@reboot` in French and discrete weekday lists (`0 9 * * 1,4`) in Polish without modifying global defaults.

**Setup:** Clone `crontranslator.DefaultCatalog()` and register the missing keys before constructing a `*crontranslator.Translator` or passing the catalog into `laravelcrontranslator.Config`.

```go
cat := crontranslator.DefaultCatalog()
if err := cat.SetField("fr", "extended.@reboot", "exécuter une fois au démarrage"); err != nil {
	return err
}
if err := cat.SetField("pl", "connector.and", "i"); err != nil {
	return err
}

tr, err := crontranslator.New(
	crontranslator.WithCatalog(cat),
	crontranslator.With24HourTime(true),
)
if err != nil {
	return err
}

frReboot, err := tr.Translate("@reboot", crontranslator.WithLocale("fr"))
// Exécuter une fois au démarrage

plDays, err := tr.Translate("0 9 * * 1,4", crontranslator.WithLocale("pl"))
// W poniedziałek i w czwartek o 9:00
```

**How it works and pitfalls:** `DefaultCatalog()` returns an isolated copy and `New` clones it again. Global calls to `crontranslator.Translate` keep exact upstream PHP v0.5.2 parity and still return `ErrMissingTranslation` for those keys.

## Recipe 3: Parse once and render across multiple user locales

**Goal:** Avoid re-parsing the same cron expression when displaying a schedule to users in several locales (for example in an email digest or admin overview).

**Setup:** Use the core `crontranslator` package (`Parse` plus `(*Expression).Translate`).

```go
expr, err := crontranslator.Parse("0 9 * * 1,3,5")
if err != nil {
	return err
}

locales := []string{"en", "de", "fr", "es"}
descriptions := make(map[string]string, len(locales))
for _, loc := range locales {
	out, err := expr.Translate(
		crontranslator.WithLocale(loc),
		crontranslator.With24HourTime(true),
	)
	if err != nil {
		return err
	}
	descriptions[loc] = out
}
// en: Every Monday, Wednesday and Friday at 9:00
// de: Jeden Montag, Mittwoch und Freitag um 9:00 Uhr
// fr: Chaque lundi, mercredi et vendredi à 9:00
// es: Cada lunes, miércoles y viernes a las 9:00
```

**How it works and pitfalls:** `*crontranslator.Expression` is immutable once parsed, so you can safely cache it and call `expr.Translate(...)` concurrently from multiple goroutines. Note that `Parse` already expands `@daily` and the other seven macros (`expr.Expanded()` returns `"0 0 * * *"`).

## Recipe 4: Inspect field types before rendering a schedule badge

**Goal:** Classify a cron expression's cadence (for example to group jobs in a dashboard by whether they run on startup, every minute, or on specific weekdays) alongside its human-readable sentence.

**Setup:** Use `crontranslator.Parse` and inspect `IsExtended()`, `Minute()`, `Hour()`, `Day()`, `Month()`, and `Weekday()`.

```go
func describeJob(raw string) (cadence string, sentence string, err error) {
	expr, err := crontranslator.Parse(raw)
	if err != nil {
		return "", "", err
	}
	sentence, err = expr.Translate(crontranslator.With24HourTime(true))
	if err != nil {
		return "", "", err
	}

	switch {
	case expr.IsExtended():
		cadence = "startup"
	case expr.Minute().Type() == crontranslator.FieldEvery && expr.Hour().Type() == crontranslator.FieldEvery:
		cadence = "high-frequency"
	case expr.Weekday().Type() != crontranslator.FieldEvery:
		cadence = "weekly"
	default:
		cadence = "scheduled"
	}
	return cadence, sentence, nil
}
```

**How it works and pitfalls:** `crontranslator` focuses on human-readable sentences and does not validate full calendar constraints such as February 30. When your application also needs strict cron validation or next/previous run timestamps, validate and evaluate expressions with [laravel-go-cron](https://oss.bowerbird.si/go-cron/).
