package crontranslator_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-cron-translator"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	fmt.Println(crontranslator.Version != "")
	// Output: true
}
