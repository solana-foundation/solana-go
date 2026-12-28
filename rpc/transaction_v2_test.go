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

package rpc

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"

	"github.com/gagliardetto/solana-go"
	stdjson "github.com/goccy/go-json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// From anza-xyz/agave-block-production 6f54b247 (PR 131) rpc/src/rpc.rs
// `test_rpc_v2_transaction`, the base64 encoding.
func TestClient_GetTransaction_V2Base64(t *testing.T) {
	payer := solana.NewWallet().PublicKey()
	ix := solana.NewInstruction(solana.NewWallet().PublicKey(), solana.AccountMetaSlice{solana.Meta(payer).WRITE().SIGNER()}, []byte{1, 2, 3})
	tx, err := solana.NewTransaction([]solana.Instruction{ix}, solana.Hash{4}, solana.TransactionMessageVersion(solana.MessageVersionV2))
	require.NoError(t, err)
	want := solana.TypedSignature{
		Scheme:    solana.SignatureSchemeMLDSA44,
		Bump:      254,
		PublicKey: bytes.Repeat([]byte{8}, 1312),
		Signature: bytes.Repeat([]byte{9}, 2420),
	}
	require.NoError(t, tx.SetTypedSignature(0, want))

	server, closer := mockJSONRPC(t, stdjson.RawMessage(wrapIntoRPC(
		fmt.Sprintf(`{"slot":7,"transaction":[%q,"base64"],"version":2}`, tx.MustToBase64()))))
	defer closer()
	out, err := New(server.URL).GetTransaction(context.Background(), solana.Signature{5}, nil)
	require.NoError(t, err)
	got, err := out.Transaction.GetTransaction()
	require.NoError(t, err)
	assert.Equal(t, solana.MessageVersionV2, got.Message.GetVersion())
	assert.Equal(t, []solana.TypedSignature{want}, got.TypedSignatures())
}

func TestClient_SendTransaction_V2ID(t *testing.T) {
	payer := solana.NewWallet().PrivateKey
	ix := solana.NewInstruction(solana.NewWallet().PublicKey(), nil, []byte{1, 2, 3})
	tx, err := solana.NewTransaction([]solana.Instruction{ix}, solana.Hash{4},
		solana.TransactionPayer(payer.PublicKey()), solana.TransactionMessageVersion(solana.MessageVersionV2))
	require.NoError(t, err)
	_, err = tx.Sign(func(solana.PublicKey) *solana.PrivateKey { return &payer })
	require.NoError(t, err)
	want, err := tx.LookupSignature()
	require.NoError(t, err)

	server, closer := mockJSONRPC(t, stdjson.RawMessage(wrapIntoRPC(fmt.Sprintf("%q", hex.EncodeToString(want[:32])))))
	defer closer()
	got, err := New(server.URL).SendTransaction(context.Background(), tx)
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestClient_GetTransaction_V2Null(t *testing.T) {
	server, closer := mockJSONRPC(t, stdjson.RawMessage(wrapIntoRPC(`{"transaction":null,"version":2}`)))
	defer closer()
	_, err := New(server.URL).GetTransaction(context.Background(), solana.Signature{5}, nil)
	require.NoError(t, err)
}

// The object signatures have the shape of anza-xyz/agave-block-production 6f54b247
// (PR 131) rpc/src/rpc.rs `test_rpc_v2_transaction`; edgenet sends base58 strings.
func TestJSONTransaction_Versions(t *testing.T) {
	base58Signature := fmt.Sprintf("%q", solana.SignatureFromBytes(bytes.Repeat([]byte{7}, 64)))
	objectSignatures := `{"scheme":"mlDsa44","signature":"` + strings.Repeat("09", 2420) + `","publicKey":"` + strings.Repeat("08", 1312) + `","bump":254},` +
		`{"scheme":"ed25519","signature":"` + strings.Repeat("07", 64) + `"}`
	const wantErr = "cannot decode a version 2 transaction from JSON, request it with the base64 encoding and full transaction details"

	cases := []struct {
		name          string
		version       int
		signatures    string
		wantErr       string
		wantClientErr string
	}{
		{"v1", 1, base58Signature, "", ""},
		{"v2_base58_signature", 2, base58Signature, wantErr, wantErr},
		// Client.GetTransaction fails on the signatures, before it checks the version.
		{"v2_object_signatures", 2, objectSignatures, wantErr, "a v2 transaction needs the base64 encoding"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := fmt.Sprintf(`{"slot":7,"transaction":{"signatures":[%s],"message":{`+
				`"header":{"numRequiredSignatures":1,"numReadonlySignedAccounts":0,"numReadonlyUnsignedAccounts":0},`+
				`"accountKeys":["AKnL4NNf3DGWZJS6cPknBuEGnVsV4A4m5tgebLHaRSZ9"],"recentBlockhash":"US517G5965aydkZ46HS38QLi7UQiSojurfbQfKCELFx",`+
				`"instructions":[],"transactionConfig":{"computeUnitLimit":10000}}},"version":%d}`, tc.signatures, tc.version)
			check := func(tx *solana.Transaction, err error, wantErr string) {
				t.Helper()
				if wantErr != "" {
					require.ErrorContains(t, err, wantErr)
					return
				}
				require.NoError(t, err)
				assert.Equal(t, solana.MessageVersionV1, tx.Message.GetVersion())
			}

			var block TransactionWithMeta
			require.NoError(t, stdjson.Unmarshal([]byte(raw), &block))
			tx, err := block.GetTransaction()
			check(tx, err, tc.wantErr)
			tx, err = block.GetParsedTransaction()
			check(tx, err, tc.wantErr)

			server, closer := mockJSONRPC(t, stdjson.RawMessage(wrapIntoRPC(raw)))
			defer closer()
			out, err := New(server.URL).GetTransaction(context.Background(), solana.Signature{5}, nil)
			if err == nil {
				tx, err = out.Transaction.GetTransaction()
			}
			check(tx, err, tc.wantClientErr)
		})
	}
}
