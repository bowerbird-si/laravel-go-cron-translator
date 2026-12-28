# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.2.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Migration from 0.1

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-cron-translator v0.1.1
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-cron-translator@v0.2.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-cron-translator v0.2.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.1.1] - 2026-12-22

### Fixed

- Apply the full unconditional Unicode `SpecialCasing` uppercase mappings in `mbUcfirst` (`ß` → `SS`, `ﬀ` → `FF`, `ŉ` → `ʼN`, `ǰ` → `J̌`, and all other multi-rune uppercase expansions), matching PHP's `mb_strtoupper` while keeping the core package standard-library only (closes #8).

### Changed

- Deduplicated option resolution between `Translator.Translate` and `resolveOptions`.
- Replaced hand-written fixture counts in `docs/home.toml` and `docs/migrating-from-php.md` with references to the generated parity table, and documented the `MaxExpressionLength` difference alongside the Rust twin in `README.md`.

## [0.1.0] - 2026-12-20

### Added

- Framework-free `github.com/bowerbird-si/laravel-go-cron-translator` package porting `lorisleiva/cron-translator` v0.5.2 across all 20 bundled locales (`ar`, `cs`, `da`, `de`, `en`, `es`, `fr`, `hi`, `lv`, `nl`, `pl`, `pt`, `ro`, `ru`, `sk`, `tr`, `ua`, `vi`, `zh`, `zh-TW`), grammatical cases (`nominative` and `dative`), extended `@`-macros, 12-hour and 24-hour formatting, and Slavic and two-form pluralization. It depends on the standard library only.
- `Translator` with the options `WithLocale`, `With24HourTime` and `WithCatalog`; `Parse`, `ParseField` and `Pluralize`; and a `Catalog` for custom and overridden locales.
- Typed errors: every translation error matches `ErrCronParsing` and also `ErrLocaleNotFound`, `ErrMissingTranslation` or `ErrMissingPluralForm`.
- Laravel for Go v0.4.0 adapter package `laravelcrontranslator` with `Package`, `Service`, `Config` and the context helpers `From`, `Translate` and `TranslateIn`.
- 561 PHP 8.5 conformance fixtures shared with the Rust port, across a 12-row coverage matrix (`full` parity: 11 covered, 1 diverged).
- One documented difference from PHP: a number wider than 64 bits is a parse error where PHP saturates it to `PHP_INT_MAX` (`parse.integer_range`).
- User documentation in `docs/` (`getting-started`, `locales-and-syntax`, `laravel`, `cookbook`, `migrating-from-php`, `troubleshooting`, and `home.toml`).
