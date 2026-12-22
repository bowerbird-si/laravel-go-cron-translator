// Ported from lorisleiva/cron-translator v0.5.2 (61335e4329c8838a5dd8b23a5b6c3a7cb6aac176), MIT License.

package crontranslator

import (
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Option configures [Translate], [*Expression.Translate], [New], or
// [*Translator.Translate].
type Option func(*translateConfig)

type translateConfig struct {
	locale            string
	localeSet         bool
	timeFormat24Hours bool
	timeFormatSet     bool
	catalog           *Catalog
}

// WithLocale selects the translation locale (default [DefaultLocale], "en").
// Supported built-in locales are returned by [Locales].
func WithLocale(locale string) Option {
	return func(cfg *translateConfig) {
		cfg.locale = locale
		cfg.localeSet = true
	}
}

// With24HourTime controls whether hours are formatted in 24-hour notation
// (e.g. "22:30", "6:00") instead of 12-hour am/pm notation (default false).
func With24HourTime(enabled bool) Option {
	return func(cfg *translateConfig) {
		cfg.timeFormat24Hours = enabled
		cfg.timeFormatSet = true
	}
}

// WithCatalog overrides the locale catalog used during translation. When passed
// to [New], the catalog is cloned so later mutations do not affect the
// [*Translator].
func WithCatalog(catalog *Catalog) Option {
	return func(cfg *translateConfig) {
		cfg.catalog = catalog
	}
}

func applyOptions(cfg translateConfig, opts []Option) translateConfig {
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if cfg.catalog == nil {
		cfg.catalog = defaultCatalog
	}
	return cfg
}

func resolveOptions(opts []Option) translateConfig {
	return applyOptions(translateConfig{
		locale:  DefaultLocale,
		catalog: defaultCatalog,
	}, opts)
}

// Translator translates cron expressions with pre-configured default locale,
// time format, and locale catalog. Its zero value uses [DefaultLocale] ("en"),
// 12-hour time format, and the 20 built-in locales. A [*Translator] is
// immutable and safe for concurrent use by multiple goroutines.
//
// PHP equivalent: Lorisleiva\CronTranslator\CronTranslator.
type Translator struct {
	locale            string
	timeFormat24Hours bool
	catalog           *Catalog
}

// New constructs an immutable [*Translator] with the given default options and
// validates that the configured default locale exists in the active catalog.
func New(opts ...Option) (*Translator, error) {
	cfg := resolveOptions(opts)
	cat := cfg.catalog
	if cat != defaultCatalog {
		cat = cat.Clone()
	}
	if !cat.Has(cfg.locale) {
		return nil, newLocaleError("", cfg.locale)
	}
	return &Translator{
		locale:            cfg.locale,
		timeFormat24Hours: cfg.timeFormat24Hours,
		catalog:           cat,
	}, nil
}

// Locale returns the translator's default locale.
func (t *Translator) Locale() string {
	if t == nil || t.locale == "" {
		return DefaultLocale
	}
	return t.locale
}

// TimeFormat24Hours reports whether 24-hour time formatting is enabled by default.
func (t *Translator) TimeFormat24Hours() bool {
	if t == nil {
		return false
	}
	return t.timeFormat24Hours
}

// Locales returns the sorted list of locale codes available in this translator.
func (t *Translator) Locales() []string {
	if t == nil || t.catalog == nil {
		return defaultCatalog.Locales()
	}
	return t.catalog.Locales()
}

// HasLocale reports whether locale is available in this translator.
func (t *Translator) HasLocale(locale string) bool {
	if t == nil || t.catalog == nil {
		return defaultCatalog.Has(locale)
	}
	return t.catalog.Has(locale)
}

// Translate turns a cron expression into a human-readable sentence using t's
// defaults, optionally overridden per call by opts.
//
// PHP equivalent: CronTranslator::translate($cron, $locale, $timeFormat24hours).
func (t *Translator) Translate(expr string, opts ...Option) (string, error) {
	base := translateConfig{
		locale:            t.Locale(),
		timeFormat24Hours: t.TimeFormat24Hours(),
		catalog:           defaultCatalog,
	}
	if t != nil && t.catalog != nil {
		base.catalog = t.catalog
	}
	return translateWithConfig(expr, applyOptions(base, opts))
}

// Translate turns a cron expression into a human-readable sentence. By default
// it uses English ([DefaultLocale]) and 12-hour time formatting; pass
// [WithLocale], [With24HourTime], or [WithCatalog] to customize the output.
//
// PHP equivalent: Lorisleiva\CronTranslator\CronTranslator::translate($cron, $locale, $timeFormat24hours).
func Translate(expr string, opts ...Option) (string, error) {
	return translateWithConfig(expr, resolveOptions(opts))
}

func translateWithConfig(expr string, cfg translateConfig) (string, error) {
	if len(expr) == 0 {
		return "", newParseError(expr, "empty expression")
	}
	if len(expr) > MaxExpressionLength {
		return "", newParseError(expr, "expression exceeds maximum length")
	}

	expanded := expr
	if mapped, ok := extendedMap[expr]; ok {
		expanded = mapped
	}

	// PHP loads the locale before parsing the five fields, so an unknown locale
	// produces CronParsingException even for valid or invalid expressions.
	if _, ok := cfg.catalog.lookup(cfg.locale); !ok {
		return "", newLocaleError(expanded, cfg.locale)
	}

	parsed, err := Parse(expr)
	if err != nil {
		return "", err
	}
	return translateExpression(parsed, cfg)
}

func translateExpression(expr *Expression, cfg translateConfig) (string, error) {
	loc, ok := cfg.catalog.lookup(cfg.locale)
	if !ok {
		return "", newLocaleError(expr.expanded, cfg.locale)
	}

	if expr.isExtended {
		key := "extended." + expr.expanded
		text, exists := loc.fields[key]
		if !exists {
			return "", newMissingKeyError(expr.expanded, cfg.locale, key)
		}
		return mbUcfirst(text), nil
	}

	state := &translationState{
		expr:              expr,
		localeName:        cfg.locale,
		locale:            loc,
		timeFormat24Hours: cfg.timeFormat24Hours,
	}

	ordered := state.orderFields()
	parts := make([]string, 0, len(ordered))
	for _, pos := range ordered {
		piece, err := state.translateField(pos)
		if err != nil {
			return "", err
		}
		// Match PHP array_filter($answer): omit empty strings and "0".
		if piece != "" && piece != "0" {
			parts = append(parts, piece)
		}
	}

	return mbUcfirst(strings.Join(parts, " ")), nil
}

type replacement struct {
	key string
	val string
}

type translationState struct {
	expr              *Expression
	localeName        string
	locale            localeData
	timeFormat24Hours bool
	dropped           [5]bool
}

func (s *translationState) field(pos FieldPosition) Field {
	return s.expr.fields[pos]
}

// orderFields mirrors CronTranslator::orderFields($fields).
func (s *translationState) orderFields() []FieldPosition {
	onces := make([]FieldPosition, 0, 5)
	everys := make([]FieldPosition, 0, 5)
	incAndMult := make([]FieldPosition, 0, 5)

	for i := 0; i < 5; i++ {
		pos := FieldPosition(i)
		switch s.expr.fields[i].fieldType {
		case FieldOnce:
			onces = append(onces, pos)
		case FieldEvery:
			everys = append(everys, pos)
		case FieldIncrement, FieldMultiple:
			incAndMult = append(incAndMult, pos)
		}
	}

	firstEvery := math.MinInt
	if len(everys) > 0 {
		firstEvery = int(everys[0])
	}
	firstIncOrMult := math.MaxInt
	if len(incAndMult) > 0 {
		firstIncOrMult = int(incAndMult[0])
	}

	numberOfEverysKept := 1
	if firstIncOrMult < firstEvery {
		numberOfEverysKept = 0
	}
	if numberOfEverysKept > len(everys) {
		numberOfEverysKept = len(everys)
	}

	for _, pos := range everys[numberOfEverysKept:] {
		s.dropped[pos] = true
	}

	ordered := make([]FieldPosition, 0, numberOfEverysKept+len(incAndMult)+len(onces))
	ordered = append(ordered, everys[:numberOfEverysKept]...)
	ordered = append(ordered, incAndMult...)
	for i := len(onces) - 1; i >= 0; i-- {
		ordered = append(ordered, onces[i])
	}
	return ordered
}

func (s *translationState) lang(key string, replacements ...replacement) (string, error) {
	tmpl, ok := s.locale.fields[key]
	if !ok {
		return "", newMissingKeyError(s.expr.expanded, s.localeName, key)
	}
	for _, r := range replacements {
		tmpl = strings.ReplaceAll(tmpl, ":"+r.key, r.val)
	}
	out, err := Pluralize(tmpl)
	if err != nil {
		// PHP's CronTranslator::translate turns the TypeError into a
		// CronParsingException for the cron expression.
		return "", &ParseError{
			expression: truncateSnippet(s.expr.expanded),
			locale:     truncateSnippet(s.localeName),
			detail:     err.Error(),
			cause:      err,
		}
	}
	return out, nil
}

func (s *translationState) times(count int64) string {
	return s.locale.countable("times", count, caseNominative)
}

func (s *translationState) translateField(pos FieldPosition) (string, error) {
	switch pos {
	case PositionMinute:
		return s.translateMinute()
	case PositionHour:
		return s.translateHour()
	case PositionDayOfMonth:
		return s.translateDayOfMonth()
	case PositionMonth:
		return s.translateMonth()
	case PositionDayOfWeek:
		return s.translateDayOfWeek()
	default:
		return "", nil
	}
}

func (s *translationState) translateMinute() (string, error) {
	f := s.field(PositionMinute)
	switch f.fieldType {
	case FieldEvery:
		return s.lang("minutes.every")
	case FieldIncrement:
		if f.count > 1 {
			return s.lang("minutes.times_per_increment",
				replacement{"times", s.times(f.count)},
				replacement{"increment", strconv.FormatInt(f.increment, 10)},
			)
		}
		return s.lang("minutes.increment",
			replacement{"increment", strconv.FormatInt(f.increment, 10)},
		)
	case FieldMultiple:
		return s.lang("minutes.multiple",
			replacement{"times", s.times(f.count)},
		)
	default:
		// MinutesField has no translateOnce; HoursField formats the minute.
		return "", nil
	}
}

func (s *translationState) translateHour() (string, error) {
	f := s.field(PositionHour)
	minField := s.field(PositionMinute)
	switch f.fieldType {
	case FieldEvery:
		if minField.fieldType == FieldOnce {
			return s.lang("hours.once_an_hour")
		}
		return s.lang("hours.every")
	case FieldIncrement:
		if minField.fieldType == FieldOnce {
			return s.lang("hours.times_per_increment",
				replacement{"times", s.times(f.count)},
				replacement{"increment", strconv.FormatInt(f.increment, 10)},
			)
		}
		if f.count > 1 {
			return s.lang("hours.multiple_per_increment",
				replacement{"count", strconv.FormatInt(f.count, 10)},
				replacement{"increment", strconv.FormatInt(f.increment, 10)},
			)
		}
		if minField.fieldType == FieldEvery {
			return s.lang("hours.increment_chained",
				replacement{"increment", strconv.FormatInt(f.increment, 10)},
			)
		}
		return s.lang("hours.increment",
			replacement{"increment", strconv.FormatInt(f.increment, 10)},
		)
	case FieldMultiple:
		if minField.fieldType == FieldOnce {
			return s.lang("hours.times_per_day",
				replacement{"times", s.times(f.count)},
			)
		}
		return s.lang("hours.multiple_per_day",
			replacement{"count", strconv.FormatInt(f.count, 10)},
		)
	case FieldOnce:
		var formatted string
		var err error
		if minField.fieldType == FieldOnce {
			formatted, err = s.formatHour(f.value, &minField)
		} else {
			formatted, err = s.formatHour(f.value, nil)
		}
		if err != nil {
			return "", err
		}
		return s.lang("hours.once_at_time", replacement{"time", formatted})
	default:
		return "", nil
	}
}

func (s *translationState) formatHour(hour int64, minute *Field) (string, error) {
	if s.timeFormat24Hours {
		if minute != nil {
			return strconv.FormatInt(hour, 10) + ":" + minute.formatMinute(), nil
		}
		return strconv.FormatInt(hour, 10) + ":00", nil
	}

	amOrPmKey := "times.pm"
	if hour < 12 {
		amOrPmKey = "times.am"
	}
	amOrPm, err := s.lang(amOrPmKey)
	if err != nil {
		return "", err
	}
	h := hour % 12
	if h == 0 {
		h = 12
	}
	if minute != nil {
		return strconv.FormatInt(h, 10) + ":" + minute.formatMinute() + amOrPm, nil
	}
	return strconv.FormatInt(h, 10) + amOrPm, nil
}

func (s *translationState) translateDayOfMonth() (string, error) {
	f := s.field(PositionDayOfMonth)
	weekday := s.field(PositionDayOfWeek)
	month := s.field(PositionMonth)

	switch f.fieldType {
	case FieldEvery:
		if weekday.fieldType == FieldOnce {
			dayName, err := s.formatWeekday(weekday.value, caseNominative)
			if err != nil {
				return "", err
			}
			return s.lang("days_of_week.every", replacement{"weekday", dayName})
		}
		if weekday.isDiscreteList() {
			list, err := s.formatDiscreteWeekdays(weekday.raw)
			if err != nil {
				return "", err
			}
			return s.lang("days_of_week.every", replacement{"weekday", list})
		}
		return s.lang("days_of_month.every")
	case FieldIncrement:
		if f.count > 1 {
			return s.lang("days_of_month.multiple_per_increment",
				replacement{"count", strconv.FormatInt(f.count, 10)},
				replacement{"increment", strconv.FormatInt(f.increment, 10)},
			)
		}
		return s.lang("days_of_month.increment",
			replacement{"increment", strconv.FormatInt(f.increment, 10)},
		)
	case FieldMultiple:
		return s.lang("days_of_month.multiple_per_month",
			replacement{"count", strconv.FormatInt(f.count, 10)},
		)
	case FieldOnce:
		if month.fieldType == FieldOnce {
			return "", nil
		}
		if month.fieldType == FieldEvery && !s.dropped[PositionMonth] {
			return "", nil
		}
		if month.fieldType == FieldEvery && s.dropped[PositionMonth] {
			return s.lang("days_of_month.every_on_day",
				replacement{"day", s.formatOrdinal(f.value, caseDative)},
			)
		}
		return s.lang("days_of_month.once_on_day",
			replacement{"day", s.formatOrdinal(f.value, caseNominative)},
		)
	default:
		return "", nil
	}
}

func (s *translationState) translateMonth() (string, error) {
	f := s.field(PositionMonth)
	day := s.field(PositionDayOfMonth)

	switch f.fieldType {
	case FieldEvery:
		if day.fieldType == FieldOnce {
			return s.lang("months.every_on_day",
				replacement{"day", s.formatOrdinal(day.value, caseNominative)},
			)
		}
		return s.lang("months.every")
	case FieldIncrement:
		if f.count > 1 {
			// Matches lorisleiva/cron-translator v0.5.2 MonthsField::translateIncrement(),
			// which passes getCount() for both :count and :increment.
			return s.lang("months.multiple_per_increment",
				replacement{"count", strconv.FormatInt(f.count, 10)},
				replacement{"increment", strconv.FormatInt(f.count, 10)},
			)
		}
		return s.lang("months.increment",
			replacement{"increment", strconv.FormatInt(f.increment, 10)},
		)
	case FieldMultiple:
		return s.lang("months.multiple_per_year",
			replacement{"count", strconv.FormatInt(f.count, 10)},
		)
	case FieldOnce:
		monthName, err := s.formatMonth(f.value, caseNominative)
		if err != nil {
			return "", err
		}
		if day.fieldType == FieldOnce {
			return s.lang("months.once_on_day",
				replacement{"month", monthName},
				replacement{"day", s.formatOrdinal(day.value, caseDative)},
			)
		}
		return s.lang("months.once_on_month",
			replacement{"month", monthName},
		)
	default:
		return "", nil
	}
}

func (s *translationState) translateDayOfWeek() (string, error) {
	f := s.field(PositionDayOfWeek)
	day := s.field(PositionDayOfMonth)

	switch f.fieldType {
	case FieldEvery:
		return s.lang("years.every")
	case FieldIncrement:
		if f.count > 1 {
			return s.lang("days_of_week.multiple_per_increment",
				replacement{"count", strconv.FormatInt(f.count, 10)},
				replacement{"increment", strconv.FormatInt(f.increment, 10)},
			)
		}
		return s.lang("days_of_week.increment",
			replacement{"increment", strconv.FormatInt(f.increment, 10)},
		)
	case FieldMultiple:
		if day.fieldType == FieldEvery && !s.dropped[PositionDayOfMonth] && f.isDiscreteList() {
			return "", nil
		}
		return s.lang("days_of_week.multiple_days_a_week",
			replacement{"count", strconv.FormatInt(f.count, 10)},
		)
	case FieldOnce:
		if day.fieldType == FieldEvery && !s.dropped[PositionDayOfMonth] {
			return "", nil
		}
		dayName, err := s.formatWeekday(f.value, caseDative)
		if err != nil {
			return "", err
		}
		return s.lang("days_of_week.once_on_day", replacement{"day", dayName})
	default:
		return "", nil
	}
}

func (s *translationState) formatOrdinal(day int64, grammaticalCase string) string {
	return s.locale.countable("ordinals", day, grammaticalCase)
}

func (s *translationState) formatMonth(month int64, grammaticalCase string) (string, error) {
	if month < 1 || month > 12 {
		return "", newParseError(s.expr.expanded, "month out of range")
	}
	return s.locale.countable("months", month, grammaticalCase), nil
}

func (s *translationState) formatWeekday(day int64, grammaticalCase string) (string, error) {
	w := day
	if w == 0 {
		w = 7
	}
	if w < 1 || w > 7 {
		return "", newParseError(s.expr.expanded, "weekday out of range")
	}
	return s.locale.countable("days", w, grammaticalCase), nil
}

func (s *translationState) formatDiscreteWeekdays(raw string) (string, error) {
	tokens := strings.Split(phpField(raw), ",")
	names := make([]string, 0, len(tokens))
	for _, tok := range tokens {
		// PHP casts each day with (int), so a number wider than 64 bits saturates there and
		// falls outside the week like any other out-of-range day.
		v, err := strconv.ParseInt(tok, 10, 64)
		if err != nil {
			continue
		}
		w := v
		if w == 0 {
			w = 7
		}
		if w >= 1 && w <= 7 {
			names = append(names, s.locale.countable("days", w, caseNominative))
		}
	}
	if len(names) > 1 {
		connector, err := s.lang("connector.and")
		if err != nil {
			return "", err
		}
		last := names[len(names)-1]
		return strings.Join(names[:len(names)-1], ", ") + " " + connector + " " + last, nil
	}
	if len(names) == 1 {
		return names[0], nil
	}
	return "", nil
}

func mbUcfirst(s string) string {
	if s == "" {
		return ""
	}
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError && size == 1 {
		return s
	}
	if mapped, ok := specialUpperCase[r]; ok {
		return mapped + s[size:]
	}
	upper := unicode.ToUpper(r)
	if upper == r {
		return s
	}
	return string(upper) + s[size:]
}
