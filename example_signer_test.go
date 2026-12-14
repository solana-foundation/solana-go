package solana_test

import (
	"crypto/ed25519"
	"fmt"

	"github.com/gagliardetto/solana-go"
)

// ExampleNewSigner validates a private key once and reuses the immutable Signer
// to sign serialized transaction messages without re-deriving the public key.
func ExampleNewSigner() {
	// Deterministic key for the example; load a real key in production code.
	privateKey := solana.PrivateKey(ed25519.NewKeyFromSeed(make([]byte, 32)))

	signer, err := solana.NewSigner(privateKey)
	if err != nil {
		panic(err)
	}

	payload := []byte("solana-go message")
	sig, err := signer.Sign(payload)
	if err != nil {
		panic(err)
	}

	fmt.Println("public key:", signer.PublicKey())
	fmt.Println("verified:", signer.PublicKey().Verify(payload, sig))
	// Output:
	// public key: 4zvwRjXUKGfvwnParsHAS3HuSVzV5cA4McphgmoCtajS
	// verified: true
}
