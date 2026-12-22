package crontranslator

import (
	"errors"
	"strings"
	"sync"
	"testing"
)

func TestTranslateEveryAndOnceCombinations(t *testing.T) {
	t.Parallel()

	cases := []struct {
		expr string
		want string
	}{
		// All 32 (2^5) combinations of Every and Once.
		{"* * * * *", "Every minute"},
		{"* * * * 0", "Every minute on Sundays"},
		{"* * * 1 *", "Every minute on January"},
		{"* * * 1 0", "Every minute on Sundays on January"},
		{"* * 1 * *", "Every minute on the 1st of every month"},
		{"* * 1 * 0", "Every minute on Sundays on the 1st of every month"},
		{"* * 1 1 *", "Every minute on January the 1st"},
		{"* * 1 1 0", "Every minute on Sundays on January the 1st"},
		{"* 0 * * *", "Every minute at 12am"},
		{"* 0 * * 0", "Every minute on Sundays at 12am"},
		{"* 0 * 1 *", "Every minute on January at 12am"},
		{"* 0 * 1 0", "Every minute on Sundays on January at 12am"},
		{"* 0 1 * *", "Every minute on the 1st of every month at 12am"},
		{"* 0 1 * 0", "Every minute on Sundays on the 1st of every month at 12am"},
		{"* 0 1 1 *", "Every minute on January the 1st at 12am"},
		{"* 0 1 1 0", "Every minute on Sundays on January the 1st at 12am"},
		{"0 * * * *", "Once an hour"},
		{"0 * * * 0", "Once an hour on Sundays"},
		{"0 * * 1 *", "Once an hour on January"},
		{"0 * * 1 0", "Once an hour on Sundays on January"},
		{"0 * 1 * *", "Once an hour on the 1st of every month"},
		{"0 * 1 * 0", "Once an hour on Sundays on the 1st of every month"},
		{"0 * 1 1 *", "Once an hour on January the 1st"},
		{"0 * 1 1 0", "Once an hour on Sundays on January the 1st"},
		{"0 0 * * *", "Every day at 12:00am"},
		{"0 0 * * 0", "Every Sunday at 12:00am"},
		{"0 0 * 1 *", "Every day on January at 12:00am"},
		{"0 0 * 1 0", "Every Sunday on January at 12:00am"},
		{"0 0 1 * *", "The 1st of every month at 12:00am"},
		{"0 0 1 * 0", "The 1st of every month on Sundays at 12:00am"},
		{"0 0 1 1 *", "Every year on January the 1st at 12:00am"},
		{"0 0 1 1 0", "On Sundays on January the 1st at 12:00am"},

		// Additional realistic combinations.
		{"0 12 1 1 *", "Every year on January the 1st at 12:00pm"},
		{"* 15 * * 1", "Every minute on Mondays at 3pm"},
		{"* * 3 1 *", "Every minute on January the 3rd"},
		{"* * * 4 1", "Every minute on Mondays on April"},
		{"10 15 22 4 1", "On Mondays on April the 22nd at 3:10pm"},
		{"0 22 * * *", "Every day at 10:00pm"},
		{"0 9 * * *", "Every day at 9:00am"},
		{"0 16 * * 1", "Every Monday at 4:00pm"},
		{"0 0 * * 7", "Every Sunday at 12:00am"},
		{"00 09 * * *", "Every day at 9:00am"},
	}

	for _, tc := range cases {
		got, err := Translate(tc.expr)
		if err != nil {
			t.Fatalf("Translate(%q) unexpected error: %v", tc.expr, err)
		}
		if got != tc.want {
			t.Errorf("Translate(%q) = %q, want %q", tc.expr, got, tc.want)
		}
	}
}

func TestTranslateMultiple(t *testing.T) {
	t.Parallel()

	cases := []struct {
		expr string
		want string
	}{
		{"* 8,18 * * *", "Every minute 2 hours a day"},
		{"* 8,18,20 * * *", "Every minute 3 hours a day"},
		{"* 1-20 * * *", "Every minute 20 hours a day"},
		{"0,30 * * * *", "Twice an hour"},
		{"0,30 1-5 * * *", "Twice an hour 5 hours a day"},
		{"0 1-5 * * *", "5 times a day"},
		{"* 1-5 * * *", "Every minute 5 hours a day"},
		{"0 1 1-5 * *", "5 days a month at 1:00am"},
		{"0 1 1-5 5,6 *", "5 days a month 2 months a year at 1:00am"},
		{"0 1 5 5,6 *", "2 months a year on the 5th at 1:00am"},
		{"0 1 5 * 1-4", "The 5th of every month 4 days a week at 1:00am"},
		{"0 9 * * 1,4", "Every Monday and Thursday at 9:00am"},
		{"0 9 * * 1,3,5", "Every Monday, Wednesday and Friday at 9:00am"},
		{"0 10 * * 6,0", "Every Saturday and Sunday at 10:00am"},
		{"0 0 * * 1,9", "Every Monday at 12:00am"},
		{"0 0 * * 8,9", "Every  at 12:00am"},
	}

	for _, tc := range cases {
		got, err := Translate(tc.expr)
		if err != nil {
			t.Fatalf("Translate(%q) unexpected error: %v", tc.expr, err)
		}
		if got != tc.want {
			t.Errorf("Translate(%q) = %q, want %q", tc.expr, got, tc.want)
		}
	}
}

func TestTranslateIncrementAndJunctions(t *testing.T) {
	t.Parallel()

	cases := []struct {
		expr string
		want string
	}{
		{"*/2 * * * *", "Every 2 minutes"},
		{"1/2 * * * *", "Every 2 minutes"},
		{"1,3/4 * * * *", "Twice every 4 minutes"},
		{"1-3/5 * * * *", "3 times every 5 minutes"},
		{"*/2 14 * * *", "Every 2 minutes at 2pm"},
		{"0 * */2 * *", "Once an hour every 2 days"},
		{"* * */2 * *", "Every minute every 2 days"},
		{"0 */2 * * *", "Once every 2 hours"},
		{"0 1,2/5 * * *", "Twice every 5 hours"},
		{"* 1,2/5 * * *", "Every minute 2 hours out of 5"},
		{"0 0 * */4 *", "Every day every 4 months at 12:00am"},
		{"* */2 * * *", "Every minute of every 2 hours"},
		{"* 1/3 2 * *", "Every minute of every 3 hours on the 2nd of every month"},
		{"0 0 1-3/5 * *", "3 days out of 5 at 12:00am"},
		{"0 0 * 1-3/5 *", "Every day 3 months out of 3 at 12:00am"},
		{"0 0 * * */2", "Every day every 2 days of the week at 12:00am"},
		{"0 0 * * 1-3/5", "Every day 3 days of the week out of 5 at 12:00am"},
		{"1,2 0 */2 1,2 *", "Twice an hour every 2 days 2 months a year at 12am"},
	}

	for _, tc := range cases {
		got, err := Translate(tc.expr)
		if err != nil {
			t.Fatalf("Translate(%q) unexpected error: %v", tc.expr, err)
		}
		if got != tc.want {
			t.Errorf("Translate(%q) = %q, want %q", tc.expr, got, tc.want)
		}
	}
}

func TestTranslateRangesOfOneAndExtended(t *testing.T) {
	t.Parallel()

	cases := []struct {
		expr string
		want string
	}{
		{"* 8-8 * * *", "Every minute at 8am"},
		{"* * * 1-1 *", "Every minute on January"},
		{"* 5-3 * * *", "Every minute at 5am"},
		{"@reboot", "Run once at startup"},
		{"@hourly", "Once an hour"},
		{"@daily", "Every day at 12:00am"},
		{"@midnight", "Every day at 12:00am"},
		{"@weekly", "Every Sunday at 12:00am"},
		{"@monthly", "The 1st of every month at 12:00am"},
		{"@yearly", "Every year on January the 1st at 12:00am"},
		{"@annually", "Every year on January the 1st at 12:00am"},
	}

	for _, tc := range cases {
		got, err := Translate(tc.expr)
		if err != nil {
			t.Fatalf("Translate(%q) unexpected error: %v", tc.expr, err)
		}
		if got != tc.want {
			t.Errorf("Translate(%q) = %q, want %q", tc.expr, got, tc.want)
		}
	}
}

func TestTranslateTimeFormatsAndLocales(t *testing.T) {
	t.Parallel()

	cases := []struct {
		expr   string
		locale string
		h24    bool
		want   string
	}{
		{"30 22 * * *", "en", false, "Every day at 10:30pm"},
		{"30 22 * * *", "en", true, "Every day at 22:30"},
		{"* 6 * * *", "en", false, "Every minute at 6am"},
		{"* 6 * * *", "en", true, "Every minute at 6:00"},
		{"30 22 * * *", "fr", false, "Chaque jour à 10:30pm"},
		{"30 22 * * *", "fr", true, "Chaque jour à 22:30"},
		{"* 6 * * *", "fr", false, "Chaque minute à 6am"},
		{"* 6 * * *", "fr", true, "Chaque minute à 6:00"},
		{"* * * * *", "pt", false, "Todos os minutos"},
		{"0 9 * * 1,4", "ru", false, "Каждую неделю в понедельник и в четверг в 9:00 утра"},
		{"@reboot", "da", false, "Kør ved opstart"},
		{"@reboot", "cs", false, "Spustit jednou při startu"},
		{"@reboot", "pl", false, "Raz przy starcie"},
		{"@reboot", "ru", false, "Один раз при старте"},
		{"@reboot", "tr", false, "Başlangıçta bir kez"},
		{"@reboot", "ua", false, "Один раз при запуску"},
	}

	for _, tc := range cases {
		got, err := Translate(tc.expr, WithLocale(tc.locale), With24HourTime(tc.h24))
		if err != nil {
			t.Fatalf("Translate(%q, %q, %v) unexpected error: %v", tc.expr, tc.locale, tc.h24, err)
		}
		if got != tc.want {
			t.Errorf("Translate(%q, %q, %v) = %q, want %q", tc.expr, tc.locale, tc.h24, got, tc.want)
		}
	}
}

func TestAllBuiltInLocalesPresent(t *testing.T) {
	t.Parallel()

	want := []string{
		"ar", "cs", "da", "de", "en", "es", "fr", "hi", "lv", "nl",
		"pl", "pt", "ro", "ru", "sk", "tr", "ua", "vi", "zh", "zh-TW",
	}
	got := Locales()
	if len(got) != len(want) {
		t.Fatalf("Locales() returned %d locales %v, want %d", len(got), got, len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Locales()[%d] = %q, want %q", i, got[i], want[i])
		}
		if !HasLocale(want[i]) {
			t.Errorf("HasLocale(%q) = false, want true", want[i])
		}
		out, err := Translate("* * * * *", WithLocale(want[i]))
		if err != nil {
			t.Errorf("Translate(* * * * *, %q) failed: %v", want[i], err)
		}
		if out == "" {
			t.Errorf("Translate(* * * * *, %q) returned empty string", want[i])
		}
	}
	if HasLocale("xx") || HasLocale("") || HasLocale("../en") {
		t.Error("HasLocale returned true for invalid locale")
	}
}

func TestTranslateErrorsAndSentinels(t *testing.T) {
	t.Parallel()

	invalid := []string{
		"",
		"I_AM_NOT_A_CRON_EXPRESSION",
		"A * * * *",
		"1,2-3 * * * *",
		"1/2/3 * * * *",
		"* * * 0 *",
		"* * * 13 *",
		"* * * * 8",
		"* * * *",
		" 0 0 * * *",
		"0  0 * * *",
		"@unknown",
		"@DAILY",
		"99999999999999999999999999999 * * * *",
		strings.Repeat("* ", MaxExpressionLength),
	}

	for _, expr := range invalid {
		_, err := Translate(expr)
		if err == nil {
			t.Errorf("Translate(%q) expected error, got nil", truncateSnippet(expr))
			continue
		}
		if !errors.Is(err, ErrCronParsing) {
			t.Errorf("Translate(%q) error %v does not match ErrCronParsing", truncateSnippet(expr), err)
		}
		var pe *ParseError
		if !errors.As(err, &pe) {
			t.Errorf("Translate(%q) error %T does not unwrap to *ParseError", truncateSnippet(expr), err)
		}
	}

	// Unknown locale wraps both ErrCronParsing and ErrLocaleNotFound.
	_, err := Translate("* * * * *", WithLocale("xx"))
	if !errors.Is(err, ErrCronParsing) || !errors.Is(err, ErrLocaleNotFound) {
		t.Errorf("unknown locale error = %v, want ErrCronParsing + ErrLocaleNotFound", err)
	}

	// Missing translation key (@reboot in fr, connector.and in pl) wraps both
	// ErrCronParsing and ErrMissingTranslation.
	_, err = Translate("@reboot", WithLocale("fr"))
	if !errors.Is(err, ErrCronParsing) || !errors.Is(err, ErrMissingTranslation) {
		t.Errorf("@reboot in fr error = %v, want ErrCronParsing + ErrMissingTranslation", err)
	}
	var pe *ParseError
	if !errors.As(err, &pe) || pe.Key() != "extended.@reboot" || pe.Locale() != "fr" {
		t.Errorf("@reboot in fr ParseError = %+v, want key=extended.@reboot locale=fr", pe)
	}

	_, err = Translate("0 9 * * 1,4", WithLocale("pl"))
	if !errors.Is(err, ErrCronParsing) || !errors.Is(err, ErrMissingTranslation) {
		t.Errorf("0 9 * * 1,4 in pl error = %v, want ErrCronParsing + ErrMissingTranslation", err)
	}
}

func TestPluralize(t *testing.T) {
	t.Parallel()

	mustPluralize := func(input, want string) {
		t.Helper()
		got, err := Pluralize(input)
		if err != nil || got != want {
			t.Errorf("Pluralize(%q) = (%q, %v), want (%q, nil)", input, got, err, want)
		}
	}

	mustPluralize("1 {день|дня|дней} 2 {час|часа|часов} 5 {минута|минуты|минут}", "1 день 2 часа 5 минут")
	mustPluralize("1 {day|days} 2 {hour|hours} 5 {minute|minutes}", "1 day 2 hours 5 minutes")

	// Teens (11-19) use form 2; 21 uses form 0; 22-24 use form 1; 25 uses form 2.
	mustPluralize("11 {час|часа|часов} 21 {минута|минуты|минут} 22 {день|дня|дней}", "11 часов 21 минута 22 дня")

	// Plain strings without placeholders pass through unchanged.
	mustPluralize("every minute", "every minute")
}

func TestParseInspectionAndCustomCatalog(t *testing.T) {
	t.Parallel()

	expr, err := Parse("@daily")
	if err != nil {
		t.Fatalf("Parse(@daily) failed: %v", err)
	}
	if expr.Raw() != "@daily" || expr.Expanded() != "0 0 * * *" || expr.IsExtended() {
		t.Fatalf("unexpected Parse(@daily) metadata: raw=%q expanded=%q ext=%v", expr.Raw(), expr.Expanded(), expr.IsExtended())
	}
	if expr.Minute().Type() != FieldOnce || expr.Day().Type() != FieldEvery {
		t.Fatalf("unexpected field types: minute=%v day=%v", expr.Minute().Type(), expr.Day().Type())
	}
	if v, ok := expr.Minute().Value(); !ok || v != 0 {
		t.Fatalf("Minute().Value() = (%d, %v), want (0, true)", v, ok)
	}

	reboot, err := Parse("@reboot")
	if err != nil {
		t.Fatalf("Parse(@reboot) failed: %v", err)
	}
	if !reboot.IsExtended() {
		t.Fatal("Parse(@reboot).IsExtended() = false, want true")
	}

	// Custom catalog extending French with @reboot without mutating defaults.
	cat := DefaultCatalog()
	if err := cat.SetField("fr", "extended.@reboot", "exécuter une fois au démarrage"); err != nil {
		t.Fatalf("SetField failed: %v", err)
	}
	tr, err := New(WithLocale("fr"), WithCatalog(cat))
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	// Mutating cat after New must not affect tr.
	_ = cat.SetField("fr", "extended.@reboot", "mutated")

	out, err := tr.Translate("@reboot")
	if err != nil {
		t.Fatalf("tr.Translate(@reboot) failed: %v", err)
	}
	if out != "Exécuter une fois au démarrage" {
		t.Errorf("tr.Translate(@reboot) = %q, want %q", out, "Exécuter une fois au démarrage")
	}

	// Default catalog must still reject @reboot in fr.
	if _, err := Translate("@reboot", WithLocale("fr")); !errors.Is(err, ErrMissingTranslation) {
		t.Errorf("default catalog mutated: got err=%v", err)
	}
}

func TestTranslatorConcurrency(t *testing.T) {
	t.Parallel()

	tr, err := New(WithLocale("en"), With24HourTime(true))
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			loc := Locales()[idx%len(Locales())]
			for j := 0; j < 25; j++ {
				if _, err := tr.Translate("30 22 * * *", WithLocale(loc)); err != nil {
					t.Errorf("concurrent Translate failed for %q: %v", loc, err)
				}
			}
		}(i)
	}
	wg.Wait()
}

func TestMbUcfirstSpecialCasing(t *testing.T) {
	t.Parallel()

	cases := []struct {
		template string
		want     string
	}{
		{"ß test", "SS test"},
		{"ﬀast", "FFast"},
		{"ŉote", "\u02BCNote"},
		{"ǰob", "J\u030Cob"},
		{"ﬃle", "FFIle"},
		{"և այլն", "ԵՒ այլն"},
		{"ΐota", "\u0399\u0308\u0301ota"},
	}

	for _, tc := range cases {
		cat := DefaultCatalog()
		cat.SetField("en", "extended.@reboot", tc.template)
		got, err := Translate("@reboot", WithCatalog(cat))
		if err != nil {
			t.Fatalf("Translate(@reboot) with template %q failed: %v", tc.template, err)
		}
		if got != tc.want {
			t.Errorf("mbUcfirst(%q) = %q, want %q", tc.template, got, tc.want)
		}
	}
}
