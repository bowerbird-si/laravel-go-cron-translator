package laravelcrontranslator_test

import (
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

func TestCookbookHTTPDescribeEndpoint(t *testing.T) {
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
					var req struct {
						Expression string `json:"expression"`
						Locale     string `json:"locale"`
					}
					if err := r.BindInto(&req); err != nil {
						return web.Abort(http.StatusBadRequest)
					}

					locale := req.Locale
					if locale == "" {
						locale = laravelcrontranslator.ConfigFrom(r).Locale
					}
					sentence, err := laravelcrontranslator.TranslateIn(r, req.Expression, locale)
					if err != nil {
						code := "invalid_expression"
						if errors.Is(err, crontranslator.ErrLocaleNotFound) {
							code = "unsupported_locale"
						} else if errors.Is(err, crontranslator.ErrMissingTranslation) {
							code = "missing_locale_phrase"
						}
						resp := web.JSON(map[string]string{"code": code})
						resp.Status = http.StatusUnprocessableEntity
						return resp
					}
					return web.JSON(map[string]string{
						"locale":      locale,
						"description": sentence,
					})
				})
			},
		},
	})

	ok := client.PostJSON("/api/schedules/describe", map[string]any{
		"expression": "30 18 * * *",
		"locale":     "fr",
	})
	ok.AssertStatus(http.StatusOK)
	ok.AssertJSONPath("locale", "fr")
	ok.AssertJSONPath("description", "Chaque jour à 18:30")

	missingKey := client.PostJSON("/api/schedules/describe", map[string]any{
		"expression": "@reboot",
		"locale":     "fr",
	})
	missingKey.AssertStatus(http.StatusUnprocessableEntity)
	missingKey.AssertJSONPath("code", "missing_locale_phrase")

	badLoc := client.PostJSON("/api/schedules/describe", map[string]any{
		"expression": "* * * * *",
		"locale":     "zz",
	})
	badLoc.AssertStatus(http.StatusUnprocessableEntity)
	badLoc.AssertJSONPath("code", "unsupported_locale")
}
