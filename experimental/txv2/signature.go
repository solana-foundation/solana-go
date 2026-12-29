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
	"errors"
	"fmt"

	"filippo.io/mldsa"
	bin "github.com/gagliardetto/binary"
	"github.com/gagliardetto/solana-go"
)

// SignatureScheme is the scheme byte of a signature.
type SignatureScheme uint8

// The signature schemes of SIMD-0759.
const (
	// SignatureSchemeEd25519 has no bump, no public key and a 64-byte signature.
	SignatureSchemeEd25519 SignatureScheme = 0
	// SignatureSchemeMLDSA44 has a bump, a 1312-byte public key and a 2420-byte
	// signature.
	SignatureSchemeMLDSA44 SignatureScheme = 1
)

// ErrUnsupportedSignatureScheme is returned for a signature scheme that this
// package does not know.
var ErrUnsupportedSignatureScheme = errors.New("unsupported signature scheme")

// TypedSignature is one signature of a [Transaction]. The scheme decides the
// lengths of its fields.
type TypedSignature struct {
	Scheme    SignatureScheme
	Bump      uint8  // zero for Ed25519
	PublicKey []byte // empty for Ed25519
	Signature []byte
}

func (s SignatureScheme) lengths() (publicKey, signature int, err error) {
	switch s {
	case SignatureSchemeEd25519:
		return 0, solana.SignatureLength, nil
	case SignatureSchemeMLDSA44:
		return mldsa.MLDSA44PublicKeySize, mldsa.MLDSA44SignatureSize, nil
	default:
		return 0, 0, fmt.Errorf("%w: %d", ErrUnsupportedSignatureScheme, s)
	}
}

// check returns an error when a field does not fit the scheme.
func (sig TypedSignature) check() error {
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
	return nil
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
	// Copies, so that an append to one field cannot write into the next one.
	sig.PublicKey = append([]byte(nil), data[:publicKeyLen]...)
	sig.Signature = append([]byte(nil), data[publicKeyLen:]...)
	return nil
}

// verify accepts any bump that derives the signer address, not only the
// canonical one, as the Rust SDK does. The signature must pass check.
func (sig TypedSignature) verify(signer solana.PublicKey, message []byte) bool {
	if sig.Scheme == SignatureSchemeEd25519 {
		return solana.Signature(sig.Signature).Verify(signer, message)
	}
	seeds := append(typedSignerSeeds(sig.Scheme, sig.PublicKey), []byte{sig.Bump})
	address, err := solana.CreateProgramAddress(seeds, solana.SystemProgramID)
	if err != nil || address != signer {
		return false
	}
	key, err := mldsa.NewPublicKey(mldsa.MLDSA44(), sig.PublicKey)
	if err != nil {
		return false
	}
	return mldsa.Verify(key, message, sig.Signature, &mldsa.Options{Context: string(signer[:])}) == nil
}

// typedSignerSeeds returns the program address seeds of a signer, without the bump.
func typedSignerSeeds(scheme SignatureScheme, publicKey []byte) [][]byte {
	hash := sha256.Sum256(publicKey)
	return [][]byte{[]byte("typed-signer"), {byte(scheme)}, hash[:]}
}
