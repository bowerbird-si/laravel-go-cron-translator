package crontranslator

import (
	"errors"
	"math/rand/v2"
	"strings"
	"testing"
)

func TestMissingPluralFormIsATypedError(t *testing.T) {
	t.Parallel()

	// PHP's declineCount() returns null where a one-form token needs another
	// form, and throws.
	_, err := Pluralize("2 {day}")
	var missing *MissingPluralFormError
	if !errors.Is(err, ErrMissingPluralForm) || !errors.As(err, &missing) {
		t.Fatalf("Pluralize(2 {day}) error = %v, want ErrMissingPluralForm", err)
	}
	if missing.Token != "{day}" || missing.Count != 2 || missing.Form != 1 {
		t.Errorf("Pluralize(2 {day}) = %+v, want Token={day} Count=2 Form=1", missing)
	}
	if errors.Is(err, ErrCronParsing) {
		t.Errorf("Pluralize error %v matches ErrCronParsing; Pluralize parses no cron expression", err)
	}

	if out, err := Pluralize("1 {day}"); err != nil || out != "1 day" {
		t.Errorf("Pluralize(1 {day}) = (%q, %v), want (\"1 day\", nil)", out, err)
	}

	// A custom template reaches the same check through Translate, where PHP
	// wraps the TypeError in a CronParsingException for the expression.
	cat := DefaultCatalog()
	if err := cat.SetField("en", "minutes.increment", "every :increment {minute}"); err != nil {
		t.Fatalf("SetField: %v", err)
	}
	_, err = Translate("*/15 * * * *", WithCatalog(cat))
	assertParseError(t, "Translate(*/15 * * * *)", err, ErrMissingPluralForm)
	var pe *ParseError
	if errors.As(err, &pe) && pe.Expression() != "*/15 * * * *" {
		t.Errorf("ParseError.Expression() = %q, want the cron expression", pe.Expression())
	}

	if err := cat.SetField("en", "minutes.increment", "every :increment {minute|minutes}"); err != nil {
		t.Fatalf("SetField: %v", err)
	}
	if out, err := Translate("*/15 * * * *", WithCatalog(cat)); err != nil || out != "Every 15 minutes" {
		t.Errorf("Translate(*/15 * * * *) = (%q, %v), want (\"Every 15 minutes\", nil)", out, err)
	}
}

func TestNumbersAreInt64OnEveryPlatform(t *testing.T) {
	t.Parallel()

	// PHP holds a 64-bit integer; a 32-bit platform must parse the same values.
	f, err := ParseField("9223372036854775807")
	if err != nil {
		t.Fatalf("ParseField(MaxInt64): %v", err)
	}
	if v, ok := f.Value(); !ok || v != 9223372036854775807 {
		t.Errorf("Value() = (%d, %v), want (9223372036854775807, true)", v, ok)
	}
	f, err = ParseField("9223372036854775806-9223372036854775807")
	if err != nil {
		t.Fatalf("ParseField(range at the limit): %v", err)
	}
	if c, ok := f.Count(); !ok || c != 2 {
		t.Errorf("Count() = (%d, %v), want (2, true)", c, ok)
	}
	f, err = ParseField("*/9223372036854775807")
	if err != nil {
		t.Fatalf("ParseField(step at the limit): %v", err)
	}
	if inc, ok := f.Increment(); !ok || inc != 9223372036854775807 {
		t.Errorf("Increment() = (%d, %v), want (9223372036854775807, true)", inc, ok)
	}
	if out, err := Translate("* * 9223372036854775807 * *"); err != nil || out != "Every minute on the 9223372036854775807th of every month" {
		t.Errorf("Translate(int64 max day) = (%q, %v)", out, err)
	}
	for _, token := range []string{"9223372036854775808", "99999999999999999999", "0-9223372036854775807", "*/99999999999999999999"} {
		_, err := ParseField(token)
		assertParseError(t, "ParseField("+token+")", err, nil)
	}
}

func TestParseChecksSyntaxOnly(t *testing.T) {
	t.Parallel()

	// PHP's constructor does not look at ranges: format() throws, at translation time.
	expr, err := Parse("0 0 * * 8")
	if err != nil {
		t.Fatalf("Parse(0 0 * * 8): %v, want no error", err)
	}
	_, err = expr.Translate()
	assertParseError(t, "Expression(0 0 * * 8).Translate()", err, nil)

	expr, err = Parse("0 0 1 13 *")
	if err != nil {
		t.Fatalf("Parse(0 0 1 13 *): %v, want no error", err)
	}
	_, err = expr.Translate()
	assertParseError(t, "Expression(0 0 1 13 *).Translate()", err, nil)
}

func TestUntrustedInputNeverPanics(t *testing.T) {
	t.Parallel()

	pieces := []string{
		"*", "/", "-", ",", " ", "\n", "\r", "\t", "\x00", "\v", "\f", "{", "}", "|", ":", "@",
		"0", "1", "7", "9", "007", "-1", "9223372036854775807", "9223372036854775808", "99999999999999999999",
		"*/", "1-3/5", "1,2,3", "@reboot", "@daily", "a", "A", "day", "день", "五", "٥", "\x7f", "é", "🦀",
		"\xff", "\xc3",
	}

	// PCG with a fixed seed: the same corpus on every run and every platform.
	rng := rand.New(rand.NewPCG(0x9E3779B97F4A7C15, 0x9E3779B97F4A7C15))
	var b strings.Builder
	for range 5000 {
		b.Reset()
		for n := int(rng.Uint64() % 24); n >= 0; n-- {
			b.WriteString(pieces[rng.IntN(len(pieces))])
		}
		input := b.String()
		for _, locale := range Locales() {
			_, _ = Translate(input, WithLocale(locale), With24HourTime(true))
		}
		_, _ = Parse(input)
		_, _ = ParseField(input)
		_, _ = Pluralize(input)
	}

	// Inputs at and around the expression length limit.
	for _, n := range []int{MaxExpressionLength - 1, MaxExpressionLength, MaxExpressionLength + 1} {
		long := strings.Repeat("1,", n/2+1)[:n]
		for _, locale := range Locales() {
			_, _ = Translate(long, WithLocale(locale))
		}
		_, _ = Parse(long)
		_, _ = ParseField(long)
	}
	_, _ = Pluralize(strings.Repeat("1 {a|b} ", 2049))
}
