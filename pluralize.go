// Ported from lorisleiva/cron-translator v0.5.2 (61335e4329c8838a5dd8b23a5b6c3a7cb6aac176), MIT License.

package crontranslator

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

var pluralCases = [6]int{2, 0, 1, 1, 1, 2}

// Pluralize selects count-dependent word forms inside "{singular|few|many}" or
// "{singular|plural}" placeholders preceded by an ASCII integer and whitespace.
//
// It uses the same Slavic three-form declension table as PHP's
// CronExpression::pluralize (with a two-form fallback where form 2 reuses form
// 1).
//
// It returns an error that matches [ErrMissingPluralForm] when a placeholder
// has one form and its count needs another, as in "2 {day}". PHP's
// CronExpression::declineCount() returns null there and throws.
//
// PHP equivalent: Lorisleiva\CronTranslator\CronExpression::pluralize($inputString).
func Pluralize(input string) (string, error) {
	if !strings.Contains(input, "{") || !strings.Contains(input, "}") {
		return input, nil
	}

	type kv struct {
		key string
		val string
	}
	table := make(map[string]string)

	// Scan for /(\d+)\s+{(.+?)}/ without regex backtracking.
	// In PHP PCRE without /s, '.' does not match '\n', and \s matches
	// [\t\n\v\f\r ] (ASCII whitespace).
	n := len(input)
	for i := 0; i < n; {
		if input[i] < '0' || input[i] > '9' {
			i++
			continue
		}
		numStart := i
		for i < n && input[i] >= '0' && input[i] <= '9' {
			i++
		}
		numStr := input[numStart:i]

		wsStart := i
		for i < n && isPCREWhitespace(input[i]) {
			i++
		}
		if i == wsStart || i >= n || input[i] != '{' {
			continue
		}

		// Find the first '}' before any '\n' (PCRE .+? without /s). The lazy
		// form needs at least one character, so a '}' right after '{' is part of
		// the form, not its end.
		braceStart := i
		closeIdx := -1
		for j := braceStart + 1; j < n; j++ {
			if input[j] == '\n' {
				break
			}
			if input[j] == '}' && j > braceStart+1 {
				closeIdx = j
				break
			}
		}
		if closeIdx < 0 {
			i = braceStart + 1
			continue
		}

		forms := input[braceStart+1 : closeIdx]
		count := parsePluralCount(numStr)
		declined, err := declineCount(count, forms)
		if err != nil {
			return "", &MissingPluralFormError{
				Token: truncateSnippet("{" + forms + "}"),
				Count: count,
				Form:  formIndex(count),
			}
		}
		// The last count of a repeated placeholder decides, as in PHP's table.
		table["{"+forms+"}"] = declined
		i = closeIdx + 1
	}

	if len(table) == 0 {
		return input, nil
	}

	// Match PHP strtr($inputString, $conversionTable): longest keys first,
	// single-pass simultaneous replacement.
	entries := make([]kv, 0, len(table))
	for k, v := range table {
		entries = append(entries, kv{key: k, val: v})
	}
	sort.Slice(entries, func(a, b int) bool {
		if len(entries[a].key) != len(entries[b].key) {
			return len(entries[a].key) > len(entries[b].key)
		}
		return entries[a].key < entries[b].key
	})

	pairs := make([]string, 0, len(entries)*2)
	for _, e := range entries {
		pairs = append(pairs, e.key, e.val)
	}
	return strings.NewReplacer(pairs...).Replace(input), nil
}

// isPCREWhitespace reports whether b is in PCRE's \s without the UCP option.
func isPCREWhitespace(b byte) bool {
	switch b {
	case ' ', '\t', '\n', '\r', '\v', '\f':
		return true
	}
	return false
}

// parsePluralCount parses the ASCII digits before a placeholder. PHP casts them with (int), which
// saturates, so every number wider than 64 bits declines like PHP_INT_MAX.
func parsePluralCount(numStr string) int64 {
	v, err := strconv.ParseInt(numStr, 10, 64)
	if err != nil {
		return math.MaxInt64
	}
	return v
}

// formIndex is the form a count takes: 0, 1 or 2 (PHP's $cases table).
func formIndex(count int64) int {
	if mod100 := count % 100; mod100 > 4 && mod100 < 20 {
		return 2
	}
	mod10 := int(count % 10)
	if mod10 > 5 {
		mod10 = 5
	}
	return pluralCases[mod10]
}

// declineCount picks the form for count from a placeholder's "|"-separated forms. A placeholder
// with two forms uses its second form for the third as well. With one form, every count but the
// first form's is missing.
func declineCount(count int64, forms string) (string, error) {
	parts := strings.Split(forms, "|")
	index := formIndex(count)
	if len(parts) == 1 {
		if index == 0 {
			return parts[0], nil
		}
		return "", ErrMissingPluralForm
	}
	three := [3]string{parts[0], parts[1], parts[1]}
	if len(parts) >= 3 {
		three[2] = parts[2]
	}
	return three[index], nil
}
