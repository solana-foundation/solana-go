// Copyright 2026 github.com/gagliardetto
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package txv2_test

import (
	"bytes"
	"crypto/ed25519"
	"fmt"

	"github.com/gagliardetto/solana-go"

	"github.com/gagliardetto/solana-go/experimental/txv2"
)

// An ML-DSA-44 fee payer and an Ed25519 cosigner sign a transaction.
func Example() {
	// Fixed seeds for the example; fill them from crypto/rand in real code.
	payer, err := txv2.NewMLDSA44PrivateKey(bytes.Repeat([]byte{9}, 32))
	if err != nil {
		panic(err)
	}
	cosigner := txv2.Ed25519Signer(ed25519.NewKeyFromSeed(bytes.Repeat([]byte{2}, 32)))

	tx, err := txv2.NewTransaction(
		[]solana.Instruction{
			solana.NewInstruction(solana.MemoProgramID, solana.AccountMetaSlice{
				solana.Meta(cosigner.Address()).SIGNER(),
			}, []byte("hello")),
		},
		solana.Hash{}, // a blockhash from GetLatestBlockhash in real code
		solana.TransactionPayer(payer.Address()),
		// Set both limits: an unset one is 0, and the transaction fails.
		solana.TransactionV1Config(solana.TransactionConfig{}.
			WithComputeUnitLimit(50_000).
			WithLoadedAccountsDataSizeLimit(1<<20)),
	)
	if err != nil {
		panic(err)
	}
	if err := tx.Sign(payer, cosigner); err != nil {
		panic(err)
	}
	id, err := tx.ID()
	if err != nil {
		panic(err)
	}

	fmt.Println("fee payer:", payer.Address())
	fmt.Println("ID:", id)
	fmt.Println("signatures valid:", tx.VerifySignatures() == nil)
	// Output:
	// fee payer: GLQwHymNT5pFN8wmtrk943Ag2T5j6SCXLRtqgNouWDq
	// ID: ded88107e24e41beb7a3da5a6468255e101457d9c4a6f1a71bbe09ac1586152c
	// signatures valid: true
}
