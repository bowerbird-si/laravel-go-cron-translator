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
// PHP equivalent: Lorisleiva\CronTranslator\CronExpression::pluralize($inputString).
func Pluralize(input string) string {
	if !strings.Contains(input, "{") || !strings.Contains(input, "}") {
		return input
	}

	type kv struct {
		key string
		val string
	}
	table := make(map[string]string)

	// Scan for /(\d+)\s+{(.+?)}/ without regex backtracking.
	// In PHP PCRE without /s, '.' does not match '\n', and \s matches
	// [\t\n\f\r ] (ASCII whitespace).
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

		// Find first '}' before any '\n' (PCRE .+? without /s).
		braceStart := i
		closeIdx := -1
		for j := braceStart + 1; j < n; j++ {
			if input[j] == '\n' {
				break
			}
			if input[j] == '}' {
				if j == braceStart+1 {
					// .+? requires at least one character between '{' and '}'.
					break
				}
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
		table["{"+forms+"}"] = declineCount(count, forms)
		i = closeIdx + 1
	}

	if len(table) == 0 {
		return input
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
	return strings.NewReplacer(pairs...).Replace(input)
}

func isPCREWhitespace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f'
}

func parsePluralCount(numStr string) int64 {
	v, err := strconv.ParseInt(numStr, 10, 64)
	if err != nil {
		// PHP casts overflowing unsigned numeric strings to PHP_INT_MAX (64-bit).
		return math.MaxInt64
	}
	if v < 0 {
		if v == math.MinInt64 {
			return math.MaxInt64
		}
		return -v
	}
	return v
}

func declineCount(count int64, forms string) string {
	parts := strings.Split(forms, "|")
	if len(parts) == 1 {
		return parts[0]
	}
	var three [3]string
	three[0] = parts[0]
	three[1] = parts[1]
	if len(parts) >= 3 {
		three[2] = parts[2]
	} else {
		three[2] = parts[1]
	}

	mod100 := count % 100
	var formIndex int
	if mod100 > 4 && mod100 < 20 {
		formIndex = 2
	} else {
		mod10 := int(count % 10)
		if mod10 > 5 {
			mod10 = 5
		}
		formIndex = pluralCases[mod10]
	}
	return three[formIndex]
}
