// Ported from lorisleiva/cron-translator v0.5.2 (61335e4329c8838a5dd8b23a5b6c3a7cb6aac176), MIT License.

package crontranslator

import (
	"errors"
	"fmt"
	"unicode/utf8"
)

// Sentinel errors returned by this package. Use [errors.Is] to match error
// categories and [errors.As] with [*ParseError] for structured context.
var (
	// ErrCronParsing reports that a cron expression could not be parsed or
	// translated. Every error returned by [Translate], [Parse], and
	// [*Translator.Translate] matches this sentinel via [errors.Is], mirroring
	// PHP's CronParsingException.
	ErrCronParsing = errors.New("crontranslator: failed to parse cron expression")

	// ErrLocaleNotFound reports that the requested locale is not present in the
	// active [*Catalog]. Errors returned by [Translate] and [*Translator.Translate]
	// wrap both [ErrCronParsing] and [ErrLocaleNotFound].
	ErrLocaleNotFound = errors.New("crontranslator: locale not found")

	// ErrMissingTranslation reports that a required translation key (such as
	// extended.@reboot or connector.and) is absent from the active locale. Errors
	// returned by [Translate] and [*Translator.Translate] wrap both
	// [ErrCronParsing] and [ErrMissingTranslation].
	ErrMissingTranslation = errors.New("crontranslator: missing translation key")

	// ErrMissingPluralForm reports that a plural placeholder such as "{day}" has
	// one form where its count needs another, as in "2 {day}". [Pluralize]
	// returns a [*MissingPluralFormError], which matches this sentinel. When a
	// template is translated, [Translate] and [*Translator.Translate] wrap both
	// [ErrCronParsing] and this sentinel.
	ErrMissingPluralForm = errors.New("crontranslator: missing plural form")

	// ErrInvalidCatalog reports an invalid locale or key passed to a [*Catalog]
	// mutator.
	ErrInvalidCatalog = errors.New("crontranslator: invalid catalog entry")
)

const maxErrorSnippetBytes = 64

// ParseError provides structured details about a cron parsing or translation
// failure. It always matches [ErrCronParsing] via [errors.Is], and also wraps
// any more specific cause such as [ErrLocaleNotFound] or
// [ErrMissingTranslation].
//
// PHP equivalent: Lorisleiva\CronTranslator\CronParsingException.
type ParseError struct {
	expression string
	locale     string
	key        string
	detail     string
	cause      error
}

// Expression returns a bounded snippet of the cron expression that failed.
func (e *ParseError) Expression() string {
	if e == nil {
		return ""
	}
	return e.expression
}

// Locale returns the locale associated with the failure, when known.
func (e *ParseError) Locale() string {
	if e == nil {
		return ""
	}
	return e.locale
}

// Key returns the missing translation key, when the failure is caused by
// [ErrMissingTranslation].
func (e *ParseError) Key() string {
	if e == nil {
		return ""
	}
	return e.key
}

// Error formats the error as a readable string.
func (e *ParseError) Error() string {
	if e == nil {
		return "<nil>"
	}
	base := fmt.Sprintf("Failed to parse the following CRON expression: %s", e.expression)
	if e.detail != "" {
		return fmt.Sprintf("%s (%s)", base, e.detail)
	}
	return base
}

// Unwrap returns [ErrCronParsing] along with any more specific sentinel cause
// so [errors.Is] works against both.
func (e *ParseError) Unwrap() []error {
	if e == nil {
		return nil
	}
	if e.cause != nil && !errors.Is(e.cause, ErrCronParsing) {
		return []error{ErrCronParsing, e.cause}
	}
	return []error{ErrCronParsing}
}

// MissingPluralFormError reports that a plural placeholder has one form where its count needs
// another. It matches [ErrMissingPluralForm].
//
// PHP throws a TypeError from CronExpression::declineCount() in the same situation.
type MissingPluralFormError struct {
	// Token is the placeholder as it appears in the template, braces included.
	Token string
	// Count is the count the placeholder was declined for.
	Count int64
	// Form is the zero-based form the count needs: 1 or 2.
	Form int
}

func (e *MissingPluralFormError) Error() string {
	if e == nil {
		return "<nil>"
	}
	return fmt.Sprintf("crontranslator: plural form %d for count %d is missing from token %q", e.Form, e.Count, e.Token)
}

// Is makes the error match [ErrMissingPluralForm].
func (e *MissingPluralFormError) Is(target error) bool {
	return target == ErrMissingPluralForm
}

func newParseError(expr, detail string) *ParseError {
	return &ParseError{
		expression: truncateSnippet(expr),
		detail:     detail,
	}
}

func newLocaleError(expr, locale string) *ParseError {
	return &ParseError{
		expression: truncateSnippet(expr),
		locale:     truncateSnippet(locale),
		detail:     fmt.Sprintf("locale %q not found", truncateSnippet(locale)),
		cause:      ErrLocaleNotFound,
	}
}

func newMissingKeyError(expr, locale, key string) *ParseError {
	return &ParseError{
		expression: truncateSnippet(expr),
		locale:     truncateSnippet(locale),
		key:        truncateSnippet(key),
		detail:     fmt.Sprintf("missing translation key %q in locale %q", truncateSnippet(key), truncateSnippet(locale)),
		cause:      ErrMissingTranslation,
	}
}

// truncateSnippet bounds untrusted input stored in errors so rejecting
// oversized inputs stays O(1) in memory and preserves valid UTF-8.
func truncateSnippet(s string) string {
	if len(s) <= maxErrorSnippetBytes {
		return s
	}
	cut := maxErrorSnippetBytes
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "..."
}
