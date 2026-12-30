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

// Package txv2 builds, signs, sends and decodes v2 transactions (SIMD-0759): v1
// transactions (SIMD-0385) with typed signatures, so that a signer can use
// Ed25519 or ML-DSA-44, a post-quantum scheme.
//
// SIMD-0759 is not final and not active on mainnet. The module has v0 versions,
// so anything here can change or go away. It has nothing to do with the v2
// branch of the SDK.
package txv2

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"

	bin "github.com/gagliardetto/binary"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"

	"github.com/gagliardetto/solana-go/experimental/internal/blake3"
)

// The first byte is the only difference between a v1 and a v2 message.
const (
	messagePrefixV1 = 0x81
	messagePrefixV2 = 0x82
)

// Transaction is a v2 transaction. Create it with [NewTransaction] or
// [TransactionFromBytes].
type Transaction struct {
	// Message is held in its v1 form: its MarshalBinary and ToBase64 return v1
	// bytes. Sign and hash the bytes of [Transaction.MarshalMessage] instead.
	Message solana.Message
	// Signatures has one entry for each required signer, in signer order. A
	// signer that has not signed has an Ed25519 entry with 64 zero bytes.
	Signatures []TypedSignature
}

// NewTransaction compiles the instructions into an unsigned transaction. It
// takes the options of [solana.NewTransaction] and fails like it does for v1: for
// address tables, for ComputeBudget instructions and above the v1 limits. A
// [solana.TransactionMessageVersion] option has no effect.
func NewTransaction(instructions []solana.Instruction, recentBlockHash solana.Hash, opts ...solana.TransactionOption) (*Transaction, error) {
	// The last version option wins. Clip keeps append out of the caller's array.
	opts = append(slices.Clip(opts), solana.TransactionMessageVersion(solana.MessageVersionV1))
	tx, err := solana.NewTransaction(instructions, recentBlockHash, opts...)
	if err != nil {
		return nil, err
	}
	signatures := make([]TypedSignature, tx.Message.Header.NumRequiredSignatures)
	for i := range signatures {
		signatures[i].Signature = make([]byte, solana.SignatureLength)
	}
	return &Transaction{Message: tx.Message, Signatures: signatures}, nil
}

// TransactionFromBytes decodes a transaction from the whole slice and does not
// keep a reference to it. It fails for another version, for short input, for
// trailing bytes, when the header requires no signatures or more than there are
// account keys, and for an unknown scheme ([ErrUnsupportedSignatureScheme]). It
// does not check the rest of the message: call tx.Message.Sanitize() for that.
func TransactionFromBytes(data []byte) (*Transaction, error) {
	if len(data) == 0 || data[0] != messagePrefixV2 {
		return nil, errors.New("not a v2 transaction: the first byte must be 0x82")
	}
	data = bytes.Clone(data)
	data[0] = messagePrefixV1
	decoder := bin.NewBinDecoder(data)
	var tx Transaction
	if err := tx.Message.UnmarshalV1(decoder); err != nil {
		return nil, fmt.Errorf("unable to decode the message: %w", err)
	}
	numSignatures := int(tx.Message.Header.NumRequiredSignatures)
	if numSignatures == 0 || numSignatures > len(tx.Message.AccountKeys) {
		return nil, fmt.Errorf("invalid header: %d required signatures for %d account keys", numSignatures, len(tx.Message.AccountKeys))
	}
	tx.Signatures = make([]TypedSignature, numSignatures)
	for i := range tx.Signatures {
		if err := tx.Signatures[i].unmarshal(decoder); err != nil {
			return nil, fmt.Errorf("unable to read signature %d: %w", i, err)
		}
	}
	if decoder.Remaining() > 0 {
		return nil, fmt.Errorf("%d trailing bytes after the signatures", decoder.Remaining())
	}
	return &tx, nil
}

// MarshalMessage encodes the message in its v2 form, the bytes that the signers
// sign.
func (tx *Transaction) MarshalMessage() ([]byte, error) {
	message, err := tx.Message.MarshalV1()
	if err != nil {
		return nil, err
	}
	message[0] = messagePrefixV2
	return message, nil
}

// MarshalBinary encodes the transaction. It fails when the header requires no
// signatures, when their number is not the one that the header requires, or when
// a signature does not fit its scheme. It does not verify the signatures.
func (tx *Transaction) MarshalBinary() ([]byte, error) {
	out, err := tx.MarshalMessage()
	if err != nil {
		return nil, err
	}
	if err := tx.checkSignatureCount(); err != nil {
		return nil, err
	}
	for i, sig := range tx.Signatures {
		if err := sig.check(); err != nil {
			return nil, fmt.Errorf("signature %d: %w", i, err)
		}
		out = sig.appendTo(out)
	}
	return out, nil
}

// Sign adds the signatures of the signers, in any order, and keeps the other
// ones, so the signers can sign in several calls. It fails, and changes nothing,
// when a signer is not a required signer or cannot sign, when the header requires
// no signatures, or when their number is not the one that the header requires.
func (tx *Transaction) Sign(signers ...Signer) error {
	message, err := tx.MarshalMessage()
	if err != nil {
		return err
	}
	if err := tx.checkSignatureCount(); err != nil {
		return err
	}
	signatures := slices.Clone(tx.Signatures)
	for _, signer := range signers {
		address := signer.Address()
		i := slices.Index(tx.Message.Signers(), address)
		if i < 0 {
			return fmt.Errorf("%s is not a required signer", address)
		}
		if signatures[i], err = signer.Sign(message); err != nil {
			return fmt.Errorf("unable to sign for %s: %w", address, err)
		}
	}
	tx.Signatures = signatures
	return nil
}

// VerifySignatures verifies every signature against the address of its signer.
// The error names the first signer whose signature is missing or not valid. It
// also fails when the header requires no signatures.
func (tx *Transaction) VerifySignatures() error {
	message, err := tx.MarshalMessage()
	if err != nil {
		return err
	}
	if err := tx.checkSignatureCount(); err != nil {
		return err
	}
	for i, signer := range tx.Message.Signers() {
		sig := tx.Signatures[i]
		if err := sig.check(); err != nil {
			return fmt.Errorf("invalid signature by %s: %w", signer, err)
		}
		if !sig.verify(signer, message) {
			return fmt.Errorf("invalid signature by %s", signer)
		}
	}
	return nil
}

func (tx *Transaction) checkSignatureCount() error {
	numRequired, numKeys := int(tx.Message.Header.NumRequiredSignatures), len(tx.Message.AccountKeys)
	if numRequired == 0 || len(tx.Signatures) != numRequired || numRequired > numKeys {
		return fmt.Errorf("invalid signature count: header requires %d, got %d signatures and %d account keys",
			numRequired, len(tx.Signatures), numKeys)
	}
	return nil
}

// ID identifies a [Transaction] on the cluster. It is a hash of the message, so
// it does not depend on the signatures.
type ID [32]byte

// ID returns the ID of the transaction, which does not have to be signed. It
// fails when the message does not encode.
func (tx *Transaction) ID() (ID, error) {
	message, err := tx.MarshalMessage()
	if err != nil {
		return ID{}, err
	}
	return blake3.Sum256(slices.Concat([]byte("solana-tx-message-v1"), message)), nil
}

// String returns the ID in lower-case hex, as nodes write it.
func (id ID) String() string {
	return hex.EncodeToString(id[:])
}

// Signature returns the value to pass to RPC methods and subscriptions that find
// a transaction by its signature: the ID and 32 bytes of 0xff.
func (id ID) Signature() solana.Signature {
	return solana.Signature(slices.Concat(id[:], bytes.Repeat([]byte{0xff}, 32)))
}

// SendTransaction sends a signed transaction and returns its ID, without waiting
// for a confirmation. It always uses the base64 encoding, whatever opts says.
// After an RPC error it still returns the ID, because the transaction may have
// landed. When the transaction does not encode, the ID is zero.
func SendTransaction(ctx context.Context, client *rpc.Client, tx *Transaction, opts rpc.TransactionOpts) (ID, error) {
	wire, err := tx.MarshalBinary()
	if err != nil {
		return ID{}, fmt.Errorf("unable to encode the transaction: %w", err)
	}
	id, err := tx.ID()
	if err != nil {
		return ID{}, err
	}
	opts.Encoding = solana.EncodingBase64
	// The reply is the ID in hex, which solana.Signature cannot decode.
	var reply any
	err = client.RPCCallForInto(ctx, &reply, "sendTransaction", []any{base64.StdEncoding.EncodeToString(wire), opts.ToMap()})
	return id, err
}
