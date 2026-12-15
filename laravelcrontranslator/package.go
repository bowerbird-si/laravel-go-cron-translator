package laravelcrontranslator

import (
	"context"
	"errors"
	"fmt"
	"slices"

	crontranslator "github.com/bowerbird-si/laravel-go-cron-translator"
	laravel "go.laravel.com"
)

// Package installs the cron translator [*Service] into a Laravel for Go
// application. Its zero value installs [DefaultConfig]. Register builds fresh
// immutable state per application, so one Package value can be reused across
// parallel tests.
type Package struct {
	configure []func(cfg *Config)
}

// New returns a [*Package] with optional configuration callbacks applied in
// order on top of [DefaultConfig]:
//
//	laravel.Options{
//		Packages: []laravel.Package{
//			laravelcrontranslator.New(func(cfg *laravelcrontranslator.Config) {
//				cfg.Locale = "fr"
//				cfg.TimeFormat24Hours = true
//			}),
//		},
//	}
func New(configure ...func(cfg *Config)) *Package {
	return &Package{configure: slices.Clone(configure)}
}

// Register validates configuration and installs [*Service] into app. Returning
// an error prevents the Laravel application from starting with an unknown
// default locale.
func (p *Package) Register(app *laravel.Registrar) error {
	if app == nil {
		return errors.New("laravelcrontranslator: registrar is nil")
	}

	cfg := DefaultConfig()
	if p != nil {
		for _, change := range p.configure {
			if change != nil {
				change(&cfg)
			}
		}
	}
	if cfg.Locale == "" {
		cfg.Locale = crontranslator.DefaultLocale
	}

	tr, err := cfg.build()
	if err != nil {
		return fmt.Errorf("laravelcrontranslator: %w", err)
	}

	svc := &Service{
		translator: tr,
		config:     cfg.Clone(),
	}
	app.Services(svc)
	return nil
}

// Service translates cron expressions using the application's configured
// default locale, 12/24-hour preference, and locale catalog. A [*Service] is
// immutable and safe for concurrent use.
type Service struct {
	translator *crontranslator.Translator
	config     Config
}

// Translator returns the underlying immutable [*crontranslator.Translator].
func (s *Service) Translator() *crontranslator.Translator {
	return s.translator
}

// Config returns a copy of the validated [Config] installed for this
// application.
func (s *Service) Config() Config {
	return s.config.Clone()
}

// Locales returns the sorted list of locale codes available in this service.
func (s *Service) Locales() []string {
	return s.translator.Locales()
}

// HasLocale reports whether locale is available in this service.
func (s *Service) HasLocale(locale string) bool {
	return s.translator.HasLocale(locale)
}

// Translate turns expr into a human-readable sentence using the application's
// configured defaults. Caller-provided options override the defaults.
//
// PHP equivalent: Lorisleiva\CronTranslator\CronTranslator::translate($cron, $locale, $timeFormat24hours).
func (s *Service) Translate(expr string, opts ...crontranslator.Option) (string, error) {
	return s.translator.Translate(expr, opts...)
}

// TranslateIn turns expr into a human-readable sentence in the given locale,
// keeping the application's 24-hour time default unless overridden in opts.
//
// PHP equivalent: Lorisleiva\CronTranslator\CronTranslator::translate($cron, $locale, $timeFormat24hours).
func (s *Service) TranslateIn(expr, locale string, opts ...crontranslator.Option) (string, error) {
	all := make([]crontranslator.Option, 0, len(opts)+1)
	all = append(all, crontranslator.WithLocale(locale))
	all = append(all, opts...)
	return s.translator.Translate(expr, all...)
}

// From returns the application's registered [*Service]. Like
// [laravel.ServicesOf], it panics when ctx does not carry an application that
// registered [Package].
func From(ctx context.Context) *Service {
	return laravel.ServicesOf[*Service](ctx)
}

// ConfigFrom returns a copy of the application's validated [Config].
func ConfigFrom(ctx context.Context) Config {
	return From(ctx).Config()
}

// Translate turns expr into a human-readable sentence using the application's
// registered [*Service].
func Translate(ctx context.Context, expr string, opts ...crontranslator.Option) (string, error) {
	return From(ctx).Translate(expr, opts...)
}

// TranslateIn turns expr into a human-readable sentence in locale using the
// application's registered [*Service].
func TranslateIn(ctx context.Context, expr, locale string, opts ...crontranslator.Option) (string, error) {
	return From(ctx).TranslateIn(expr, locale, opts...)
}
