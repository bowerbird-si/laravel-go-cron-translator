# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

### Added

- Framework-free `github.com/bowerbird-si/laravel-go-cron-translator` package porting `lorisleiva/cron-translator` v0.5.2 across all 20 bundled locales (`ar`, `cs`, `da`, `de`, `en`, `es`, `fr`, `hi`, `lv`, `nl`, `pl`, `pt`, `ro`, `ru`, `sk`, `tr`, `ua`, `vi`, `zh`, `zh-TW`), grammatical cases (`nominative` and `dative`), extended `@`-macros, 12-hour and 24-hour formatting, and Slavic and two-form pluralization. It depends on the standard library only.
- `Translator` with the options `WithLocale`, `With24HourTime` and `WithCatalog`; `Parse`, `ParseField` and `Pluralize`; and a `Catalog` for custom and overridden locales.
- Laravel for Go v0.4.0 adapter package `laravelcrontranslator` with `Package`, `Service`, `Config` and the context helpers `From`, `Translate` and `TranslateIn`.
- User documentation in `docs/` (`getting-started`, `locales-and-syntax`, `laravel`, `cookbook`, `migrating-from-php`, `troubleshooting`, and `home.toml`).
