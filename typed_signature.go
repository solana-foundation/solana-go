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
	"bytes"
	"errors"
	"fmt"
	"slices"

	"filippo.io/mldsa"
	bin "github.com/gagliardetto/binary"

	"github.com/gagliardetto/solana-go/internal/blake3"
)

// SignatureScheme is the scheme byte of a signature in a v2 transaction
// (SIMD-0759).
//
// Experimental: SIMD-0759 is not final and not active on mainnet, so this can change.
type SignatureScheme uint8

// The signature schemes of v2 transactions.
//
// Experimental: SIMD-0759 is not final and not active on mainnet, so this can change.
const (
	// SignatureSchemeEd25519 has no bump, no public key and a 64-byte signature.
	SignatureSchemeEd25519 SignatureScheme = 0
	// SignatureSchemeMLDSA44 has a bump, a 1312-byte public key and a 2420-byte
	// signature.
	SignatureSchemeMLDSA44 SignatureScheme = 1
)

// ErrUnsupportedSignatureScheme is returned for a signature scheme that this
// package does not know.
//
// Experimental: SIMD-0759 is not final and not active on mainnet, so this can change.
var ErrUnsupportedSignatureScheme = errors.New("unsupported signature scheme")

// ErrFeePayerSignatureMissing is returned by [Transaction.LookupSignature] when
// the fee payer has not signed the transaction.
var ErrFeePayerSignatureMissing = errors.New("transaction is not signed by its fee payer")

// TypedSignature is one signature of a v2 transaction (SIMD-0759). The scheme
// decides the lengths of its fields.
//
// Experimental: SIMD-0759 is not final and not active on mainnet, so this can change.
type TypedSignature struct {
	Scheme    SignatureScheme
	Bump      uint8  // zero for Ed25519
	PublicKey []byte // empty for Ed25519
	Signature []byte
}

func (s SignatureScheme) lengths() (publicKey, signature int, err error) {
	switch s {
	case SignatureSchemeEd25519:
		return 0, SignatureLength, nil
	case SignatureSchemeMLDSA44:
		return mldsa.MLDSA44PublicKeySize, mldsa.MLDSA44SignatureSize, nil
	default:
		return 0, 0, fmt.Errorf("%w: %d", ErrUnsupportedSignatureScheme, s)
	}
}

// clone returns a deep copy, with a nil PublicKey when it is empty.
func (sig TypedSignature) clone() TypedSignature {
	sig.PublicKey = append([]byte(nil), sig.PublicKey...)
	sig.Signature = append([]byte(nil), sig.Signature...)
	return sig
}

// appendTo appends the wire form: scheme || bump || public key || signature.
func (sig TypedSignature) appendTo(buf []byte) []byte {
	buf = append(buf, byte(sig.Scheme))
	if sig.Scheme != SignatureSchemeEd25519 {
		buf = append(buf, sig.Bump)
	}
	buf = append(buf, sig.PublicKey...)
	return append(buf, sig.Signature...)
}

func (sig *TypedSignature) unmarshal(decoder *bin.Decoder) error {
	scheme, err := decoder.ReadUint8()
	if err != nil {
		return err
	}
	sig.Scheme = SignatureScheme(scheme)
	publicKeyLen, signatureLen, err := sig.Scheme.lengths()
	if err != nil {
		return err
	}
	if sig.Scheme != SignatureSchemeEd25519 {
		if sig.Bump, err = decoder.ReadUint8(); err != nil {
			return err
		}
	}
	data, err := decoder.ReadBytes(publicKeyLen + signatureLen)
	if err != nil {
		return err
	}
	sig.PublicKey, sig.Signature = data[:publicKeyLen], data[publicKeyLen:]
	*sig = sig.clone() // the decoder returns a subslice of its input
	return nil
}

// TypedSignatures returns a copy of the signatures, in signer order. It is
// empty until the transaction is signed or decoded. After that, a signer that
// has not signed has an Ed25519 entry with 64 zero bytes. The entries of a
// legacy, v0 or v1 transaction are its Signatures.
//
// Experimental: SIMD-0759 is not final and not active on mainnet, so this can change.
func (tx *Transaction) TypedSignatures() []TypedSignature {
	if tx.Message.version != MessageVersionV2 {
		out := make([]TypedSignature, len(tx.Signatures))
		for i, sig := range tx.Signatures {
			out[i].Signature = sig[:]
		}
		return out
	}
	out := make([]TypedSignature, len(tx.typedSignatures))
	for i, sig := range tx.typedSignatures {
		out[i] = sig.clone()
	}
	return out
}

// LookupSignature returns the value to pass to RPC methods and subscriptions to
// find the transaction, the same value that SendTransaction returns: the first
// signature, or for v2 (SIMD-0759) the 32 bytes of the transaction ID and 32
// bytes of 0xff. For v2, hex.EncodeToString(sig[:32]) is the ID. It returns
// [ErrFeePayerSignatureMissing] when the fee payer has not signed, and an error
// when a v2 message does not encode.
//
// The v2 value is experimental: SIMD-0759 is not final and not active on mainnet.
func (tx *Transaction) LookupSignature() (Signature, error) {
	entries := tx.TypedSignatures()
	if len(entries) == 0 || bytes.Equal(entries[0].Signature, make([]byte, SignatureLength)) {
		return Signature{}, ErrFeePayerSignatureMissing
	}
	if tx.Message.version != MessageVersionV2 {
		return Signature(entries[0].Signature), nil
	}
	message, err := tx.Message.MarshalBinary()
	if err != nil {
		return Signature{}, err
	}
	return signatureFromID(messageID(message)), nil
}

// signatureFromID returns the Signature that holds the ID of a v2 transaction.
func signatureFromID(id [32]byte) Signature {
	return Signature(slices.Concat(id[:], bytes.Repeat([]byte{0xff}, 32)))
}

// messageID returns the ID of the transaction with the encoded message.
func messageID(message []byte) [32]byte {
	return blake3.Sum256(slices.Concat([]byte("solana-tx-message-v1"), message))
}

// SetTypedSignature stores a copy of sig for signer i of a v2 transaction. It
// does not verify the signature. It fails, and changes nothing, when the
// message is not v2, i is not a required signer, the scheme is unknown
// ([ErrUnsupportedSignatureScheme]) or a field does not fit the scheme.
//
// Experimental: SIMD-0759 is not final and not active on mainnet, so this can change.
func (tx *Transaction) SetTypedSignature(i int, sig TypedSignature) error {
	if tx.Message.version != MessageVersionV2 {
		return fmt.Errorf("typed signatures require a v2 message")
	}
	if numRequired := int(tx.Message.Header.NumRequiredSignatures); i < 0 || i >= numRequired {
		return fmt.Errorf("signature index %d out of range: header requires %d signatures", i, numRequired)
	}
	publicKeyLen, signatureLen, err := sig.Scheme.lengths()
	if err != nil {
		return err
	}
	if len(sig.PublicKey) != publicKeyLen || len(sig.Signature) != signatureLen {
		return fmt.Errorf("signature scheme %d needs a public key of %d bytes and a signature of %d bytes, got %d and %d",
			sig.Scheme, publicKeyLen, signatureLen, len(sig.PublicKey), len(sig.Signature))
	}
	if sig.Scheme == SignatureSchemeEd25519 && sig.Bump != 0 {
		return fmt.Errorf("an Ed25519 signature has no bump, got %d", sig.Bump)
	}
	typedSignatures := tx.paddedTypedSignatures()
	typedSignatures[i] = sig.clone()
	tx.typedSignatures = typedSignatures
	return nil
}

// paddedTypedSignatures returns a new slice of the entries, with a placeholder
// for each missing one.
func (tx *Transaction) paddedTypedSignatures() []TypedSignature {
	out := slices.Clone(tx.typedSignatures)
	for len(out) < int(tx.Message.Header.NumRequiredSignatures) {
		out = append(out, TypedSignature{Signature: make([]byte, SignatureLength)})
	}
	return out
}

func (tx *Transaction) checkSignatureFields() error {
	if tx.Message.version == MessageVersionV2 && len(tx.Signatures) > 0 {
		return newSanitizeError("v2 transaction: Signatures must be empty; use SetTypedSignature")
	}
	return nil
}

// verify accepts any bump that derives the signer address, not only the
// canonical one, as the Rust SDK does.
func (sig TypedSignature) verify(signer PublicKey, message []byte) bool {
	if sig.Scheme == SignatureSchemeEd25519 {
		return SignatureFromBytes(sig.Signature).Verify(signer, message)
	}
	seeds := append(typedSignerSeeds(sig.Scheme, sig.PublicKey), []byte{sig.Bump})
	address, err := CreateProgramAddress(seeds, SystemProgramID)
	if err != nil || address != signer {
		return false
	}
	key, err := mldsa.NewPublicKey(mldsa.MLDSA44(), sig.PublicKey)
	if err != nil {
		return false
	}
	return mldsa.Verify(key, message, sig.Signature, &mldsa.Options{Context: string(signer[:])}) == nil
}
