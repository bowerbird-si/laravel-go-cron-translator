// Package laravelcrontranslator integrates
// [github.com/bowerbird-si/laravel-go-cron-translator] with a Laravel for Go
// application ([go.laravel.com]).
//
// Register [New] (or the zero value [&Package{}]) in [laravel.Options.Packages]
// to install a concurrency-safe [*Service] configured with the application's
// default locale, 12-hour or 24-hour clock preference, and optional custom
// locale [*crontranslator.Catalog]. Use [Translate], [TranslateIn], or [From]
// from handlers, commands, or jobs.
package laravelcrontranslator
