package stellar_test

import (
	"fmt"
	"testing"

	"github.com/soroworks/soroprobe/internal/stellar"
)



// ExampleEncodeKey demonstrates encoding a Stellar ledger key.
// ExampleEncodeKey demonstrates encoding a Stellar ledger key.
func ExampleEncodeKey() {
	contract, err := stellar.ParseContractID("CDLZFC3SYJYDZT7K67VZ75HPJVIEUVNIXF47ZG2FB2RMQQVU2HHGCYSC")
	if err != nil {
		panic(err)
	}
	key := stellar.InstanceKey(contract)
	encoded, err := stellar.EncodeKey(key)
	if err != nil {
		panic(err)
	}
	fmt.Println(len(encoded) > 0)
	// Output:
	// true
}
func TestKeyEncodingDummy(t *testing.T) {
	// keys_test.go stub to avoid empty file or duplicate ExampleEncodeKey
}
