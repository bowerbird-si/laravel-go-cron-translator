// Package crontranslator is a Go port of lorisleiva/cron-translator: turn
// five-field cron expressions and @-macros into human-readable sentences in 20
// built-in locales.
//
// Core package semantics follow lorisleiva/cron-translator v0.5.2 (MIT) while
// staying dependency-free (Go standard library only) and safe for concurrent
// use: built-in locale catalogs are embedded in Go code with no filesystem
// lookups, and [*Expression] and [*Translator] values are immutable once
// constructed.
//
// For Laravel for Go applications, install the adapter in subpackage
// [github.com/bowerbird-si/laravel-go-cron-translator/laravelcrontranslator],
// which registers a configurable application service and context helpers.
package crontranslator
