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

package txv2

import (
	"crypto/sha256"
	"fmt"

	"filippo.io/mldsa"
	"github.com/gagliardetto/solana-go"
)

// Signer signs a [Transaction] for one address. [Ed25519Signer] and
// [MLDSA44PrivateKey] implement it.
type Signer interface {
	// Address returns the address that the signature is for.
	Address() solana.PublicKey
	// Sign signs the bytes that [Transaction.MarshalMessage] returns.
	Sign(message []byte) (TypedSignature, error)
}

// Ed25519Signer is a [Signer] with an Ed25519 key.
type Ed25519Signer solana.PrivateKey

// Address returns the public key, or the zero address when the key is not valid.
func (k Ed25519Signer) Address() solana.PublicKey {
	if !solana.PrivateKey(k).IsValid() {
		return solana.PublicKey{} // PrivateKey.PublicKey panics
	}
	return solana.PrivateKey(k).PublicKey()
}

// Sign signs the message with Ed25519. It fails when the key is not valid.
func (k Ed25519Signer) Sign(message []byte) (TypedSignature, error) {
	signature, err := solana.PrivateKey(k).Sign(message)
	if err != nil {
		return TypedSignature{}, err
	}
	return TypedSignature{Signature: signature[:]}, nil
}

// MLDSA44PrivateKey is a [Signer] with an ML-DSA-44 key. It is safe for
// concurrent use. Create it with [NewMLDSA44PrivateKey]; the zero value is not
// usable.
type MLDSA44PrivateKey struct {
	key     func() *mldsa.PrivateKey // a func, because fmt and spew follow a pointer and print the secret
	address solana.PublicKey
	bump    uint8
}

// NewMLDSA44PrivateKey derives a key from a 32-byte secret seed, which must come
// from crypto/rand. It fails for a seed of another length. The seed is not the
// seed xi of FIPS 204: as in the Rust SDK, it is hashed first to get xi.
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
	address, bump, err := solana.FindProgramAddress(seeds, solana.SystemProgramID)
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
// an account of a transaction. It is not the ML-DSA-44 public key.
func (k *MLDSA44PrivateKey) Address() solana.PublicKey {
	return k.address
}

// Sign signs the message with ML-DSA-44. The same message always gives the same
// signature.
func (k *MLDSA44PrivateKey) Sign(message []byte) (TypedSignature, error) {
	// Deterministic, as in the Rust SDK.
	signature, err := k.key().SignDeterministic(message, &mldsa.Options{Context: string(k.address[:])})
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
