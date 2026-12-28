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

package solana

import (
	"crypto/sha256"
	"fmt"

	"filippo.io/mldsa"
)

// MLDSA44PrivateKey signs v2 transactions with ML-DSA-44. It is safe for
// concurrent use. Create it with [NewMLDSA44PrivateKey]; the zero value is not
// usable.
//
// Experimental: SIMD-0759 is not final and not active on mainnet, so this can change.
type MLDSA44PrivateKey struct {
	key     func() *mldsa.PrivateKey // a func, because fmt and spew follow a pointer and print the secret
	address PublicKey
	bump    uint8
}

// NewMLDSA44PrivateKey derives a key from a 32-byte secret seed, which must come
// from crypto/rand. It fails for a seed of another length. The seed is not the
// seed xi of FIPS 204: as in the Rust SDK, it is hashed first to get xi.
//
// Experimental: SIMD-0759 is not final and not active on mainnet, so this can change.
func NewMLDSA44PrivateKey(seed []byte) (*MLDSA44PrivateKey, error) {
	if len(seed) != 32 {
		return nil, fmt.Errorf("an ML-DSA-44 seed has 32 bytes, got %d", len(seed))
	}
	xi := sha256.Sum256(append([]byte("solana-ml-dsa-44-key-derive-v1"), seed...))
	key, err := mldsa.NewPrivateKey(mldsa.MLDSA44(), xi[:])
	if err != nil {
		return nil, fmt.Errorf("unable to derive the ML-DSA-44 key: %w", err)
	}
	seeds := typedSignerSeeds(SignatureSchemeMLDSA44, key.PublicKey().Bytes())
	address, bump, err := FindProgramAddress(seeds, SystemProgramID)
	if err != nil {
		return nil, fmt.Errorf("unable to derive the signer address: %w", err)
	}
	return &MLDSA44PrivateKey{
		key:     func() *mldsa.PrivateKey { return key },
		address: address,
		bump:    bump,
	}, nil
}

// Address returns the signer address of the key, to use as the fee payer or as
// an account of a v2 transaction. It is not the ML-DSA-44 public key.
func (k *MLDSA44PrivateKey) Address() PublicKey {
	return k.address
}

// Sign signs the message bytes of a v2 transaction (Message.MarshalBinary). Pass
// the result to [Transaction.SetTypedSignature]. Signing is randomized, so two
// signatures of the same message differ.
func (k *MLDSA44PrivateKey) Sign(message []byte) (TypedSignature, error) {
	signature, err := k.key().Sign(nil, message, &mldsa.Options{Context: string(k.address[:])})
	if err != nil {
		return TypedSignature{}, fmt.Errorf("unable to sign with ML-DSA-44: %w", err)
	}
	return TypedSignature{
		Scheme:    SignatureSchemeMLDSA44,
		Bump:      k.bump,
		PublicKey: k.key().PublicKey().Bytes(),
		Signature: signature,
	}, nil
}

// typedSignerSeeds returns the program address seeds of a signer, without the bump.
func typedSignerSeeds(scheme SignatureScheme, publicKey []byte) [][]byte {
	hash := sha256.Sum256(publicKey)
	return [][]byte{[]byte("typed-signer"), {byte(scheme)}, hash[:]}
}
