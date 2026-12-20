# Troubleshooting

Diagnose and resolve common errors when parsing cron expressions, selecting locales, formatting times, or registering the Laravel for Go adapter.

## `ErrCronParsing` on valid-looking expressions

- **Symptom:** `Translate(" 0 9 * * *")` or `Translate("0  9 * * *")` returns `ErrCronParsing`.
- **Cause:** Matching PHP's `explode(' ', $cron)`, fields are split strictly on single ASCII spaces. Leading spaces or consecutive spaces produce an empty token that fails `ParseField`.
- **Fix:** Normalize whitespace (for example `strings.Join(strings.Fields(input), " ")`) before calling `Translate` when accepting free-form user input.

## `ErrCronParsing` on a line read from a crontab

- **Symptom:** A schedule that runs in a crontab fails with `ErrCronParsing`, for example `0 0 * * *` followed by a newline.
- **Cause:** Fields are split on single spaces and nothing is trimmed. As in PHP, one final newline is accepted after a numeric field (`0 9 * * 1` plus a newline), but not after `*`, and a Windows line ending keeps its carriage return.
- **Fix:** Trim the line first: `Translate(strings.TrimSpace(line))`.

## `ErrCronParsing` on a very large number

- **Symptom:** `Translate("* 99999999999999999999 * * *")` fails where PHP returns a sentence containing `9223372036854775807`.
- **Cause:** Field values are 64-bit integers on every platform. PHP saturates the number instead of rejecting it.
- **Fix:** Check the value's range before translating; no cron field holds a number above 59.

## `ErrMissingPluralForm` from a custom template

- **Symptom:** Translation fails with an error that matches `ErrMissingPluralForm` after a template was replaced with `Catalog.SetField`.
- **Cause:** A plural token in the template has one form and its count needs another: `every :increment {minute}` becomes `every 15 {minute}`, which needs a third form. PHP throws a `TypeError` here.
- **Fix:** Give the token the forms its locale uses, `{minute|minutes}` for English or three forms for a Slavic locale. `errors.As(err, &missing)` with a `*MissingPluralFormError` names the token, the count and the missing form.

## `ErrCronParsing` on `MON-FRI`, `JAN-DEC`, `L`, `W`, `#`, or `?`

- **Symptom:** Expressions using Quartz/cron-expression extensions (`0 9 * * MON-FRI`, `0 0 L * *`) return `ErrCronParsing`.
- **Cause:** `lorisleiva/cron-translator` v0.5.2 only parses numeric fields (`*`, digits, comma lists, numeric ranges, and `/step` increments) plus the eight `@`-macros.
- **Fix:** Pass numeric cron fields (`0 9 * * 1-5`) to `crontranslator.Translate`. If you need full cron evaluation including `MON-FRI`, `L`, `W`, `#`, and `?`, use [laravel-go-cron](https://oss.bowerbird.si/go-cron/).

## `ErrMissingTranslation` for `@reboot` or Polish weekday lists

- **Symptom:** `Translate("@reboot", WithLocale("fr"))` or `Translate("0 9 * * 1,4", WithLocale("pl"))` fails with an error matching both `ErrCronParsing` and `ErrMissingTranslation`.
- **Cause:** In upstream `lorisleiva/cron-translator` v0.5.2, 13 locales omit `extended.@reboot` and `pl` omits `connector.and`.
- **Fix:** Inspect `pe.Key()` via `errors.As(err, &pe)` or supply the missing phrase on a cloned `DefaultCatalog()` using `SetField`. See Recipe 2 in the [Cookbook](cookbook.md).

## `ErrLocaleNotFound` at startup or per call

- **Symptom:** `laravel.New(...)`, `crontranslator.New(...)`, or `Translate(..., WithLocale(loc))` fails with `ErrLocaleNotFound`.
- **Cause:** Locale codes are case-sensitive (`"zh-TW"`, not `"zh-tw"` or `"zh_TW"`), and only the 20 built-in locales exist unless you register more on a custom `*Catalog`.
- **Fix:** Check `crontranslator.HasLocale(loc)` or list supported codes with `crontranslator.Locales()`. Map browser tags (such as `"fr-FR"` -> `"fr"` or `"zh-Hant"` -> `"zh-TW"`) in your application before calling `Translate`.

## `laravelcrontranslator.From` panics

- **Symptom:** Calling `laravelcrontranslator.Translate(ctx, ...)` or `laravelcrontranslator.From(ctx)` panics.
- **Cause:** `ctx` does not carry a Laravel application that registered `laravelcrontranslator.New(...)` (or `&laravelcrontranslator.Package{}`).
- **Fix:** Add `laravelcrontranslator.New()` to `laravel.Options.Packages` and pass the request `*web.Request` or `app.Context(ctx)` (or `app.Context()` in `laraveltest`).

## Frequently asked questions

### Does `crontranslator` validate calendar limits like February 30 or minute 99?

No. To match `lorisleiva/cron-translator` v0.5.2, `Parse` checks the syntax of the five fields and nothing more, like PHP's constructor. `Translate` adds the single-value month (`1..12`) and weekday (`0..7`) ranges, where PHP's `format()` throws. If your application needs strict cron validation or run-date calculation, validate expressions with [laravel-go-cron](https://oss.bowerbird.si/go-cron/) first.

### Why does `0 0 1 1-3/5 *` say `3 months out of 3`?

Upstream `lorisleiva/cron-translator` v0.5.2 passes the range count for both `:count` and `:increment` in `MonthsField::translateIncrement()`. This port keeps the exact PHP output to maintain full parity with the shared fixtures.

### Can I share one `*Translator` or `*Service` across goroutines?

Yes. Both `*crontranslator.Translator` and `*laravelcrontranslator.Service` are immutable after construction, and `*crontranslator.Expression` is immutable after `Parse`.
