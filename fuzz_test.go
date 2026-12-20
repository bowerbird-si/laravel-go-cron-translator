package crontranslator

import "testing"

func FuzzTranslate(f *testing.F) {
	seeds := []string{
		"* * * * *",
		"30 22 * * *",
		"0 9 * * 1,3,5",
		"1-3/5 * * * *",
		"1,2 0 */2 1,2 *",
		"@reboot",
		"@daily",
		"@unknown",
		"invalid",
		"",
		"0 0 * 13 *",
		"0 0 * * 8",
	}
	for _, s := range seeds {
		f.Add(s, "en", false)
		f.Add(s, "ru", true)
	}

	f.Fuzz(func(t *testing.T, expr, locale string, h24 bool) {
		_, _ = Translate(expr, WithLocale(locale), With24HourTime(h24))
		_, _ = Parse(expr)
		_, _ = Pluralize(expr)
	})
}
