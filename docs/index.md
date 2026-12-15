# laravel-go-cron-translator

Go port of [`lorisleiva/cron-translator`](https://github.com/lorisleiva/cron-translator): turn five-field cron expressions and `@`-macros into human-readable sentences in 20 locales.

The module splits into a dependency-free core (`crontranslator`) that imports only the Go standard library and a Laravel for Go adapter (`laravelcrontranslator`) with application defaults, custom catalog support, and context helpers. It complements [laravel-go-cron](https://oss.bowerbird.si/go-cron/), which parses and evaluates next and previous run dates.

| If you want to… | Read |
| --- | --- |
| Install the package and translate your first cron expression | [Getting started](getting-started.md) |
| Learn supported cron syntax, all 20 locales, pluralization, and custom catalogs | [Locales and syntax](locales-and-syntax.md) |
| Register the Laravel for Go service and use context helpers | [Laravel integration](laravel.md) |
| Follow end-to-end recipes for HTTP APIs, custom locales, and batch rendering | [Cookbook](cookbook.md) |
| Map PHP `CronTranslator` calls and exceptions to Go | [Migrating from PHP](migrating-from-php.md) |
| Diagnose parsing errors, missing locale keys, and formatting quirks | [Troubleshooting](troubleshooting.md) |

See [SECURITY.md](../SECURITY.md) for reporting vulnerabilities.

Community package, not affiliated with Laravel.
