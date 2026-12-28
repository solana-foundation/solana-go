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

// Package txid finds the value that identifies a transaction in RPC requests.
package txid

import (
	"bytes"
	"slices"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/internal/blake3"
)

// Signature returns the value that RPC methods and subscriptions take to find
// tx: its first signature, or for v2 (SIMD-0759) the 32 bytes of its ID and 32
// bytes of 0xff. It returns the zero signature when the fee payer has not
// signed, and an error when a v2 message does not encode. Kit:
// getSignatureFromTransaction.
func Signature(tx *solana.Transaction) (solana.Signature, error) {
	entries := tx.TypedSignatures()
	if len(entries) == 0 || bytes.Equal(entries[0].Signature, make([]byte, solana.SignatureLength)) {
		return solana.Signature{}, nil
	}
	if tx.Message.GetVersion() != solana.MessageVersionV2 {
		return solana.Signature(entries[0].Signature), nil
	}
	message, err := tx.Message.MarshalBinary()
	if err != nil {
		return solana.Signature{}, err
	}
	id := messageID(message)
	return solana.Signature(slices.Concat(id[:], bytes.Repeat([]byte{0xff}, 32))), nil
}

// messageID returns the ID of the transaction with the encoded message.
func messageID(message []byte) [32]byte {
	return blake3.Sum256(slices.Concat([]byte("solana-tx-message-v1"), message))
}
