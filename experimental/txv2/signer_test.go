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
	"slices"
	"testing"

	"filippo.io/mldsa"
	"github.com/davecgh/go-spew/spew"
	"github.com/gagliardetto/solana-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mustSign(t *testing.T, signer Signer, message []byte) TypedSignature {
	t.Helper()
	sig, err := signer.Sign(message)
	require.NoError(t, err)
	return sig
}

// Port of anza-xyz/solana-sdk 276d032a (PR 1137) keypair/src/typed.rs
// `openssl_reference_vector`.
func TestMLDSA44_OpenSSLVector(t *testing.T) {
	key := mldsaSigner(t, 0)
	assert.Equal(t, "4VZ4tJqmSvdZEAzhwyFwk6zfTrMD1QqV1BW35KQtEp7B", key.Address().String())
	sig := mustSign(t, key, []byte("SIMD-0759"))
	assert.Equal(t, SignatureSchemeMLDSA44, sig.Scheme)
	assert.Equal(t, uint8(254), sig.Bump)
	assert.Equal(t, "21d40d83aaea82f8ec56ee7d805f4099e38ba0f8a43c6f7a81c3537c499e60c3",
		fmt.Sprintf("%x", sha256.Sum256(sig.Signature)))
}

// Port of blueshift-gg/solana-sdk 68650ae7 ml-dsa-keypair/src/lib.rs
// `seed_to_address_vectors`.
func TestMLDSA44_SeedToAddress(t *testing.T) {
	seed := make([]byte, 32)
	for i := range seed {
		seed[i] = byte(i)
	}
	key, err := NewMLDSA44PrivateKey(seed)
	require.NoError(t, err)
	assert.Equal(t, "ANs5WiVVQwFjf89gEkMyDbSHCfKm2UznpRjMCkhfaRGz", key.Address().String())
	sig := mustSign(t, key, nil)
	assert.Equal(t, uint8(253), sig.Bump)
	assert.Equal(t, "7b23206e4dcccb0e31ebf5983ea3690ef755e204341c8e726e7f8ec177869ca7",
		fmt.Sprintf("%x", sha256.Sum256(sig.PublicKey)))
}

func TestMLDSA44_RejectsSeedLength(t *testing.T) {
	for _, n := range []int{0, 31, 33} {
		_, err := NewMLDSA44PrivateKey(make([]byte, n))
		require.ErrorContains(t, err, fmt.Sprintf("got %d", n))
	}
}

func TestMLDSA44_PrintHidesSecret(t *testing.T) {
	seed := [32]byte{1, 2, 3}
	xi := sha256.Sum256(slices.Concat([]byte("solana-ml-dsa-44-key-derive-v1"), seed[:]))
	key, err := NewMLDSA44PrivateKey(seed[:])
	require.NoError(t, err)
	for _, format := range []string{"%v", "%+v", "%s"} {
		for _, printed := range []string{fmt.Sprintf(format, key), fmt.Sprintf(format, *key)} {
			assert.NotContains(t, printed, fmt.Sprint(seed), format)
			assert.NotContains(t, printed, fmt.Sprint(xi), format)
		}
	}
	assert.NotContains(t, spew.Sdump(key), fmt.Sprintf("% x", xi[:8]), "spew")
}

func TestEd25519Signer_RejectsInvalidKey(t *testing.T) {
	for name, key := range map[string]Ed25519Signer{"nil": nil, "short": {1, 2, 3}} {
		t.Run(name, func(t *testing.T) {
			assert.Zero(t, key.Address())
			_, err := key.Sign([]byte("message"))
			require.Error(t, err)
			tx, _, _ := unsignedMixedTx(t)
			require.ErrorContains(t, tx.Sign(key), "is not a required signer")
		})
	}
}

// Port of these upstream tests:
//   - blueshift-gg/solana-sdk 68650ae7 transaction/src/versioned/mod.rs
//     `verification_fails_on_tampering`. Its other_key case also covers
//     `signature_with_substituted_public_key_fails` of ml-dsa-keypair/src/lib.rs.
//   - solana-foundation/solana-web3.js a4822805 transaction-v2-test.ts "accepts a
//     non-canonical bump that derives an off-curve address", "does not verify a
//     signature made for the address of another bump", "is false for an Ed25519
//     signature on an ML-DSA-44 signer address" and "is false for an ML-DSA-44
//     signature made with an empty context".
func TestVerifySignatures_MLDSA44(t *testing.T) {
	key, cosigner := mldsaSigner(t, 9), ed25519Signer(3)

	// Bump 254 is off-curve too, so it gives the same key a second address.
	publicKeyHash := sha256.Sum256(mustSign(t, key, nil).PublicKey)
	bump254Address, err := solana.CreateProgramAddress(
		[][]byte{[]byte("typed-signer"), {1}, publicKeyHash[:], {254}}, solana.SystemProgramID)
	require.NoError(t, err)
	// Bump 252 gives an on-curve hash, which is not a valid address.
	bump252Hash := solana.PublicKey(sha256.Sum256(slices.Concat([]byte("typed-signer"), []byte{1},
		publicKeyHash[:], []byte{252}, solana.SystemProgramID[:], []byte("ProgramDerivedAddress"))))
	require.True(t, solana.IsOnCurve(bump252Hash[:]))

	signWithContext := func(message []byte, bump uint8, context string) TypedSignature {
		signature, err := key.key().Sign(nil, message, &mldsa.Options{Context: context})
		require.NoError(t, err)
		return TypedSignature{
			Scheme:    SignatureSchemeMLDSA44,
			Bump:      bump,
			PublicKey: key.key().PublicKey().Bytes(),
			Signature: signature,
		}
	}

	cases := []struct {
		name  string
		payer solana.PublicKey
		sign  func(message []byte) TypedSignature
		valid bool
	}{
		{"non_canonical_bump", bump254Address, func(message []byte) TypedSignature {
			return signWithContext(message, 254, string(bump254Address[:]))
		}, true},
		{"address_of_other_bump", bump254Address, func(message []byte) TypedSignature {
			sig := mustSign(t, key, message)
			sig.Bump = 254
			return sig
		}, false},
		{"on_curve_address", bump252Hash, func(message []byte) TypedSignature {
			return signWithContext(message, 252, string(bump252Hash[:]))
		}, false},
		{"zero_address", solana.PublicKey{}, func(message []byte) TypedSignature {
			return signWithContext(message, 252, string(make([]byte, 32)))
		}, false},
		{"empty_context", key.Address(), func(message []byte) TypedSignature {
			return signWithContext(message, 255, "")
		}, false},
		{"flipped_signature", key.Address(), func(message []byte) TypedSignature {
			sig := mustSign(t, key, message)
			sig.Signature[0] ^= 1
			return sig
		}, false},
		{"wrong_bump", key.Address(), func(message []byte) TypedSignature {
			sig := mustSign(t, key, message)
			sig.Bump = 254
			return sig
		}, false},
		{"other_key", key.Address(), func(message []byte) TypedSignature {
			return mustSign(t, mldsaSigner(t, 8), message)
		}, false},
		{"other_message", key.Address(), func([]byte) TypedSignature {
			return mustSign(t, key, []byte("other message"))
		}, false},
		{"ed25519", key.Address(), func(message []byte) TypedSignature {
			return mustSign(t, cosigner, message)
		}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tx, _, _ := unsignedMixedTx(t)
			tx.Message.AccountKeys[0] = tc.payer
			message, err := tx.MarshalMessage()
			require.NoError(t, err)
			tx.Signatures = []TypedSignature{tc.sign(message), mustSign(t, cosigner, message)}

			err = tx.VerifySignatures()
			if tc.valid {
				require.NoError(t, err)
			} else {
				require.EqualError(t, err, "invalid signature by "+tc.payer.String())
			}
		})
	}
}
