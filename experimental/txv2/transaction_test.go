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
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// From VersionedTransaction::try_new_typed of blueshift-gg/solana-sdk 68650ae7,
// signer seeds [1; 32] and [2; 32].
const goldenTx = "8202010107000000bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb01048a88e3dd7409" +
	"f195fd52db2d3cba5d72ca6709bf1d94121bf3748801b40f6f5c8139770ea87d175f56a35466c34c7ecccb8d8a91b4ee" +
	"37a25df60f5b8fc9b3940404040404040404040404040404040404040404040404040404040404040404101010101010" +
	"10101010101010101010101010101010101010101010101010108813000000000000400d030003030300000102010203" +
	"00a70803841f331a1e292e8f79d10c993dcbbe21e9d461beec218ef6414a9614c854b11e256451543544d09dabdd080f" +
	"135702a08d8e25c2abeca7fad9495b1100007ac46e82ea2c3f61473ffed21c35a71ff642be91b80779599f8ff74cf280" +
	"b407c8d177263370a49999ef11b14e76f71dcb2865c64314d4fa0be48f9fbb22ec03"

// From blueshift-gg/solana-sdk 68650ae7 message/src/versions/mod.rs
// `test_txid_message_vectors`.
const (
	vectorMessage = "82010001040000000404040404040404040404040404040404040404040404040404040404040404010301010101010101010101010101010101010101010101010101010101010101010202020202020202020202020202020202020202020202020202020202020202030303030303030303030303030303030303030303030303030303030303030310270000020203000001010203"
	vectorID      = "d5fbdabcd1c7d623af43ddc21cf404e3e3ea62459c2520de5448ae318e5dac9f"
)

const mldsaEntryLen = 1 + 1 + 1312 + 2420

func bytes32(b byte) [32]byte {
	return [32]byte(bytes.Repeat([]byte{b}, 32))
}

func mustHex(t testing.TB, s string) []byte {
	t.Helper()
	out, err := hex.DecodeString(s)
	require.NoError(t, err)
	return out
}

func mustMarshal(t testing.TB, tx *Transaction) []byte {
	t.Helper()
	out, err := tx.MarshalBinary()
	require.NoError(t, err)
	return out
}

func ed25519Signer(seed byte) Ed25519Signer {
	return Ed25519Signer(ed25519.NewKeyFromSeed(bytes.Repeat([]byte{seed}, 32)))
}

func mldsaSigner(t testing.TB, seed byte) *MLDSA44PrivateKey {
	t.Helper()
	key, err := NewMLDSA44PrivateKey(bytes.Repeat([]byte{seed}, 32))
	require.NoError(t, err)
	return key
}

// unsignedMixedTx is `mixed_message` of anza-xyz/solana-sdk 276d032a (PR 1137)
// transaction/tests/v2.rs.
func unsignedMixedTx(t testing.TB) (tx *Transaction, payer *MLDSA44PrivateKey, cosigner Ed25519Signer) {
	t.Helper()
	payer, cosigner = mldsaSigner(t, 0), ed25519Signer(3)
	ix := solana.NewInstruction(solana.SystemProgramID,
		solana.AccountMetaSlice{solana.Meta(cosigner.Address()).SIGNER()}, []byte{1, 2, 3})
	tx, err := NewTransaction([]solana.Instruction{ix}, solana.Hash{},
		solana.TransactionPayer(payer.Address()),
		solana.TransactionV1Config(solana.TransactionConfig{}.WithPriorityFee(42)),
	)
	require.NoError(t, err)
	return tx, payer, cosigner
}

func signedMixedTx(t testing.TB) (tx *Transaction, wire []byte, messageLen int) {
	t.Helper()
	tx, payer, cosigner := unsignedMixedTx(t)
	require.NoError(t, tx.Sign(cosigner, payer))
	message, err := tx.MarshalMessage()
	require.NoError(t, err)
	return tx, mustMarshal(t, tx), len(message)
}

// The bytes that anza-xyz/solana-sdk 276d032a (PR 1137) gives for
// `mixed_message` of transaction/tests/v2.rs.
func TestTransaction_RustMixedVector(t *testing.T) {
	tx, wire, messageLen := signedMixedTx(t)
	assert.Equal(t, "82020101030000000000000000000000000000000000000000000000000000000000000000000000010333e394e8e3fa3e879ec7b3945d66e3e3a6e3258db12168bfb84b0325adc9c11aed4928c628d1c2c6eae90338905995612959273a5c63f93636c14614ac8737d100000000000000000000000000000000000000000000000000000000000000002a000000000000000201030001010203",
		hex.EncodeToString(wire[:messageLen]))
	assert.Len(t, wire, 3953)
	assert.Equal(t, "f52167b654fc21d7ef8b0cd3066282ebcb71cf8819c087597d0e6f44b9ed58a2", fmt.Sprintf("%x", sha256.Sum256(wire)))
	id, err := tx.ID()
	require.NoError(t, err)
	assert.Equal(t, "c3fae7a1faa349205e38ecccdc82deab74f255fbc23d1e148cd803e67d0011ad", id.String())

	decoded, err := TransactionFromBytes(wire)
	require.NoError(t, err)
	// The transaction must not share memory with the input or between signatures.
	clear(wire)
	_ = append(decoded.Signatures[0].Signature, make([]byte, 65)...)
	assert.Equal(t, tx, decoded)
	require.NoError(t, decoded.VerifySignatures())
}

func TestTransaction_RustGoldenVector(t *testing.T) {
	raw := mustHex(t, goldenTx)
	payer, cosigner := ed25519Signer(1), ed25519Signer(2)
	ix := solana.NewInstruction(bytes32(0x10), solana.AccountMetaSlice{
		solana.Meta(payer.Address()).WRITE().SIGNER(),
		solana.Meta(cosigner.Address()).SIGNER(),
		solana.Meta(bytes32(0x04)).WRITE(),
	}, []byte{1, 2, 3})
	tx, err := NewTransaction([]solana.Instruction{ix}, bytes32(0xBB),
		solana.TransactionPayer(payer.Address()),
		solana.TransactionV1Config(solana.TransactionConfig{}.WithPriorityFee(5000).WithComputeUnitLimit(200_000)),
	)
	require.NoError(t, err)
	require.NoError(t, tx.Sign(payer, cosigner))
	assert.Equal(t, raw, mustMarshal(t, tx))

	decoded, err := TransactionFromBytes(raw)
	require.NoError(t, err)
	require.NoError(t, decoded.VerifySignatures())
	require.NoError(t, decoded.Message.Sanitize())
	for n := range raw {
		_, err := TransactionFromBytes(raw[:n])
		require.Error(t, err, "prefix of %d/%d bytes must fail", n, len(raw))
	}
}

// The shape of the messages in anza-xyz/kit 66fa2db5 transaction-codec-v2-test.ts:
// every account signs and there are no instructions.
func TestTransaction_AllKeysSign(t *testing.T) {
	payer, cosigner := mldsaSigner(t, 9), ed25519Signer(3)
	tx := &Transaction{Signatures: make([]TypedSignature, 2)}
	tx.Message.Header.NumRequiredSignatures = 2
	tx.Message.AccountKeys = solana.PublicKeySlice{payer.Address(), cosigner.Address()}
	require.NoError(t, tx.Sign(payer, cosigner))

	decoded, err := TransactionFromBytes(mustMarshal(t, tx))
	require.NoError(t, err)
	assert.Equal(t, tx.Signatures, decoded.Signatures)
	require.NoError(t, decoded.VerifySignatures())
}

func TestNewTransaction_ForcesVersion(t *testing.T) {
	ix := solana.NewInstruction(bytes32(3), solana.AccountMetaSlice{
		solana.Meta(bytes32(1)).WRITE().SIGNER(),
		solana.Meta(bytes32(2)).WRITE(),
	}, []byte{1, 2, 3})
	opts := append(make([]solana.TransactionOption, 0, 4),
		solana.TransactionPayer(bytes32(1)),
		solana.TransactionV1Config(solana.TransactionConfig{}.WithComputeUnitLimit(10_000)),
		solana.TransactionMessageVersion(solana.MessageVersionV0),
	)
	tx, err := NewTransaction([]solana.Instruction{ix}, bytes32(4), opts...)
	require.NoError(t, err)
	assert.Equal(t, solana.MessageVersionV1, tx.Message.GetVersion())
	assert.Nil(t, opts[:4][3], "the array of the caller")
	assert.Equal(t, vectorMessage+strings.Repeat("00", 1+64), hex.EncodeToString(mustMarshal(t, tx)), "unsigned")

	id, err := tx.ID()
	require.NoError(t, err)
	assert.Equal(t, vectorID, id.String())
	signature := id.Signature()
	assert.Equal(t, vectorID+strings.Repeat("ff", 32), hex.EncodeToString(signature[:]))
}

func TestNewTransaction_RejectsComputeBudget(t *testing.T) {
	ix := solana.NewInstruction(solana.ComputeBudget, nil, []byte{2, 0, 0, 0, 0})
	_, err := NewTransaction([]solana.Instruction{ix}, bytes32(4),
		solana.TransactionPayer(bytes32(1)), solana.TransactionMessageVersion(solana.MessageVersionLegacy))
	require.ErrorContains(t, err, "ComputeBudget")
}

// Port of `rejects_corrupted_truncated_unknown_and_trailing_wire_bytes` of
// anza-xyz/solana-sdk 276d032a (PR 1137) transaction/tests/v2.rs, the cases that
// do not decode, of the last case of `noncanonical_readonly_ml_dsa_signer` there,
// and of anza-xyz/kit 66fa2db5 transaction-codec-v2-test.ts, the cases where
// decoding throws.
func TestTransactionFromBytes_RejectsMalformed(t *testing.T) {
	_, wire, messageLen := signedMixedTx(t)
	with := func(index int, value byte) []byte {
		out := slices.Clone(wire)
		out[index] = value
		return out
	}
	const notV2, payerEntry, cosignerEntry = "must be 0x82", "signature 0: ", "signature 1: "
	cases := []struct {
		name    string
		wire    []byte
		wantErr string
		wantIs  error
	}{
		{"empty", nil, notV2, nil},
		{"v1", with(0, 0x81), notV2, nil},
		{"unknown_version", with(0, 0xff), notV2, nil},
		{"unknown_scheme_payer", with(messageLen, 0xff), payerEntry, ErrUnsupportedSignatureScheme},
		{"unknown_scheme_cosigner", with(messageLen+mldsaEntryLen, 0xff), cosignerEntry, ErrUnsupportedSignatureScheme},
		{"mldsa_as_ed25519", with(messageLen, 0), cosignerEntry, ErrUnsupportedSignatureScheme},
		{"no_required_signatures", with(1, 0)[:messageLen], "0 required signatures for 3 account keys", nil},
		{"more_signatures_than_keys", append(with(1, 4), make([]byte, 2*65)...), "4 required signatures for 3 account keys", nil},
		{"cut_version", wire[:1], "unable to decode the message", nil},
		{"cut_message", wire[:messageLen-1], "unable to decode the message", nil},
		{"cut_signatures", wire[:messageLen], payerEntry, nil},
		{"cut_bump", wire[:messageLen+1], payerEntry, nil},
		{"cut_mldsa_signature", wire[:messageLen+2+1312], payerEntry, nil},
		{"cut_mldsa_last_byte", wire[:messageLen+mldsaEntryLen-1], payerEntry, nil},
		{"cut_ed25519_last_byte", wire[:len(wire)-1], cosignerEntry, nil},
		{"trailing_byte", append(slices.Clone(wire), 0), "1 trailing bytes", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := TransactionFromBytes(tc.wire)
			require.ErrorContains(t, err, tc.wantErr)
			if tc.wantIs != nil {
				require.ErrorIs(t, err, tc.wantIs)
			}
		})
	}
}

// Port of the same Rust test, the cases that decode and do not verify.
func TestVerifySignatures_RejectsCorruption(t *testing.T) {
	tx, wire, messageLen := signedMixedTx(t)
	payer, cosigner := tx.Message.AccountKeys[0], tx.Message.AccountKeys[1]
	cases := []struct {
		name   string
		index  int
		signer solana.PublicKey
	}{
		{"message", messageLen - 1, payer},
		{"bump", messageLen + 1, payer},
		{"public_key", messageLen + 2, payer},
		{"mldsa_signature", messageLen + 2 + 1312, payer},
		{"ed25519_signature", len(wire) - 1, cosigner},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			corrupt := slices.Clone(wire)
			corrupt[tc.index] ^= 1
			decoded, err := TransactionFromBytes(corrupt)
			require.NoError(t, err)
			require.EqualError(t, decoded.VerifySignatures(), "invalid signature by "+tc.signer.String())
		})
	}
}

// Port of anza-xyz/kit 66fa2db5 transaction-codec-v2-test.ts, the cases where
// encoding throws, and of blueshift-gg/solana-sdk 68650ae7
// typed-signature/src/lib.rs `constructors_check_lengths`.
func TestTransaction_RejectsMalformedSignature(t *testing.T) {
	const mldsa44 = SignatureSchemeMLDSA44
	cases := []struct {
		name    string
		sig     TypedSignature
		wantErr string
	}{
		{"unsupported_scheme", TypedSignature{Scheme: 5, Signature: make([]byte, 64)}, "unsupported signature scheme: 5"},
		{"zero_value", TypedSignature{}, "got 0 and 0"},
		{"ed25519_63_bytes", TypedSignature{Signature: make([]byte, 63)}, "got 0 and 63"},
		{"ed25519_public_key", TypedSignature{PublicKey: make([]byte, 32), Signature: make([]byte, 64)}, "got 32 and 64"},
		{"ed25519_bump", TypedSignature{Bump: 254, Signature: make([]byte, 64)}, "no bump, got 254"},
		{"mldsa_64_bytes", TypedSignature{Scheme: mldsa44, Signature: make([]byte, 64)}, "got 0 and 64"},
		{"mldsa_short_public_key", TypedSignature{Scheme: mldsa44, PublicKey: make([]byte, 1311), Signature: make([]byte, 2420)}, "got 1311 and 2420"},
		{"mldsa_short_signature", TypedSignature{Scheme: mldsa44, PublicKey: make([]byte, 1312), Signature: make([]byte, 2419)}, "got 1312 and 2419"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tx, _, _ := signedMixedTx(t)
			tx.Signatures[1] = tc.sig
			_, err := tx.MarshalBinary()
			require.ErrorContains(t, err, tc.wantErr)
			require.ErrorContains(t, tx.VerifySignatures(), tc.wantErr)
		})
	}
}

func TestTransaction_RejectsSignatureCount(t *testing.T) {
	cases := []struct {
		name          string
		numRequired   uint8
		numSignatures int
	}{
		{"none_required", 0, 0},
		{"none", 2, 0},
		{"missing", 2, 1},
		{"extra", 2, 3},
		{"more_than_keys", 4, 4},
		{"clamped_to_keys", 4, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tx, payer, _ := unsignedMixedTx(t)
			tx.Message.Header.NumRequiredSignatures = tc.numRequired
			tx.Signatures = slices.Repeat(tx.Signatures[:1], tc.numSignatures)
			wantErr := fmt.Sprintf("invalid signature count: header requires %d, got %d signatures and 3 account keys", tc.numRequired, tc.numSignatures)
			_, err := tx.MarshalBinary()
			require.EqualError(t, err, wantErr)
			require.EqualError(t, tx.VerifySignatures(), wantErr)
			require.EqualError(t, tx.Sign(payer), wantErr)
		})
	}
}

func TestTransaction_ReturnsMessageError(t *testing.T) {
	tx, payer, _ := unsignedMixedTx(t)
	tx.Message.AddressTableLookups = make(solana.MessageAddressTableLookupSlice, 1)
	_, marshalErr := tx.MarshalBinary()
	_, idErr := tx.ID()
	for _, err := range []error{marshalErr, idErr, tx.VerifySignatures(), tx.Sign(payer)} {
		require.ErrorContains(t, err, "address table lookups")
	}
}

// Port of blueshift-gg/solana-sdk 68650ae7 transaction/src/versioned/mod.rs
// `partial_sign_typed_mixes_schemes_across_calls` and of
// solana-foundation/solana-web3.js a4822805 transaction-v2-test.ts "is completed
// by a co-signer of the parsed transaction" and "is completed by an ML-DSA-44
// signer of the parsed transaction".
func TestSign_MixesSchemes(t *testing.T) {
	_, want, _ := signedMixedTx(t)
	_, payer, cosigner := unsignedMixedTx(t)
	for name, signers := range map[string][]Signer{
		"payer_first":    {payer, cosigner},
		"cosigner_first": {cosigner, payer},
	} {
		t.Run(name, func(t *testing.T) {
			tx, _, _ := unsignedMixedTx(t)
			require.NoError(t, tx.Sign(signers...))
			assert.Equal(t, want, mustMarshal(t, tx), "one call")

			tx, _, _ = unsignedMixedTx(t)
			for _, signer := range signers {
				require.Error(t, tx.VerifySignatures())
				require.NoError(t, tx.Sign(signer))
				var err error
				tx, err = TransactionFromBytes(mustMarshal(t, tx))
				require.NoError(t, err)
			}
			assert.Equal(t, want, mustMarshal(t, tx), "parsed after each call")
		})
	}
}

type failingSigner struct{ Signer }

var errSigner = errors.New("signer is offline")

func (failingSigner) Sign([]byte) (TypedSignature, error) {
	return TypedSignature{}, errSigner
}

// Port of `partial_signing_and_error_rollback` of anza-xyz/solana-sdk 276d032a
// (PR 1137) transaction/tests/v2.rs.
func TestSign_FailureChangesNothing(t *testing.T) {
	tx, payer, cosigner := unsignedMixedTx(t)
	stranger := ed25519Signer(7)
	tx.Message.AccountKeys[2] = stranger.Address() // an account that does not sign
	before := mustMarshal(t, tx)

	require.EqualError(t, tx.Sign(payer, stranger), stranger.Address().String()+" is not a required signer")
	assert.Equal(t, before, mustMarshal(t, tx))

	err := tx.Sign(payer, failingSigner{cosigner})
	require.ErrorIs(t, err, errSigner)
	require.ErrorContains(t, err, cosigner.Address().String())
	assert.Equal(t, before, mustMarshal(t, tx))
}

// Port of blueshift-gg/solana-sdk 68650ae7 transaction/src/versioned/mod.rs
// `v1_and_v2_signatures_are_not_interchangeable`.
func TestSign_NotValidForV1(t *testing.T) {
	tx, wire, messageLen := signedMixedTx(t)
	v1, err := tx.Message.MarshalBinary()
	require.NoError(t, err)
	for i, sig := range tx.Signatures {
		signer := tx.Message.AccountKeys[i]
		assert.True(t, sig.verify(signer, wire[:messageLen]))
		assert.False(t, sig.verify(signer, v1))
	}
}

type rpcRequest struct {
	Method string
	Params []any
}

// rpcClient returns a client of a server that sends the response. The server
// writes the request that it gets to the returned one.
func rpcClient(t *testing.T, response string) (*rpc.Client, *rpcRequest) {
	t.Helper()
	request := new(rpcRequest)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.NoError(t, json.NewDecoder(r.Body).Decode(request))
		_, err := io.WriteString(w, `{"jsonrpc":"2.0","id":1,`+response+`}`)
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)
	return rpc.New(server.URL), request
}

func TestSendTransaction(t *testing.T) {
	tx, wire, _ := signedMixedTx(t)
	wantID, err := tx.ID()
	require.NoError(t, err)
	cases := []struct {
		name     string
		response string
		wantErr  string
	}{
		{"hex_reply", fmt.Sprintf(`"result":%q`, wantID), ""},
		{"rpc_error", `"error":{"code":-32005,"message":"Node is behind"}`, "Node is behind"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, request := rpcClient(t, tc.response)
			id, err := SendTransaction(context.Background(), client, tx,
				rpc.TransactionOpts{Encoding: solana.EncodingBase58, SkipPreflight: true})
			if tc.wantErr == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tc.wantErr)
			}
			assert.Equal(t, wantID, id)
			assert.Equal(t, "sendTransaction", request.Method)
			assert.Equal(t, []any{
				base64.StdEncoding.EncodeToString(wire),
				map[string]any{"encoding": "base64", "skipPreflight": true},
			}, request.Params)
		})
	}
}

func TestSendTransaction_RejectsMalformed(t *testing.T) {
	client, request := rpcClient(t, `"result":null`)
	tx, _, _ := signedMixedTx(t)
	tx.Signatures = nil
	id, err := SendTransaction(context.Background(), client, tx, rpc.TransactionOpts{})
	require.ErrorContains(t, err, "unable to encode the transaction")
	assert.Zero(t, id)
	assert.Empty(t, request.Method, "nothing is sent")
}

// From anza-xyz/agave-block-production 6f54b247 (PR 131) rpc/src/rpc.rs
// `test_rpc_v2_transaction`, the base64 encoding.
func TestTransactionFromBytes_GetTransaction(t *testing.T) {
	want, wire, _ := signedMixedTx(t)
	id, err := want.ID()
	require.NoError(t, err)
	client, request := rpcClient(t, fmt.Sprintf(`"result":{"slot":7,"transaction":[%q,"base64"],"version":2}`,
		base64.StdEncoding.EncodeToString(wire)))

	out, err := client.GetTransaction(context.Background(), id.Signature(), &rpc.GetTransactionOpts{
		Encoding:                       solana.EncodingBase64,
		MaxSupportedTransactionVersion: rpc.NewTransactionVersion(2),
	})
	require.NoError(t, err)
	assert.Equal(t, id.Signature().String(), request.Params[0])
	tx, err := TransactionFromBytes(out.Transaction.GetBinary())
	require.NoError(t, err)
	assert.Equal(t, want, tx)
}

func FuzzTransactionFromBytes(f *testing.F) {
	_, mixed, _ := signedMixedTx(f)
	f.Add(mixed)
	f.Add(mustHex(f, goldenTx))
	f.Fuzz(func(t *testing.T, data []byte) {
		tx, err := TransactionFromBytes(data)
		if err != nil {
			return
		}
		_ = tx.VerifySignatures()
		_, err = tx.ID()
		require.NoError(t, err)
		assert.Equal(t, data, mustMarshal(t, tx))
	})
}
