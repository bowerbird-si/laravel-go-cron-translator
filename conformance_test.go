package crontranslator

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

type fixtureManifest struct {
	FormatVersion int               `json:"format_version"`
	TotalCases    int               `json:"total_cases"`
	Files         map[string]int    `json:"files"`
	Packages      map[string]string `json:"packages"`
}

type fixtureFile struct {
	Group string        `json:"group"`
	Cases []fixtureCase `json:"cases"`
}

type fixtureCase struct {
	ID            string     `json:"id"`
	Fn            string     `json:"fn"`
	Expression    string     `json:"expression"`
	Field         string     `json:"field"`
	Input         string     `json:"input"`
	Locale        string     `json:"locale"`
	TimeFormat24h bool       `json:"time_format_24h"`
	Out           fixtureOut `json:"out"`
}

type fixtureOut struct {
	OK                bool   `json:"ok"`
	Translation       string `json:"translation"`
	Output            string `json:"output"`
	Type              string `json:"type"`
	Value             *int64 `json:"value"`
	Count             *int64 `json:"count"`
	Increment         *int64 `json:"increment"`
	Locale            string `json:"locale"`
	HasExtendedReboot bool   `json:"has_extended_reboot"`
	HasConnectorAnd   bool   `json:"has_connector_and"`
	ErrorClass        string `json:"error_class"`
	ErrorMessage      string `json:"error_message"`
}

// phpSaturates lists the fixture cases where PHP goes on with a number
// saturated to PHP_INT_MAX. The port rejects a number wider than 64 bits
// instead (the README's "Differences from PHP").
var phpSaturates = map[string]bool{
	"wider-than-64-bit-minute":               true,
	"wider-than-64-bit-hour-12h":             true,
	"wider-than-64-bit-hour-24h":             true,
	"wider-than-64-bit-day":                  true,
	"wider-than-64-bit-range-with-one-value": true,
	"wider-than-64-bit-field":                true,
	"wider-than-64-bit-range-start":          true,
}

// missingTranslationKey returns the template a fixture case needs and its
// locale lacks, or "" when PHP does not fail for that reason.
func missingTranslationKey(id string) string {
	switch id {
	case "error-reboot-locale-without-key",
		"locale-ar-reboot",
		"locale-de-reboot",
		"locale-es-reboot",
		"locale-fr-reboot",
		"locale-hi-reboot",
		"locale-lv-reboot",
		"locale-nl-reboot",
		"locale-pt-reboot",
		"locale-ro-reboot",
		"locale-sk-reboot",
		"locale-vi-reboot",
		"locale-zh-reboot",
		"locale-zh_tw-reboot":
		return "extended.@reboot"
	case "error-weekday-list-locale-without-connector", "locale-pl-discrete-mon-wed-fri":
		return "connector.and"
	}
	return ""
}

func loadFixtureFile(t *testing.T, name string) fixtureFile {
	t.Helper()
	path := filepath.Join("testdata", "conformance", name)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	var f fixtureFile
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatalf("unmarshal fixture %s: %v", path, err)
	}
	return f
}

func TestConformanceManifest(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile(filepath.Join("testdata", "conformance", "manifest.json"))
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	var m fixtureManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("unmarshal manifest: %v", err)
	}
	total := 0
	for name, expectedCount := range m.Files {
		f := loadFixtureFile(t, name)
		if len(f.Cases) != expectedCount {
			t.Errorf("%s: got %d cases, manifest says %d", name, len(f.Cases), expectedCount)
		}
		total += len(f.Cases)
	}
	if total != m.TotalCases {
		t.Errorf("total cases %d != manifest total_cases %d", total, m.TotalCases)
	}
}

func TestConformanceCore(t *testing.T) {
	t.Parallel()
	runFixtureFile(t, "core.json")
}

func TestConformanceLocales(t *testing.T) {
	t.Parallel()
	runFixtureFile(t, "locales.json")
}

func TestConformanceErrors(t *testing.T) {
	t.Parallel()
	runFixtureFile(t, "errors.json")
}

func TestConformancePluralize(t *testing.T) {
	t.Parallel()
	runFixtureFile(t, "pluralize.json")
}

func runFixtureFile(t *testing.T, name string) {
	t.Helper()
	f := loadFixtureFile(t, name)
	for _, tc := range f.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			switch tc.Fn {
			case "translate":
				runTranslateFixture(t, tc)
			case "parse_type":
				runParseTypeFixture(t, tc)
			case "pluralize":
				runPluralizeFixture(t, tc)
			case "load_locale":
				runLoadLocaleFixture(t, tc)
			default:
				t.Fatalf("unknown fixture fn %q", tc.Fn)
			}
		})
	}
}

// assertParseError checks that err is a *ParseError for ErrCronParsing whose
// only more specific category is cause (nil for none).
func assertParseError(t *testing.T, context string, err, cause error) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected an error", context)
	}
	var pe *ParseError
	if !errors.As(err, &pe) || !errors.Is(err, ErrCronParsing) {
		t.Fatalf("%s: error %v (%T) is not a ParseError for ErrCronParsing", context, err, err)
	}
	for _, category := range []error{ErrLocaleNotFound, ErrMissingTranslation, ErrMissingPluralForm} {
		if want := category == cause; errors.Is(err, category) != want {
			t.Errorf("%s: errors.Is(%v, %v) = %v, want %v", context, err, category, !want, want)
		}
	}
}

func runTranslateFixture(t *testing.T, tc fixtureCase) {
	t.Helper()
	var opts []Option
	if tc.Locale != "" {
		opts = append(opts, WithLocale(tc.Locale))
	}
	if tc.TimeFormat24h {
		opts = append(opts, With24HourTime(true))
	}
	context := "Translate(" + strconv.Quote(tc.Expression) + ", locale=" + strconv.Quote(tc.Locale) + ")"
	got, err := Translate(tc.Expression, opts...)

	if key := missingTranslationKey(tc.ID); key != "" {
		// PHP fails with CronParsingException because the locale lacks the
		// template; the port's error names it.
		assertParseError(t, context, err, ErrMissingTranslation)
		var pe *ParseError
		if errors.As(err, &pe) && pe.Key() != key {
			t.Errorf("%s: ParseError.Key() = %q, want %q", context, pe.Key(), key)
		}
		return
	}
	if phpSaturates[tc.ID] {
		assertParseError(t, context, err, nil)
		return
	}

	switch {
	case tc.Out.OK:
		if err != nil {
			t.Fatalf("%s: unexpected error: %v (want %q)", context, err, tc.Out.Translation)
		}
		if got != tc.Out.Translation {
			t.Fatalf("%s: = %q, want %q", context, got, tc.Out.Translation)
		}
	case tc.Locale == "" || defaultCatalog.Has(tc.Locale):
		assertParseError(t, context, err, nil)
	default:
		assertParseError(t, context, err, ErrLocaleNotFound)
	}
}

func runParseTypeFixture(t *testing.T, tc fixtureCase) {
	t.Helper()
	context := "ParseField(" + strconv.Quote(tc.Field) + ")"
	got, err := ParseField(tc.Field)

	// PHP keeps a number it saturates; the port rejects it like any other bad field.
	if !tc.Out.OK || phpSaturates[tc.ID] {
		assertParseError(t, context, err, nil)
		return
	}
	if err != nil {
		t.Fatalf("%s: unexpected error: %v", context, err)
	}
	if got.Type().String() != tc.Out.Type {
		t.Errorf("%s: Type() = %q, want %q", context, got.Type().String(), tc.Out.Type)
	}
	assertOptInt(t, context, "value", got.Value, tc.Out.Value)
	assertOptInt(t, context, "count", got.Count, tc.Out.Count)
	assertOptInt(t, context, "increment", got.Increment, tc.Out.Increment)
}

func assertOptInt(t *testing.T, context, name string, getter func() (int64, bool), want *int64) {
	t.Helper()
	v, ok := getter()
	if want == nil {
		if ok {
			t.Errorf("%s: %s() = (%d, true), want (_, false)", context, name, v)
		}
		return
	}
	if !ok || v != *want {
		t.Errorf("%s: %s() = (%d, %v), want (%d, true)", context, name, v, ok, *want)
	}
}

func runPluralizeFixture(t *testing.T, tc fixtureCase) {
	t.Helper()
	context := "Pluralize(" + strconv.Quote(tc.Input) + ")"
	got, err := Pluralize(tc.Input)

	if tc.Out.OK {
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", context, err)
		}
		if got != tc.Out.Output {
			t.Fatalf("%s: = %q, want %q", context, got, tc.Out.Output)
		}
		return
	}

	// PHP's declineCount() returns null for a form the token does not have,
	// and throws.
	if !errors.Is(err, ErrMissingPluralForm) || errors.Is(err, ErrCronParsing) {
		t.Fatalf("%s: error %v, want one for ErrMissingPluralForm", context, err)
	}
	var missing *MissingPluralFormError
	if !errors.As(err, &missing) {
		t.Fatalf("%s: error %v (%T) is not a *MissingPluralFormError", context, err, err)
	}
}

func runLoadLocaleFixture(t *testing.T, tc fixtureCase) {
	t.Helper()
	context := "locale " + strconv.Quote(tc.Locale)
	data, ok := defaultCatalog.lookup(tc.Locale)
	if !tc.Out.OK {
		if ok {
			t.Fatalf("%s: lookup succeeded, want a missing locale", context)
		}
		_, err := New(WithLocale(tc.Locale))
		assertParseError(t, context, err, ErrLocaleNotFound)
		return
	}
	if !ok {
		t.Fatalf("%s: lookup failed, want the locale", context)
	}
	_, hasReboot := data.fields["extended.@reboot"]
	if hasReboot != tc.Out.HasExtendedReboot {
		t.Errorf("%s: has extended.@reboot = %v, want %v", context, hasReboot, tc.Out.HasExtendedReboot)
	}
	_, hasConnector := data.fields["connector.and"]
	if hasConnector != tc.Out.HasConnectorAnd {
		t.Errorf("%s: has connector.and = %v, want %v", context, hasConnector, tc.Out.HasConnectorAnd)
	}
}
