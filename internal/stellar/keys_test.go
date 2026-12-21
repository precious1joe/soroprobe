package stellar_test

import (
	"fmt"

	"github.com/stretchr/testify/assert"

	"github.com/soroworks/soroprobe/internal/stellar"
)

func ExampleEncodeKey() {
	pubKey := "GAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAWHF"
	encoded := stellar.EncodeKey(pubKey)
	fmt.Println(encoded)
	// Output:
	// acc:GAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAWHF
}





