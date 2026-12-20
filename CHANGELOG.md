# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.1.0] - 2026-12-20

### Added

- Framework-free `github.com/bowerbird-si/laravel-go-cron-translator` package porting `lorisleiva/cron-translator` v0.5.2 across all 20 bundled locales (`ar`, `cs`, `da`, `de`, `en`, `es`, `fr`, `hi`, `lv`, `nl`, `pl`, `pt`, `ro`, `ru`, `sk`, `tr`, `ua`, `vi`, `zh`, `zh-TW`), grammatical cases (`nominative` and `dative`), extended `@`-macros, 12-hour and 24-hour formatting, and Slavic and two-form pluralization. It depends on the standard library only.
- `Translator` with the options `WithLocale`, `With24HourTime` and `WithCatalog`; `Parse`, `ParseField` and `Pluralize`; and a `Catalog` for custom and overridden locales.
- Typed errors: every translation error matches `ErrCronParsing` and also `ErrLocaleNotFound`, `ErrMissingTranslation` or `ErrMissingPluralForm`.
- Laravel for Go v0.4.0 adapter package `laravelcrontranslator` with `Package`, `Service`, `Config` and the context helpers `From`, `Translate` and `TranslateIn`.
- 561 PHP 8.5 conformance fixtures shared with the Rust port, across a 12-row coverage matrix (`full` parity: 11 covered, 1 diverged).
- One documented difference from PHP: a number wider than 64 bits is a parse error where PHP saturates it to `PHP_INT_MAX` (`parse.integer_range`).
- User documentation in `docs/` (`getting-started`, `locales-and-syntax`, `laravel`, `cookbook`, `migrating-from-php`, `troubleshooting`, and `home.toml`).
