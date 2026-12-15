package laravelcrontranslator

import (
	"fmt"

	crontranslator "github.com/bowerbird-si/laravel-go-cron-translator"
)

// Config configures the [Package] service registered into a Laravel for Go
// application.
type Config struct {
	// Locale is the default translation locale used when callers do not pass
	// [crontranslator.WithLocale]. Defaults to [crontranslator.DefaultLocale]
	// ("en") and must exist in [Config.Catalog] (or the 20 built-in locales when
	// Catalog is nil).
	Locale string

	// TimeFormat24Hours controls whether hours default to 24-hour notation
	// (e.g. "22:30") instead of 12-hour am/pm notation (default false).
	TimeFormat24Hours bool

	// Catalog optionally overrides the locale catalog used by the application's
	// [*crontranslator.Translator]. When nil, the 20 built-in locales from
	// [crontranslator.DefaultCatalog] are used. The catalog is cloned during
	// [Package.Register] so later mutations cannot affect the running service.
	Catalog *crontranslator.Catalog
}

// DefaultConfig returns a [Config] populated with safe defaults (English,
// 12-hour clock, built-in locale catalog).
func DefaultConfig() Config {
	return Config{
		Locale: crontranslator.DefaultLocale,
	}
}

// Clone returns a copy of c with a freshly cloned [Config.Catalog] when set.
func (c Config) Clone() Config {
	if c.Catalog != nil {
		c.Catalog = c.Catalog.Clone()
	}
	return c
}

// Validate checks every field of c and returns an error if the configured
// locale does not exist in the active catalog.
func (c Config) Validate() error {
	_, err := c.build()
	return err
}

func (c Config) build() (*crontranslator.Translator, error) {
	locale := c.Locale
	if locale == "" {
		locale = crontranslator.DefaultLocale
	}
	opts := []crontranslator.Option{
		crontranslator.WithLocale(locale),
		crontranslator.With24HourTime(c.TimeFormat24Hours),
	}
	if c.Catalog != nil {
		opts = append(opts, crontranslator.WithCatalog(c.Catalog))
	}
	tr, err := crontranslator.New(opts...)
	if err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	return tr, nil
}
