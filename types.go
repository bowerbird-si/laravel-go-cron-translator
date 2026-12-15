// Ported from lorisleiva/cron-translator v0.5.2 (61335e4329c8838a5dd8b23a5b6c3a7cb6aac176), MIT License.

package crontranslator

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Input bounds that protect parsing and translation against pathological inputs.
const (
	// MaxExpressionLength is the maximum byte length accepted for a cron
	// expression.
	MaxExpressionLength = 1024

	// MaxLocaleLength is the maximum byte length accepted for a locale code.
	MaxLocaleLength = 64

	// MaxPluralizeLength is the maximum byte length processed by [Pluralize]
	// directly before falling back to scanning safely.
	MaxPluralizeLength = 16384
)

// FieldType classifies the schedule shape of a single cron field.
//
// PHP equivalent: Lorisleiva\CronTranslator\CronType::TYPES.
type FieldType uint8

const (
	// FieldEvery represents the wildcard "*".
	FieldEvery FieldType = iota
	// FieldIncrement represents a stepped field such as "*/2", "1/3", or "1-3/5".
	FieldIncrement
	// FieldMultiple represents a comma-separated list ("1,3,5") or multi-value
	// range ("1-5").
	FieldMultiple
	// FieldOnce represents a single numeric value ("0") or a single-value range
	// ("8-8").
	FieldOnce
)

// String returns the PHP CronType name ("Every", "Increment", "Multiple", or "Once").
func (t FieldType) String() string {
	switch t {
	case FieldEvery:
		return "Every"
	case FieldIncrement:
		return "Increment"
	case FieldMultiple:
		return "Multiple"
	case FieldOnce:
		return "Once"
	default:
		return "Unknown"
	}
}

// FieldPosition identifies one of the five standard cron fields.
type FieldPosition int

const (
	// PositionMinute is field 0 (minutes).
	PositionMinute FieldPosition = 0
	// PositionHour is field 1 (hours).
	PositionHour FieldPosition = 1
	// PositionDayOfMonth is field 2 (days of month).
	PositionDayOfMonth FieldPosition = 2
	// PositionMonth is field 3 (months).
	PositionMonth FieldPosition = 3
	// PositionDayOfWeek is field 4 (days of week).
	PositionDayOfWeek FieldPosition = 4
)

// Field holds the parsed classification of one cron field.
//
// PHP equivalent: Lorisleiva\CronTranslator\Field and CronType.
type Field struct {
	raw          string
	position     FieldPosition
	fieldType    FieldType
	value        int
	hasValue     bool
	count        int
	hasCount     bool
	increment    int
	hasIncrement bool
}

// Raw returns the raw token for this field from the cron expression.
func (f Field) Raw() string { return f.raw }

// Position returns the 0-based position of this field (0=minute .. 4=weekday).
func (f Field) Position() FieldPosition { return f.position }

// Type returns the [FieldType] of this field.
func (f Field) Type() FieldType { return f.fieldType }

// HasType reports whether f's type matches any of the supplied types.
//
// PHP equivalent: Field::hasType(...$types).
func (f Field) HasType(types ...FieldType) bool {
	for _, t := range types {
		if f.fieldType == t {
			return true
		}
	}
	return false
}

// Value returns the single numeric value for a [FieldOnce] field.
//
// PHP equivalent: Field::getValue().
func (f Field) Value() (int, bool) { return f.value, f.hasValue }

// Count returns the item count for a [FieldMultiple] or [FieldIncrement] field.
//
// PHP equivalent: Field::getCount().
func (f Field) Count() (int, bool) { return f.count, f.hasCount }

// Increment returns the step value for a [FieldIncrement] field.
//
// PHP equivalent: Field::getIncrement().
func (f Field) Increment() (int, bool) { return f.increment, f.hasIncrement }

func (f Field) isDiscreteList() bool {
	if f.fieldType != FieldMultiple {
		return false
	}
	return isCommaDigitList(f.raw)
}

func (f Field) formatMinute() string {
	if f.value < 10 {
		return "0" + strconv.Itoa(f.value)
	}
	return strconv.Itoa(f.value)
}

// extendedMap mirrors CronTranslator::$extendedMap in lorisleiva/cron-translator v0.5.2.
var extendedMap = map[string]string{
	"@reboot":   "@reboot",
	"@yearly":   "0 0 1 1 *",
	"@annually": "0 0 1 1 *",
	"@monthly":  "0 0 1 * *",
	"@weekly":   "0 0 * * 0",
	"@daily":    "0 0 * * *",
	"@midnight": "0 0 * * *",
	"@hourly":   "0 * * * *",
}

// Expression is an immutable parsed cron expression (either a standard
// five-field expression or the extended @reboot directive).
//
// PHP equivalent: Lorisleiva\CronTranslator\CronExpression.
type Expression struct {
	raw        string
	expanded   string
	isExtended bool
	fields     [5]Field
}

// Raw returns the original cron expression string passed to [Parse].
func (e *Expression) Raw() string {
	if e == nil {
		return ""
	}
	return e.raw
}

// Expanded returns the expanded five-field expression for @-macros (such as
// "0 0 * * *" for "@daily"), or "@reboot" for "@reboot".
func (e *Expression) Expanded() string {
	if e == nil {
		return ""
	}
	return e.expanded
}

// IsExtended reports whether this expression is a non-five-field extended
// directive (specifically "@reboot").
func (e *Expression) IsExtended() bool {
	if e == nil {
		return false
	}
	return e.isExtended
}

// Minute returns the minute field (position 0).
func (e *Expression) Minute() Field { return e.fields[PositionMinute] }

// Hour returns the hour field (position 1).
func (e *Expression) Hour() Field { return e.fields[PositionHour] }

// Day returns the day-of-month field (position 2).
func (e *Expression) Day() Field { return e.fields[PositionDayOfMonth] }

// Month returns the month field (position 3).
func (e *Expression) Month() Field { return e.fields[PositionMonth] }

// Weekday returns the day-of-week field (position 4).
func (e *Expression) Weekday() Field { return e.fields[PositionDayOfWeek] }

// Fields returns a copy of all five parsed fields in standard cron order.
//
// PHP equivalent: CronExpression::getFields().
func (e *Expression) Fields() [5]Field { return e.fields }

// Translate renders e as a human-readable sentence using the given options.
func (e *Expression) Translate(opts ...Option) (string, error) {
	if e == nil {
		return "", newParseError("", "nil expression")
	}
	cfg := resolveOptions(opts)
	return translateExpression(e, cfg)
}

// Parse parses a cron expression (standard five-field syntax or one of the
// eight @-macros) into an immutable [*Expression].
//
// PHP equivalent: new Lorisleiva\CronTranslator\CronExpression($cron) plus
// CronTranslator::$extendedMap expansion.
func Parse(expr string) (*Expression, error) {
	if len(expr) == 0 {
		return nil, newParseError(expr, "empty expression")
	}
	if len(expr) > MaxExpressionLength {
		return nil, newParseError(expr, fmt.Sprintf("expression exceeds %d bytes", MaxExpressionLength))
	}

	expanded := expr
	if mapped, ok := extendedMap[expr]; ok {
		expanded = mapped
	}

	if strings.HasPrefix(expanded, "@") {
		if expanded != "@reboot" {
			return nil, newParseError(expanded, "unknown extended directive")
		}
		return &Expression{
			raw:        expr,
			expanded:   expanded,
			isExtended: true,
		}, nil
	}

	parts := strings.Split(expanded, " ")
	if len(parts) < 5 {
		return nil, newParseError(expanded, "expected at least 5 space-separated fields")
	}

	var fields [5]Field
	for i := 0; i < 5; i++ {
		f, err := parseField(parts[i], FieldPosition(i))
		if err != nil {
			return nil, newParseError(expanded, err.Error())
		}
		fields[i] = f
	}

	// Validate month and weekday single values eagerly; PHP throws
	// CronParsingException from MonthsField::format() and DaysOfWeekField::format()
	// whenever these fields are Once.
	if fields[PositionMonth].fieldType == FieldOnce {
		if v := fields[PositionMonth].value; v < 1 || v > 12 {
			return nil, newParseError(expanded, fmt.Sprintf("month %d out of range 1..12", v))
		}
	}
	if fields[PositionDayOfWeek].fieldType == FieldOnce {
		w := fields[PositionDayOfWeek].value
		if w == 0 {
			w = 7
		}
		if w < 1 || w > 7 {
			return nil, newParseError(expanded, fmt.Sprintf("weekday %d out of range 0..7", fields[PositionDayOfWeek].value))
		}
	}

	return &Expression{
		raw:      expr,
		expanded: expanded,
		fields:   fields,
	}, nil
}

// ParseField parses a single cron field token (such as "*", "15", "1,2,5",
// "1-5", "*/2", or "1-3/5") into a [Field].
//
// PHP equivalent: Lorisleiva\CronTranslator\CronType::parse($expression).
func ParseField(token string) (Field, error) {
	if len(token) > MaxExpressionLength {
		return Field{}, newParseError(token, fmt.Sprintf("field exceeds %d bytes", MaxExpressionLength))
	}
	f, err := parseField(token, PositionMinute)
	if err != nil {
		return Field{}, newParseError(token, err.Error())
	}
	return f, nil
}

func parseField(token string, pos FieldPosition) (Field, error) {
	f, err := parseCronType(token, 0)
	if err != nil {
		return Field{}, err
	}
	f.raw = token
	f.position = pos
	return f, nil
}

func parseCronType(expr string, depth int) (Field, error) {
	if expr == "" {
		return Field{}, fmt.Errorf("empty field")
	}
	// PHP CronType::parse recurses at most once (only Every/Once/Multiple are
	// accepted on the left-hand side of "/"). Guard depth explicitly.
	if depth > 2 {
		return Field{}, fmt.Errorf("nested increment syntax")
	}

	// 1. Parse "*".
	if expr == "*" {
		return Field{fieldType: FieldEvery}, nil
	}

	// 2. Parse fixed numeric values like "1".
	if isASCIIDigits(expr) {
		val, err := strconv.Atoi(expr)
		if err != nil {
			return Field{}, fmt.Errorf("numeric overflow in %q", truncateSnippet(expr))
		}
		return Field{
			fieldType: FieldOnce,
			value:     val,
			hasValue:  true,
		}, nil
	}

	// 3. Parse comma-separated lists like "1,2,5".
	if isCommaDigitList(expr) {
		count := strings.Count(expr, ",") + 1
		return Field{
			fieldType: FieldMultiple,
			count:     count,
			hasCount:  true,
		}, nil
	}

	// 4. Parse ranges like "1-5".
	if dash := strings.IndexByte(expr, '-'); dash > 0 && dash < len(expr)-1 {
		left := expr[:dash]
		right := expr[dash+1:]
		if isASCIIDigits(left) && isASCIIDigits(right) {
			start, err1 := strconv.Atoi(left)
			end, err2 := strconv.Atoi(right)
			if err1 != nil || err2 != nil {
				return Field{}, fmt.Errorf("range overflow in %q", truncateSnippet(expr))
			}
			// Guard against int overflow on end - start + 1.
			if end > start && end-start == math.MaxInt {
				return Field{}, fmt.Errorf("range count overflow in %q", truncateSnippet(expr))
			}
			count := end - start + 1
			if count > 1 {
				return Field{
					fieldType: FieldMultiple,
					count:     count,
					hasCount:  true,
				}, nil
			}
			return Field{
				fieldType: FieldOnce,
				value:     start,
				hasValue:  true,
			}, nil
		}
	}

	// 5. Parse increments like "*/2", "1/3", "1-4/10", "1,3/4".
	if slash := strings.LastIndexByte(expr, '/'); slash > 0 && slash < len(expr)-1 {
		lhs := expr[:slash]
		rhs := expr[slash+1:]
		if isASCIIDigits(rhs) {
			inc, err := strconv.Atoi(rhs)
			if err != nil {
				return Field{}, fmt.Errorf("increment overflow in %q", truncateSnippet(expr))
			}
			base, err := parseCronType(lhs, depth+1)
			if err != nil {
				return Field{}, err
			}
			switch base.fieldType {
			case FieldEvery, FieldOnce:
				return Field{
					fieldType:    FieldIncrement,
					count:        1,
					hasCount:     true,
					increment:    inc,
					hasIncrement: true,
				}, nil
			case FieldMultiple:
				return Field{
					fieldType:    FieldIncrement,
					count:        base.count,
					hasCount:     true,
					increment:    inc,
					hasIncrement: true,
				}, nil
			}
		}
	}

	return Field{}, fmt.Errorf("invalid field token %q", truncateSnippet(expr))
}

func isASCIIDigits(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func isCommaDigitList(s string) bool {
	if len(s) < 3 {
		return false
	}
	commas := 0
	segLen := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= '0' && c <= '9' {
			segLen++
			continue
		}
		if c == ',' {
			if segLen == 0 {
				return false
			}
			commas++
			segLen = 0
			continue
		}
		return false
	}
	return commas > 0 && segLen > 0
}
