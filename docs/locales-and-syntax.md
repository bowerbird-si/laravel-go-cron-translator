# Locales and syntax

Learn how `crontranslator` classifies cron fields, formats 12-hour and 24-hour times, supports 20 built-in locales with grammatical cases and pluralization, and accepts custom catalogs.

## Supported cron syntax

`crontranslator` accepts standard five-field cron expressions (`minute hour day-of-month month day-of-week`) separated by single ASCII spaces, plus eight `@`-macros.

### Field types

Each field is classified into one of four `FieldType` values (mirroring PHP's `CronType`):

| `FieldType` | Syntax | Examples |
| --- | --- | --- |
| `FieldEvery` | `*` | `*` |
| `FieldOnce` | Single integer, single-value range, or inverted range | `0`, `15`, `8-8`, `5-2` |
| `FieldMultiple` | Comma-separated integer list or ascending range | `1,3,5`, `1-5`, `0,30` |
| `FieldIncrement` | Stepped wildcard, fixed value, list, or range | `*/2`, `1/3`, `1,3/4`, `1-3/5` |

Use `Parse` to inspect a full expression or `ParseField` to classify a single field token:

```go
expr, err := crontranslator.Parse("0 9 * * 1,3,5")
if err != nil {
	return err
}
// expr.Minute().Type() == crontranslator.FieldOnce
// expr.Weekday().Type() == crontranslator.FieldMultiple
```

### Extended `@`-macros

The eight built-in `@`-macros are matched case-sensitively:

| Macro | Equivalent | English output |
| --- | --- | --- |
| `@reboot` | Extended directive | `Run once at startup` |
| `@hourly` | `0 * * * *` | `Once an hour` |
| `@daily` | `0 0 * * *` | `Every day at 12:00am` |
| `@midnight` | `0 0 * * *` | `Every day at 12:00am` |
| `@weekly` | `0 0 * * 0` | `Every Sunday at 12:00am` |
| `@monthly` | `0 0 1 * *` | `The 1st of every month at 12:00am` |
| `@yearly` | `0 0 1 1 *` | `Every year on January the 1st at 12:00am` |
| `@annually` | `0 0 1 1 *` | `Every year on January the 1st at 12:00am` |

### Discrete weekday lists

When the day-of-month field is `*` (and not dropped by an earlier `Every` field) and the day-of-week field is a comma-separated list of digits, the translator lists the weekday names joined with the locale's `connector.and`:

- `0 9 * * 1,4` -> `Every Monday and Thursday at 9:00am`
- `0 9 * * 1,3,5` -> `Every Monday, Wednesday and Friday at 9:00am`
- `0 10 * * 6,0` -> `Every Saturday and Sunday at 10:00am`

Both `0` and `7` represent Sunday. Ranges such as `1-5` describe a count (`5 days a week`) rather than listing individual names, matching upstream PHP.

Nothing is trimmed: fields are split on single spaces. As in PHP, one final newline is accepted after a numeric field (`0 9 * * 1` plus a newline) but not after `*`. Each number must fit an `int64`; a wider one is rejected with `ErrCronParsing`, where PHP saturates it ([Migrating from PHP](migrating-from-php.md#differences-from-php)).

## 12-hour and 24-hour time formatting

By default (`With24HourTime(false)`), hours use 12-hour notation with the locale's `times.am` and `times.pm` strings. Minutes are zero-padded to two digits when the minute field is `FieldOnce`, and omitted when the minute field is not `FieldOnce`:

| Expression | 12-hour (`en`) | 24-hour (`en`) |
| --- | --- | --- |
| `30 22 * * *` | `Every day at 10:30pm` | `Every day at 22:30` |
| `5 0 * * *` | `Every day at 12:05am` | `Every day at 0:05` |
| `* 6 * * *` | `Every minute at 6am` | `Every minute at 6:00` |

## Built-in locales

All 20 upstream locales are compiled into the package with no runtime filesystem reads. Call `crontranslator.Locales()` to list them and `crontranslator.HasLocale(code)` to check availability.

| Code | Language | Cased tables | `@reboot` | `connector.and` |
| --- | --- | --- | --- | --- |
| `ar` | Arabic | — | no | yes |
| `cs` | Czech | `days` | yes | yes |
| `da` | Danish | — | yes | yes |
| `de` | German | — | no | yes |
| `en` | English | — | yes | yes |
| `es` | Spanish | — | no | yes |
| `fr` | French | — | no | yes |
| `hi` | Hindi | — | no | yes |
| `lv` | Latvian | — | no | yes |
| `nl` | Dutch | — | no | yes |
| `pl` | Polish | `days` | yes | no |
| `pt` | Portuguese | — | no | yes |
| `ro` | Romanian | — | no | yes |
| `ru` | Russian | `days`, `months`, `ordinals` | yes | yes |
| `sk` | Slovak | — | no | yes |
| `tr` | Turkish | `days`, `months`, `ordinals` | yes | yes |
| `ua` | Ukrainian | `days`, `months`, `ordinals` | yes | yes |
| `vi` | Vietnamese | — | no | yes |
| `zh` | Simplified Chinese | — | no | yes |
| `zh-TW` | Traditional Chinese | — | no | yes |

The `@reboot` and `pl` `connector.and` gaps come directly from `lorisleiva/cron-translator` v0.5.2. Requesting a missing key returns an error matching both `ErrCronParsing` and `ErrMissingTranslation`. You can fill any missing key using a custom `*Catalog`.

## Pluralization

`crontranslator.Pluralize` selects count-dependent forms inside `{singular|few|many}` or `{singular|plural}` placeholders preceded by an integer and whitespace:

```go
out, err := crontranslator.Pluralize("1 {day|days} 2 {hour|hours} 5 {minute|minutes}")
// 1 day 2 hours 5 minutes
```

It uses the upstream Slavic three-form declension table (`1 -> form 0`, `2..4 -> form 1`, `0 / 5..20 -> form 2`, repeating by `count % 100`), with a two-form fallback where form 2 reuses form 1. A placeholder with a single form is an error when its count needs another form: `Pluralize("2 {day}")` returns a `*MissingPluralFormError`, which matches `ErrMissingPluralForm`.

## Customizing locales with Catalog

Clone the built-in catalog with `DefaultCatalog()` and call `SetField`, `SetDay`, `SetMonth`, `SetOrdinal`, `SetOrdinalDefault`, `SetTimes`, or `SetTimesDefault` to add missing keys or custom locales without mutating global state:

```go
cat := crontranslator.DefaultCatalog()
if err := cat.SetField("fr", "extended.@reboot", "exécuter une fois au démarrage"); err != nil {
	return err
}

tr, err := crontranslator.New(
	crontranslator.WithLocale("fr"),
	crontranslator.WithCatalog(cat),
)
if err != nil {
	return err
}

out, err := tr.Translate("@reboot")
// Exécuter une fois au démarrage
```

`New` clones the supplied `*Catalog`, so mutating `cat` later does not affect existing translators.

## Input bounds and upstream quirks

- Expressions longer than `MaxExpressionLength` (1024 bytes) are rejected with `ErrCronParsing`.
- Locale names longer than `MaxLocaleLength` (64 bytes) are rejected with `ErrLocaleNotFound` (wrapped by `ErrCronParsing`).
- Error messages truncate untrusted expressions to 64 UTF-8-safe bytes (`*ParseError.Expression()`).
- To match PHP v0.5.2 output exactly, multi-count month increments such as `0 0 1 1-3/5 *` substitute the count for both `:count` and `:increment` (matching upstream `MonthsField::translateIncrement`), extra fields after the fifth space-separated field are ignored, and range bounds are enforced only on single-value month (`1..12`) and weekday (`0..7`) fields.
