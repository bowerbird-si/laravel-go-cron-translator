# Migrating from PHP

Map `lorisleiva/cron-translator` v0.5.2 PHP calls, locale loading, and exceptions to `laravel-go-cron-translator` in Go.

## API mapping

| PHP (`Lorisleiva\CronTranslator`) | Go (`crontranslator` / `laravelcrontranslator`) | Notes |
| --- | --- | --- |
| `CronTranslator::translate($cron)` | `crontranslator.Translate(expr)` | Defaults to `"en"` and 12-hour time |
| `CronTranslator::translate($cron, 'fr')` | `crontranslator.Translate(expr, crontranslator.WithLocale("fr"))` | Functional option for locale |
| `CronTranslator::translate($cron, 'fr', true)` | `crontranslator.Translate(expr, crontranslator.WithLocale("fr"), crontranslator.With24HourTime(true))` | Functional option for 24-hour clock |
| `new CronExpression($cron)` | `crontranslator.Parse(expr)` | Immutable `*Expression`; also expands `@`-macros |
| `CronType::parse($field)` | `crontranslator.ParseField(token)` | Returns `Field` with `Type()`, `Value()`, `Count()`, `Increment()` |
| `$expr->pluralize($str)` | `crontranslator.Pluralize(input)` | Same Slavic 3-form and 2-form declension rules |
| `new LanguageLoader($locale)` | `crontranslator.HasLocale(locale)` / `crontranslator.New(crontranslator.WithLocale(locale))` | Built-in locales are embedded in Go code; no filesystem access |
| `CronParsingException` | `errors.Is(err, crontranslator.ErrCronParsing)` / `*crontranslator.ParseError` | Every translate or parse error matches `ErrCronParsing` |
| `TranslationFileMissingException` | `errors.Is(err, crontranslator.ErrLocaleNotFound)` | Also matches `ErrCronParsing` when returned by `Translate` |

## Before and after

PHP:

```php
use Lorisleiva\CronTranslator\CronParsingException;
use Lorisleiva\CronTranslator\CronTranslator;

try {
    $sentence = CronTranslator::translate('30 18 * * *', 'fr', true);
} catch (CronParsingException $e) {
    // Handle invalid cron or missing locale
}
```

Go (core package):

```go
sentence, err := crontranslator.Translate(
	"30 18 * * *",
	crontranslator.WithLocale("fr"),
	crontranslator.With24HourTime(true),
)
if err != nil {
	if errors.Is(err, crontranslator.ErrLocaleNotFound) {
		// Unknown locale
	} else if errors.Is(err, crontranslator.ErrCronParsing) {
		// Invalid cron expression or missing translation key
	}
}
```

Go (Laravel for Go adapter):

```go
// Registered once in laravel.Options.Packages:
// laravelcrontranslator.New(func(cfg *laravelcrontranslator.Config) {
//     cfg.Locale = "fr"
//     cfg.TimeFormat24Hours = true
// })

sentence, err := laravelcrontranslator.Translate(ctx, "30 18 * * *")
```

## Differences from PHP

All 11 upstream abilities are covered with zero translation output divergences across 455 PHP parity fixtures. The Go port makes three ergonomic and safety adaptations that do not change valid outputs:

- **Embedded locales instead of filesystem includes:** PHP's `LanguageLoader` includes `src/lang/<locale>/*.php` from disk. Go embeds all 20 locale tables directly in compiled code, eliminating filesystem I/O and path-traversal risk (such as `../en`). Use `DefaultCatalog()` and `WithCatalog` to add or override translations at runtime.
- **Typed sentinel errors:** PHP catches `Throwable` inside `CronTranslator::translate` and rethrows `CronParsingException` for syntax errors, unknown locales, and missing translation keys alike. Go returns a `*ParseError` that always matches `ErrCronParsing` and additionally unwraps to `ErrLocaleNotFound` or `ErrMissingTranslation` so callers can tell those failures apart.
- **Bounded input lengths:** Go rejects expressions longer than `MaxExpressionLength` (1024 bytes) and locale codes longer than `MaxLocaleLength` (64 bytes) with `ErrCronParsing`, and truncates error snippets to 64 bytes.

## Migration traps

- **Extra spaces around fields:** Just like PHP's `explode(' ', $cron)`, leading spaces or double spaces (`" 0 0 * * *"` or `"0  0 * * *"`) fail parsing because an empty field token is invalid. Trim or normalize user input before translating if your forms allow extra spaces.
- **Uppercase `@`-macros:** `@DAILY` is rejected just like in PHP; macros are matched case-sensitively (`@daily`).
- **Missing upstream keys in specific locales:** `@reboot` is defined in 7 of the 20 upstream locales (`cs`, `da`, `en`, `pl`, `ru`, `tr`, `ua`), and `pl` omits `connector.and` for discrete weekday lists. Use a custom `Catalog` (see [Cookbook](cookbook.md)) if your app requires those combinations.
