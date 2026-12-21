package scval_test

import (
	"fmt"

	"github.com/soroworks/soroprobe/internal/scval"
)

func ExampleNewRegistry() {
	reg := scval.NewRegistry()
	fmt.Println(reg != nil)
	// Output:
	// true
}
