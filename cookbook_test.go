package crontranslator_test

import (
	"testing"

	crontranslator "github.com/bowerbird-si/laravel-go-cron-translator"
)

func TestCookbookFillLocaleGaps(t *testing.T) {
	t.Parallel()

	cat := crontranslator.DefaultCatalog()
	if err := cat.SetField("fr", "extended.@reboot", "exécuter une fois au démarrage"); err != nil {
		t.Fatalf("SetField fr: %v", err)
	}
	if err := cat.SetField("pl", "connector.and", "i"); err != nil {
		t.Fatalf("SetField pl: %v", err)
	}

	tr, err := crontranslator.New(
		crontranslator.WithCatalog(cat),
		crontranslator.With24HourTime(true),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	frReboot, err := tr.Translate("@reboot", crontranslator.WithLocale("fr"))
	if err != nil || frReboot != "Exécuter une fois au démarrage" {
		t.Fatalf("fr @reboot = (%q, %v), want (%q, nil)", frReboot, err, "Exécuter une fois au démarrage")
	}

	plDays, err := tr.Translate("0 9 * * 1,4", crontranslator.WithLocale("pl"))
	if err != nil || plDays != "W poniedziałek i w czwartek o 9:00" {
		t.Fatalf("pl 0 9 * * 1,4 = (%q, %v), want (%q, nil)", plDays, err, "W poniedziałek i w czwartek o 9:00")
	}
}

func TestCookbookParseOnceRenderManyLocales(t *testing.T) {
	t.Parallel()

	expr, err := crontranslator.Parse("0 9 * * 1,3,5")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	want := map[string]string{
		"en": "Every Monday, Wednesday and Friday at 9:00",
		"de": "Jeden Montag, Mittwoch und Freitag um 9:00 Uhr",
		"fr": "Chaque lundi, mercredi et vendredi à 9:00",
		"es": "Cada lunes, miércoles y viernes a las 9:00",
	}

	for loc, expected := range want {
		got, err := expr.Translate(
			crontranslator.WithLocale(loc),
			crontranslator.With24HourTime(true),
		)
		if err != nil {
			t.Fatalf("Translate(%s): %v", loc, err)
		}
		if got != expected {
			t.Errorf("locale %s = %q, want %q", loc, got, expected)
		}
	}
}

func TestCookbookInspectFieldTypes(t *testing.T) {
	t.Parallel()

	describeJob := func(raw string) (cadence string, sentence string, err error) {
		expr, err := crontranslator.Parse(raw)
		if err != nil {
			return "", "", err
		}
		sentence, err = expr.Translate(crontranslator.With24HourTime(true))
		if err != nil {
			return "", "", err
		}

		switch {
		case expr.IsExtended():
			cadence = "startup"
		case expr.Minute().Type() == crontranslator.FieldEvery && expr.Hour().Type() == crontranslator.FieldEvery:
			cadence = "high-frequency"
		case expr.Weekday().Type() != crontranslator.FieldEvery:
			cadence = "weekly"
		default:
			cadence = "scheduled"
		}
		return cadence, sentence, nil
	}

	tests := []struct {
		raw          string
		wantCadence  string
		wantSentence string
	}{
		{"@reboot", "startup", "Run once at startup"},
		{"* * * * *", "high-frequency", "Every minute"},
		{"0 9 * * 1,3,5", "weekly", "Every Monday, Wednesday and Friday at 9:00"},
		{"30 22 * * *", "scheduled", "Every day at 22:30"},
	}

	for _, tc := range tests {
		cadence, sentence, err := describeJob(tc.raw)
		if err != nil {
			t.Fatalf("describeJob(%q) error: %v", tc.raw, err)
		}
		if cadence != tc.wantCadence || sentence != tc.wantSentence {
			t.Errorf("describeJob(%q) = (%q, %q), want (%q, %q)", tc.raw, cadence, sentence, tc.wantCadence, tc.wantSentence)
		}
	}
}
