package crontranslator_test

import (
	"fmt"

	crontranslator "github.com/bowerbird-si/laravel-go-cron-translator"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	sentence, err := crontranslator.Translate("30 22 * * *")
	if err != nil {
		panic(err)
	}
	fmt.Println(sentence)

	french, err := crontranslator.Translate(
		"30 18 * * *",
		crontranslator.WithLocale("fr"),
		crontranslator.With24HourTime(true),
	)
	if err != nil {
		panic(err)
	}
	fmt.Println(french)
	// Output:
	// Every day at 10:30pm
	// Chaque jour à 18:30
}

func ExampleTranslate() {
	for _, expr := range []string{
		"* * * * *",
		"0 16 * * 1",
		"0 9 * * 1,3,5",
		"@weekly",
	} {
		out, err := crontranslator.Translate(expr)
		if err != nil {
			panic(err)
		}
		fmt.Println(out)
	}
	// Output:
	// Every minute
	// Every Monday at 4:00pm
	// Every Monday, Wednesday and Friday at 9:00am
	// Every Sunday at 12:00am
}

func ExampleTranslator() {
	tr, err := crontranslator.New(
		crontranslator.WithLocale("de"),
		crontranslator.With24HourTime(true),
	)
	if err != nil {
		panic(err)
	}

	out, err := tr.Translate("30 18 * * 1")
	if err != nil {
		panic(err)
	}
	fmt.Println(out)
	// Output:
	// Jeden Montag um 18:30 Uhr
}

func ExamplePluralize() {
	out, err := crontranslator.Pluralize("1 {day|days} 2 {hour|hours} 5 {minute|minutes}")
	if err != nil {
		panic(err)
	}
	fmt.Println(out)
	// Output:
	// 1 day 2 hours 5 minutes
}
