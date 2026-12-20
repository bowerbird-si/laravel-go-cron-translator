# laravel-go-cron-translator

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-cron-translator/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-cron-translator/actions/workflows/ci.yml) [![status: pre-release](https://img.shields.io/badge/status-pre--release-orange?style=flat)](#status-and-licence) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-cron-translator/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20455%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`lorisleiva/cron-translator`](https://github.com/lorisleiva/cron-translator): turn cron expressions into human-readable sentences in 20 locales.

It aims to produce the same output as the PHP package on Laravel for Go, and is tested against fixtures
that PHP itself generates.

**Status:** in development, not released yet.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-cron-translator
```

```go
package crontranslator_test

import (
	"fmt"

	crontranslator "github.com/bowerbird-si/laravel-go-cron-translator"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	sentence, err := crontranslator.Translate("30 22 * * *")
	if err != nil {
		panic(err)
	}
	fmt.Println(sentence)

	french, err := crontranslator.Translate(
		"30 18 * * *",
		crontranslator.WithLocale("fr"),
		crontranslator.With24HourTime(true),
	)
	if err != nil {
		panic(err)
	}
	fmt.Println(french)
	// Output:
	// Every day at 10:30pm
	// Chaque jour à 18:30
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [lorisleiva/cron-translator](https://github.com/lorisleiva/cron-translator) 0.5.2 (commit `61335e4329c8`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 11 | 11 | 0 | 0 | 455 | 2026-12-15 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-cron-translator/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

All 11 upstream abilities are covered with zero translation output differences across 455 PHP parity fixtures. Go-specific adaptations:

- Locales are embedded in Go code rather than included from disk, preventing path traversal and runtime filesystem errors. Use `crontranslator.DefaultCatalog()` and `WithCatalog` to customize or extend locales.
- Errors returned by `Translate` and `Parse` always match `crontranslator.ErrCronParsing` and also wrap `ErrLocaleNotFound` or `ErrMissingTranslation` when applicable.
- Input length is bounded (`MaxExpressionLength = 1024`, `MaxLocaleLength = 64`), and error snippets are truncated to 64 bytes.

## Installation and configuration

Install the module with Go:

```sh
go get github.com/bowerbird-si/laravel-go-cron-translator
```

Import the dependency-free core package (`github.com/bowerbird-si/laravel-go-cron-translator`) directly, or register the Laravel for Go adapter (`github.com/bowerbird-si/laravel-go-cron-translator/laravelcrontranslator`) in `laravel.Options.Packages`. See the [guide](https://github.com/bowerbird-si/laravel-go-cron-translator/blob/main/docs/index.md) for full configuration and recipes.

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-cron-translator` | `go.laravel.com` v0.3.0 | v0.3.0 | v0.3.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
29 tests · 455 PHP fixtures · 1 fuzz target (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-cron-translator`](https://github.com/bowerbird-si/laravel-rust-cron-translator): the Rust version of this package.
- [`laravel-go-cron`](https://github.com/bowerbird-si/laravel-go-cron): parse and evaluate cron expressions with timezones and DST.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [lorisleiva/cron-translator](https://github.com/lorisleiva/cron-translator). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
