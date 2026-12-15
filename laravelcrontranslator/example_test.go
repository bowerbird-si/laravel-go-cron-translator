package laravelcrontranslator_test

import (
	"context"
	"fmt"
	"log"

	"github.com/bowerbird-si/laravel-go-cron-translator/laravelcrontranslator"
	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
)

// Register laravelcrontranslator in a Laravel for Go application with a default
// locale and 24-hour time formatting, then translate expressions through the
// application context.
func Example() {
	app, err := laravel.New(laravel.Options{
		Config: laraveltest.Config(),
		Packages: []laravel.Package{
			laravelcrontranslator.New(func(cfg *laravelcrontranslator.Config) {
				cfg.Locale = "fr"
				cfg.TimeFormat24Hours = true
			}),
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = app.Close() }()

	ctx := app.Context(context.Background())

	sentence, err := laravelcrontranslator.Translate(ctx, "30 18 * * *")
	if err != nil {
		log.Fatal(err)
	}
	english, err := laravelcrontranslator.TranslateIn(ctx, "30 18 * * *", "en")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(sentence)
	fmt.Println(english)
	// Output:
	// Chaque jour à 18:30
	// Every day at 18:30
}
