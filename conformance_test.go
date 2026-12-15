package crontranslator

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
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
	Value             *int   `json:"value"`
	Count             *int   `json:"count"`
	Increment         *int   `json:"increment"`
	Locale            string `json:"locale"`
	HasExtendedReboot bool   `json:"has_extended_reboot"`
	HasConnectorAnd   bool   `json:"has_connector_and"`
	ErrorClass        string `json:"error_class"`
	ErrorMessage      string `json:"error_message"`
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
		tc := tc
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

func runTranslateFixture(t *testing.T, tc fixtureCase) {
	t.Helper()
	var opts []Option
	if tc.Locale != "" {
		opts = append(opts, WithLocale(tc.Locale))
	}
	if tc.TimeFormat24h {
		opts = append(opts, With24HourTime(true))
	}
	got, err := Translate(tc.Expression, opts...)
	if tc.Out.OK {
		if err != nil {
			t.Fatalf("Translate(%q, loc=%q, 24h=%v) unexpected error: %v (want %q)", tc.Expression, tc.Locale, tc.TimeFormat24h, err, tc.Out.Translation)
		}
		if got != tc.Out.Translation {
			t.Fatalf("Translate(%q, loc=%q, 24h=%v) = %q, want %q", tc.Expression, tc.Locale, tc.TimeFormat24h, got, tc.Out.Translation)
		}
		return
	}

	if err == nil {
		t.Fatalf("Translate(%q, loc=%q, 24h=%v) = %q, want error (%s)", tc.Expression, tc.Locale, tc.TimeFormat24h, got, tc.Out.ErrorClass)
	}
	if !errors.Is(err, ErrCronParsing) {
		t.Fatalf("Translate(%q) error %v does not match ErrCronParsing", tc.Expression, err)
	}
}

func runParseTypeFixture(t *testing.T, tc fixtureCase) {
	t.Helper()
	got, err := ParseField(tc.Field)
	if !tc.Out.OK {
		if err == nil {
			t.Fatalf("ParseField(%q) = %+v, want error", tc.Field, got)
		}
		if !errors.Is(err, ErrCronParsing) {
			t.Fatalf("ParseField(%q) error %v does not match ErrCronParsing", tc.Field, err)
		}
		return
	}
	if err != nil {
		t.Fatalf("ParseField(%q) unexpected error: %v", tc.Field, err)
	}
	if got.Type().String() != tc.Out.Type {
		t.Errorf("ParseField(%q).Type() = %q, want %q", tc.Field, got.Type().String(), tc.Out.Type)
	}
	assertOptInt(t, tc.Field, "value", got.Value, tc.Out.Value)
	assertOptInt(t, tc.Field, "count", got.Count, tc.Out.Count)
	assertOptInt(t, tc.Field, "increment", got.Increment, tc.Out.Increment)
}

func assertOptInt(t *testing.T, field, name string, getter func() (int, bool), want *int) {
	t.Helper()
	v, ok := getter()
	if want == nil {
		if ok {
			t.Errorf("ParseField(%q).%s = (%d, true), want (_, false)", field, name, v)
		}
		return
	}
	if !ok || v != *want {
		t.Errorf("ParseField(%q).%s = (%d, %v), want (%d, true)", field, name, v, ok, *want)
	}
}

func runPluralizeFixture(t *testing.T, tc fixtureCase) {
	t.Helper()
	got := Pluralize(tc.Input)
	if got != tc.Out.Output {
		t.Fatalf("Pluralize(%q) = %q, want %q", tc.Input, got, tc.Out.Output)
	}
}

func runLoadLocaleFixture(t *testing.T, tc fixtureCase) {
	t.Helper()
	data, ok := defaultCatalog.lookup(tc.Locale)
	if !tc.Out.OK {
		if ok {
			t.Fatalf("lookup(%q) succeeded, want missing locale", tc.Locale)
		}
		if _, err := New(WithLocale(tc.Locale)); !errors.Is(err, ErrLocaleNotFound) {
			t.Fatalf("New(WithLocale(%q)) error = %v, want ErrLocaleNotFound", tc.Locale, err)
		}
		return
	}
	if !ok {
		t.Fatalf("lookup(%q) failed, want locale", tc.Locale)
	}
	_, hasReboot := data.fields["extended.@reboot"]
	if hasReboot != tc.Out.HasExtendedReboot {
		t.Errorf("locale %q has extended.@reboot = %v, want %v", tc.Locale, hasReboot, tc.Out.HasExtendedReboot)
	}
	_, hasConnector := data.fields["connector.and"]
	if hasConnector != tc.Out.HasConnectorAnd {
		t.Errorf("locale %q has connector.and = %v, want %v", tc.Locale, hasConnector, tc.Out.HasConnectorAnd)
	}
}
