package laravelcrontranslator_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	crontranslator "github.com/bowerbird-si/laravel-go-cron-translator"
	"github.com/bowerbird-si/laravel-go-cron-translator/laravelcrontranslator"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func TestPackageRegistersServiceAndHelpers(t *testing.T) {
	t.Parallel()

	cat := crontranslator.DefaultCatalog()
	if err := cat.SetField("fr", "extended.@reboot", "exécuter une fois au démarrage"); err != nil {
		t.Fatalf("SetField: %v", err)
	}

	pkg := laravelcrontranslator.New(func(cfg *laravelcrontranslator.Config) {
		cfg.Locale = "fr"
		cfg.TimeFormat24Hours = true
		cfg.Catalog = cat
	})

	app1 := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{pkg},
	})
	app2 := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{&laravelcrontranslator.Package{}},
	})

	// Mutating the original catalog after app creation must not affect app1.
	_ = cat.SetField("fr", "extended.@reboot", "mutated")

	ctx1 := app1.Context()
	cfg := laravelcrontranslator.ConfigFrom(ctx1)
	if cfg.Locale != "fr" || !cfg.TimeFormat24Hours {
		t.Fatalf("unexpected ConfigFrom: %+v", cfg)
	}
	if cfg.Catalog != nil {
		_ = cfg.Catalog.SetField("fr", "extended.@reboot", "leaked")
	}

	got, err := laravelcrontranslator.Translate(ctx1, "30 18 * * *")
	if err != nil || got != "Chaque jour à 18:30" {
		t.Errorf("Translate(30 18 * * *) = (%q, %v), want (%q, nil)", got, err, "Chaque jour à 18:30")
	}

	reboot, err := laravelcrontranslator.Translate(ctx1, "@reboot")
	if err != nil || reboot != "Exécuter une fois au démarrage" {
		t.Errorf("Translate(@reboot) = (%q, %v), want (%q, nil)", reboot, err, "Exécuter une fois au démarrage")
	}

	en12h, err := laravelcrontranslator.TranslateIn(ctx1, "30 18 * * *", "en", crontranslator.With24HourTime(false))
	if err != nil || en12h != "Every day at 6:30pm" {
		t.Errorf("TranslateIn(en, 12h) = (%q, %v), want (%q, nil)", en12h, err, "Every day at 6:30pm")
	}

	svc := laravelcrontranslator.From(ctx1)
	if !svc.HasLocale("fr") || svc.HasLocale("xx") || len(svc.Locales()) != 20 {
		t.Errorf("unexpected service locales: has(fr)=%v has(xx)=%v count=%d", svc.HasLocale("fr"), svc.HasLocale("xx"), len(svc.Locales()))
	}
	if svc.Translator() == nil {
		t.Error("Service.Translator() returned nil")
	}

	// Zero-value Package uses English, 12-hour format, and default catalog.
	ctx2 := app2.Context()
	got2, err := laravelcrontranslator.Translate(ctx2, "30 18 * * *")
	if err != nil || got2 != "Every day at 6:30pm" {
		t.Errorf("zero-value Translate = (%q, %v), want (%q, nil)", got2, err, "Every day at 6:30pm")
	}
	if _, err := laravelcrontranslator.TranslateIn(ctx2, "@reboot", "fr"); !errors.Is(err, crontranslator.ErrMissingTranslation) {
		t.Errorf("app2 unexpectedly saw app1's custom catalog: err=%v", err)
	}
}

func TestPackageRejectsInvalidConfig(t *testing.T) {
	t.Parallel()

	if err := (&laravelcrontranslator.Package{}).Register(nil); err == nil {
		t.Error("Register(nil) returned nil, want error")
	}

	cfg := laravelcrontranslator.Config{Locale: "nonexistent"}
	if err := cfg.Validate(); !errors.Is(err, crontranslator.ErrLocaleNotFound) {
		t.Errorf("Config.Validate() = %v, want ErrLocaleNotFound", err)
	}

	app, err := laravel.New(laravel.Options{
		Config: laraveltest.Config(),
		Packages: []laravel.Package{
			laravelcrontranslator.New(func(cfg *laravelcrontranslator.Config) {
				cfg.Locale = "nonexistent"
			}),
		},
	})
	if err == nil {
		_ = app.Close()
		t.Fatal("laravel.New with invalid locale succeeded, want error")
	}
}

func TestFromPanicsWithoutRegisteredPackage(t *testing.T) {
	t.Parallel()

	defer func() {
		if recover() == nil {
			t.Fatal("expected From(context.Background()) to panic")
		}
	}()
	_ = laravelcrontranslator.From(context.Background())
}

func TestTranslateEndToEndHTTP(t *testing.T) {
	t.Parallel()

	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{
			laravelcrontranslator.New(func(cfg *laravelcrontranslator.Config) {
				cfg.Locale = "en"
				cfg.TimeFormat24Hours = true
			}),
		},
		Routes: laravel.Routes{
			API: func(r *routing.Router, _ *config.Config) {
				r.Post("/schedules/describe", func(r *web.Request) *web.Response {
					var payload struct {
						Expression string `json:"expression"`
						Locale     string `json:"locale"`
					}
					if err := r.BindInto(&payload); err != nil {
						return web.Abort(http.StatusBadRequest)
					}
					var (
						sentence string
						err      error
					)
					if payload.Locale != "" {
						sentence, err = laravelcrontranslator.TranslateIn(r, payload.Expression, payload.Locale)
					} else {
						sentence, err = laravelcrontranslator.Translate(r, payload.Expression)
					}
					if err != nil {
						msg := "invalid cron expression"
						if errors.Is(err, crontranslator.ErrLocaleNotFound) {
							msg = "unsupported locale"
						}
						resp := web.JSON(map[string]string{"error": msg})
						resp.Status = http.StatusUnprocessableEntity
						return resp
					}
					return web.JSON(map[string]string{"description": sentence})
				})
			},
		},
	})

	res := client.PostJSON("/api/schedules/describe", map[string]any{
		"expression": "30 22 * * *",
	})
	res.AssertStatus(http.StatusOK)
	res.AssertJSONPath("description", "Every day at 22:30")

	resFR := client.PostJSON("/api/schedules/describe", map[string]any{
		"expression": "0 16 * * 1",
		"locale":     "fr",
	})
	resFR.AssertStatus(http.StatusOK)
	resFR.AssertJSONPath("description", "Chaque lundi à 16:00")

	resBadLocale := client.PostJSON("/api/schedules/describe", map[string]any{
		"expression": "* * * * *",
		"locale":     "xx",
	})
	resBadLocale.AssertStatus(http.StatusUnprocessableEntity)
	resBadLocale.AssertJSONPath("error", "unsupported locale")

	resBadExpr := client.PostJSON("/api/schedules/describe", map[string]any{
		"expression": "not-a-cron",
	})
	resBadExpr.AssertStatus(http.StatusUnprocessableEntity)
	resBadExpr.AssertJSONPath("error", "invalid cron expression")
}
