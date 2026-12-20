// Ported from lorisleiva/cron-translator v0.5.2 (61335e4329c8838a5dd8b23a5b6c3a7cb6aac176), MIT License.

package crontranslator

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

const (
	// DefaultLocale is the default translation locale ("en").
	DefaultLocale = "en"

	caseNominative = "nominative"
	caseDative     = "dative"
)

type countableCase struct {
	defaultVal string
	hasDefault bool
	values     map[int]string
}

func (c countableCase) clone() countableCase {
	out := countableCase{
		defaultVal: c.defaultVal,
		hasDefault: c.hasDefault,
	}
	if c.values != nil {
		out.values = maps.Clone(c.values)
	}
	return out
}

type countableTable struct {
	cases map[string]countableCase
	flat  countableCase
}

func (t countableTable) clone() countableTable {
	out := countableTable{
		flat: t.flat.clone(),
	}
	if t.cases != nil {
		out.cases = make(map[string]countableCase, len(t.cases))
		for k, v := range t.cases {
			out.cases[k] = v.clone()
		}
	}
	return out
}

// entry is the value the case holds for number. Values are keyed by small
// numbers; one that does not fit an int has no entry.
func (c countableCase) entry(number int64) (string, bool) {
	if number < math.MinInt || number > math.MaxInt {
		return "", false
	}
	v, exists := c.values[int(number)]
	return v, exists
}

// lookup implements CronExpression::langCountable($type, $number, $case):
// $array[$case][$number] ?? $array[$number] ?? $array[$case]['default'] ?? $array['default'] ?? ”.
func (t countableTable) lookup(number int64, grammaticalCase string) string {
	var raw string
	var found bool
	if c, ok := t.cases[grammaticalCase]; ok {
		if raw, found = c.entry(number); found {
			return strings.ReplaceAll(raw, ":number", strconv.FormatInt(number, 10))
		}
	}
	if raw, found = t.flat.entry(number); !found {
		if c, ok := t.cases[grammaticalCase]; ok && c.hasDefault {
			raw = c.defaultVal
		} else {
			raw = t.flat.defaultVal
		}
	}
	return strings.ReplaceAll(raw, ":number", strconv.FormatInt(number, 10))
}

type localeData struct {
	days     countableTable
	months   countableTable
	ordinals countableTable
	times    countableTable
	fields   map[string]string
}

func (l localeData) clone() localeData {
	return localeData{
		days:     l.days.clone(),
		months:   l.months.clone(),
		ordinals: l.ordinals.clone(),
		times:    l.times.clone(),
		fields:   maps.Clone(l.fields),
	}
}

func (l localeData) countable(kind string, number int64, grammaticalCase string) string {
	switch kind {
	case "days":
		return l.days.lookup(number, grammaticalCase)
	case "months":
		return l.months.lookup(number, grammaticalCase)
	case "ordinals":
		return l.ordinals.lookup(number, grammaticalCase)
	case "times":
		return l.times.lookup(number, grammaticalCase)
	default:
		return ""
	}
}

// Catalog holds a set of locales used for translating cron expressions.
// Start from [DefaultCatalog] to customize built-in locales or add custom
// locale definitions without mutating global state.
//
// A [*Catalog] passed to [WithCatalog] is cloned by [New] so later mutations
// cannot affect an existing [*Translator].
type Catalog struct {
	locales map[string]localeData
}

var defaultCatalog = &Catalog{locales: builtinLocales}

// DefaultCatalog returns a fresh mutable copy of the 20 built-in locales
// ported from lorisleiva/cron-translator v0.5.2.
func DefaultCatalog() *Catalog {
	return defaultCatalog.Clone()
}

// NewCatalog returns an empty [*Catalog].
func NewCatalog() *Catalog {
	return &Catalog{locales: make(map[string]localeData)}
}

// Clone returns an independent deep copy of c.
func (c *Catalog) Clone() *Catalog {
	if c == nil {
		return NewCatalog()
	}
	out := make(map[string]localeData, len(c.locales))
	for k, v := range c.locales {
		out[k] = v.clone()
	}
	return &Catalog{locales: out}
}

// Has reports whether locale exists in c.
func (c *Catalog) Has(locale string) bool {
	if c == nil || len(locale) == 0 || len(locale) > MaxLocaleLength {
		return false
	}
	_, ok := c.locales[locale]
	return ok
}

// Locales returns the sorted list of locale codes registered in c.
func (c *Catalog) Locales() []string {
	if c == nil {
		return nil
	}
	return slices.Sorted(maps.Keys(c.locales))
}

// SetField sets or overrides a dot-separated field template (such as
// "extended.@reboot" or "connector.and") for locale. If locale does not exist
// yet, it is created with an empty field map.
func (c *Catalog) SetField(locale, key, template string) error {
	if err := validateCatalogKey(locale, "locale", MaxLocaleLength); err != nil {
		return err
	}
	if err := validateCatalogKey(key, "key", 128); err != nil {
		return err
	}
	loc := c.ensureLocale(locale)
	if loc.fields == nil {
		loc.fields = make(map[string]string)
	}
	loc.fields[key] = template
	c.locales[locale] = loc
	return nil
}

// SetDay sets a weekday name (1=Monday .. 7=Sunday) for locale. Pass an empty
// grammaticalCase for flat (non-cased) locales, or "nominative"/"dative" for
// cased locales.
func (c *Catalog) SetDay(locale, grammaticalCase string, number int, value string) error {
	if number < 1 || number > 7 {
		return fmt.Errorf("%w: day number %d out of range 1..7", ErrInvalidCatalog, number)
	}
	return c.setCountable(locale, "days", grammaticalCase, number, false, value)
}

// SetMonth sets a month name (1=January .. 12=December) for locale. Pass an
// empty grammaticalCase for flat locales, or "nominative"/"dative" for cased
// locales.
func (c *Catalog) SetMonth(locale, grammaticalCase string, number int, value string) error {
	if number < 1 || number > 12 {
		return fmt.Errorf("%w: month number %d out of range 1..12", ErrInvalidCatalog, number)
	}
	return c.setCountable(locale, "months", grammaticalCase, number, false, value)
}

// SetOrdinal sets an ordinal template for number in locale. Pass an empty
// grammaticalCase for flat locales, or "nominative"/"dative" for cased locales.
func (c *Catalog) SetOrdinal(locale, grammaticalCase string, number int, value string) error {
	return c.setCountable(locale, "ordinals", grammaticalCase, number, false, value)
}

// SetOrdinalDefault sets the fallback ordinal template (typically containing
// ":number") for locale.
func (c *Catalog) SetOrdinalDefault(locale, grammaticalCase, value string) error {
	return c.setCountable(locale, "ordinals", grammaticalCase, 0, true, value)
}

// SetTimes sets a repetition count template (such as 1 -> "once", 2 -> "twice")
// for locale.
func (c *Catalog) SetTimes(locale, grammaticalCase string, number int, value string) error {
	return c.setCountable(locale, "times", grammaticalCase, number, false, value)
}

// SetTimesDefault sets the fallback repetition template (typically containing
// ":number") for locale.
func (c *Catalog) SetTimesDefault(locale, grammaticalCase, value string) error {
	return c.setCountable(locale, "times", grammaticalCase, 0, true, value)
}

func (c *Catalog) setCountable(locale, tableName, grammaticalCase string, number int, isDefault bool, value string) error {
	if err := validateCatalogKey(locale, "locale", MaxLocaleLength); err != nil {
		return err
	}
	if len(grammaticalCase) > 32 {
		return fmt.Errorf("%w: grammatical case exceeds 32 bytes", ErrInvalidCatalog)
	}
	loc := c.ensureLocale(locale)
	var tbl *countableTable
	switch tableName {
	case "days":
		tbl = &loc.days
	case "months":
		tbl = &loc.months
	case "ordinals":
		tbl = &loc.ordinals
	case "times":
		tbl = &loc.times
	default:
		return fmt.Errorf("%w: unknown table %q", ErrInvalidCatalog, tableName)
	}

	if grammaticalCase == "" {
		if isDefault {
			tbl.flat.defaultVal = value
			tbl.flat.hasDefault = true
		} else {
			if tbl.flat.values == nil {
				tbl.flat.values = make(map[int]string)
			}
			tbl.flat.values[number] = value
		}
	} else {
		if tbl.cases == nil {
			tbl.cases = make(map[string]countableCase)
		}
		cc := tbl.cases[grammaticalCase]
		if isDefault {
			cc.defaultVal = value
			cc.hasDefault = true
		} else {
			if cc.values == nil {
				cc.values = make(map[int]string)
			}
			cc.values[number] = value
		}
		tbl.cases[grammaticalCase] = cc
	}
	c.locales[locale] = loc
	return nil
}

func (c *Catalog) ensureLocale(locale string) localeData {
	if c.locales == nil {
		c.locales = make(map[string]localeData)
	}
	return c.locales[locale]
}

func (c *Catalog) lookup(locale string) (localeData, bool) {
	if c == nil || len(locale) == 0 || len(locale) > MaxLocaleLength {
		return localeData{}, false
	}
	data, ok := c.locales[locale]
	return data, ok
}

func validateCatalogKey(val, name string, maxLen int) error {
	if val == "" {
		return fmt.Errorf("%w: %s is empty", ErrInvalidCatalog, name)
	}
	if len(val) > maxLen {
		return fmt.Errorf("%w: %s exceeds %d bytes", ErrInvalidCatalog, name, maxLen)
	}
	return nil
}

// Locales returns the sorted list of the 20 built-in locale codes.
func Locales() []string {
	return defaultCatalog.Locales()
}

// HasLocale reports whether locale is one of the 20 built-in locales.
func HasLocale(locale string) bool {
	return defaultCatalog.Has(locale)
}
