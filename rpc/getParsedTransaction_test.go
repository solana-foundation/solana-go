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
	"testing"

	bin "github.com/gagliardetto/binary"
	"github.com/gagliardetto/solana-go"
	stdjson "github.com/goccy/go-json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const parsedTransactionResponse = `{
	"slot": 83311386,
	"blockTime": 1624821990,
	"version": 0,
	"transaction": {
		"signatures": [
			"QPzWhnwHnCwk3nj1zVCcjz1VP7EcAKouPg9Joietje3GnQTVQ5XyWxyPC3zHby8K5ahSn9SbQupauDbVRvv5DuL",
			"KBVcTWwgEhVzwywtunhAXRKjXYYEdPcSCpuEkg484tiE3dFGzHDu9LKKH23uBMdfYt3JCPHeaVeDTZWecboyTrd"
		],
		"message": {
			"accountKeys": [
				{"pubkey": "2ZZkgKcBfp4tW8qCLj2yjxRYh9CuvEVJWb6e2KKS91Mj", "signer": true, "writable": true},
				{"pubkey": "53R9tmVrTQwJAgaUCWEA7SiVf7eWAbaQarZ159ixt2D9", "signer": false, "writable": true}
			],
			"recentBlockhash": "6o9C27iJ5rPi7wEpvQu1cFbB1WnRudtsPnbY8GvFWrgR",
			"instructions": [
				{
					"program": "system",
					"programId": "11111111111111111111111111111111",
					"parsed": {"type": "transfer", "info": {"lamports": 18446744073709551615}},
					"stackHeight": 1
				},
				{
					"program": "spl-memo",
					"programId": "MemoSq4gqABAXKb96qnH8TysNcWxMyWCqXgDLGmfcHr",
					"parsed": "hello",
					"stackHeight": 1
				},
				{
					"programId": "Vote111111111111111111111111111111111111111",
					"accounts": ["53R9tmVrTQwJAgaUCWEA7SiVf7eWAbaQarZ159ixt2D9"],
					"data": "3yZe7d",
					"stackHeight": 2
				}
			]
		}
	},
	"meta": {
		"err": {"InstructionError": [2, {"Custom": 6001}]},
		"fee": 10000,
		"preBalances": [199247215749, 90459349430703],
		"postBalances": [199247205749, 90459349430704],
		"innerInstructions": [
			{
				"index": 1,
				"instructions": [
					{
						"program": "system",
						"programId": "11111111111111111111111111111111",
						"parsed": {"type": "transfer", "info": {"lamports": 100}},
						"stackHeight": 2
					}
				]
			}
		],
		"preTokenBalances": [],
		"postTokenBalances": [
			{
				"accountIndex": 1,
				"mint": "E942z7FnS7GpswTvF5Vggvo7cMTbvZojjLbFgsrDVff1",
				"uiTokenAmount": {"amount": "25", "decimals": 1, "uiAmount": 2.5, "uiAmountString": "2.5"}
			}
		],
		"logMessages": ["Program 11111111111111111111111111111111 invoke [1]"],
		"status": {"Err": {"InstructionError": [2, {"Custom": 6001}]}},
		"rewards": [],
		"loadedAddresses": {
			"readonly": ["SysvarC1ock11111111111111111111111111111111"],
			"writable": ["SysvarS1otHashes111111111111111111111111111"]
		},
		"returnData": {"programId": "11111111111111111111111111111111", "data": ["KgA=", "base64"]},
		"computeUnitsConsumed": 450,
		"costUnits": 1782
	}
}`

func fetchParsedTransaction(t *testing.T) *GetParsedTransactionResult {
	t.Helper()
	server, closer := mockJSONRPC(t, stdjson.RawMessage(wrapIntoRPC(parsedTransactionResponse)))
	t.Cleanup(closer)
	out, err := New(server.URL).GetParsedTransaction(context.Background(), solana.Signature{1}, nil)
	require.NoError(t, err)
	return out
}

func TestGetParsedTransactionResult_BinRoundTrip(t *testing.T) {
	want := fetchParsedTransaction(t)
	require.NotNil(t, want.Transaction)
	require.NotNil(t, want.Meta)

	var buf bytes.Buffer
	require.NoError(t, want.MarshalWithEncoder(bin.NewBinEncoder(&buf)))

	decoder := bin.NewBinDecoder(buf.Bytes())
	var got GetParsedTransactionResult
	require.NoError(t, got.UnmarshalWithDecoder(decoder))
	assert.Equal(t, *want, got)
	assert.Zero(t, decoder.Remaining())
}

func TestGetParsedTransactionResult_BorshRoundTrip(t *testing.T) {
	want := fetchParsedTransaction(t)

	var buf bytes.Buffer
	require.NoError(t, want.MarshalWithEncoder(bin.NewBorshEncoder(&buf)))

	decoder := bin.NewBorshDecoder(buf.Bytes())
	var got GetParsedTransactionResult
	require.NoError(t, got.UnmarshalWithDecoder(decoder))
	assert.Equal(t, *want, got)
	assert.Zero(t, decoder.Remaining())
}

func TestGetParsedTransactionResult_BinRoundTrip_NilFields(t *testing.T) {
	want := GetParsedTransactionResult{Slot: 7, Version: LegacyTransactionVersion}

	var buf bytes.Buffer
	require.NoError(t, want.MarshalWithEncoder(bin.NewBinEncoder(&buf)))

	decoder := bin.NewBinDecoder(buf.Bytes())
	var got GetParsedTransactionResult
	require.NoError(t, got.UnmarshalWithDecoder(decoder))
	assert.Equal(t, want, got)
	assert.Zero(t, decoder.Remaining())
}

func TestGetParsedTransactionResult_BinRoundTrip_EmptyMemo(t *testing.T) {
	var want GetParsedTransactionResult
	require.NoError(t, json.Unmarshal([]byte(`{
		"slot": 7,
		"version": "legacy",
		"transaction": {
			"signatures": [],
			"message": {
				"accountKeys": [],
				"recentBlockhash": "6o9C27iJ5rPi7wEpvQu1cFbB1WnRudtsPnbY8GvFWrgR",
				"instructions": [
					{
						"program": "spl-memo",
						"programId": "MemoSq4gqABAXKb96qnH8TysNcWxMyWCqXgDLGmfcHr",
						"parsed": ""
					}
				]
			}
		}
	}`), &want))
	require.NotNil(t, want.Transaction.Message.Instructions[0].Parsed)

	var buf bytes.Buffer
	require.NoError(t, want.MarshalWithEncoder(bin.NewBinEncoder(&buf)))

	var got GetParsedTransactionResult
	require.NoError(t, got.UnmarshalWithDecoder(bin.NewBinDecoder(buf.Bytes())))
	assert.Equal(t, want, got)
}
