package scval_test

import (
	"fmt"

	"github.com/soroworks/soroprobe/internal/scval"
)




// ExampleNewRegistry demonstrates creating a new registry and encoding a value.
func ExampleNewRegistry() {
	reg := scval.NewRegistry()
	val, err := reg.Encode("u32:42")
	if err != nil {
		panic(err)
	}
	decoded, err := reg.Decode(val)
	if err != nil {
		panic(err)
	}
	fmt.Println(decoded)
	// Output:
	// 42
}
