# Getting started

Install `laravel-go-cron-translator`, translate five-field cron expressions and `@`-macros in English or another built-in locale, and wire up the Laravel for Go package.

## Prerequisites

- Go 1.27 or newer.
- Optional: a Laravel for Go application (`go.laravel.com`) if you want to use the `laravelcrontranslator` adapter subpackage. The root `crontranslator` package has no third-party dependencies.

## Install

```shellscript
go get github.com/bowerbird-si/laravel-go-cron-translator
```

## Translate your first expression

Call `crontranslator.Translate` with a standard five-field cron expression or `@`-macro. Pass `WithLocale` and `With24HourTime` when you need a locale other than English or 24-hour clock output:

```go
package main

import (
	"fmt"
	"log"

	crontranslator "github.com/bowerbird-si/laravel-go-cron-translator"
)

func main() {
	sentence, err := crontranslator.Translate("30 22 * * *")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(sentence)

	french, err := crontranslator.Translate(
		"30 18 * * *",
		crontranslator.WithLocale("fr"),
		crontranslator.With24HourTime(true),
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(french)
}
```

Output:

```text
Every day at 10:30pm
Chaque jour à 18:30
```

## Reuse a configured Translator

When an application or worker translates many expressions with the same defaults, construct a `*crontranslator.Translator` once. `New` validates that the default locale exists in the active catalog, and the returned translator is immutable and safe for concurrent use:

```go
tr, err := crontranslator.New(
	crontranslator.WithLocale("de"),
	crontranslator.With24HourTime(true),
)
if err != nil {
	return err
}

out, err := tr.Translate("30 18 * * 1")
// Jeden Montag um 18:30 Uhr
```

## Add Laravel for Go integration

Register `laravelcrontranslator.New` in `laravel.Options.Packages` so handlers, commands, and jobs share one validated configuration through the request or application context:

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

sentence, err := laravelcrontranslator.Translate(app.Context(context.Background()), "30 18 * * *")
// Chaque jour à 18:30
```

## Next

- Read [Locales and syntax](locales-and-syntax.md) for the full list of 20 built-in locales, cron syntax rules, pluralization, and custom catalogs.
- Read [Laravel integration](laravel.md) for adapter configuration and HTTP handler usage.
- Read [Cookbook](cookbook.md) for complete recipes including extending locales and describing schedules over HTTP.
