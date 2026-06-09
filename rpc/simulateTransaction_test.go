// Copyright 2026 github.com/solana-foundation
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package rpc

import (
	"context"
	"testing"

	stdjson "github.com/goccy/go-json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/solana-foundation/solana-go/v2"
)

// TestClient_SimulateRawTransactionWithOpts_AccountsEncodingDefault pins
// that when the caller passes a SimulateTransactionAccountsOpts without
// setting Encoding explicitly, the SDK substitutes base64 on the wire.
//
// Regression test: previously the empty-string Encoding was forwarded as
// {"encoding":""} and the Solana validator rejected the call with
// `Invalid params: missing field encoding` instead of running the
// simulation.
func TestClient_SimulateRawTransactionWithOpts_AccountsEncodingDefault(t *testing.T) {
	responseBody := `{"context":{"slot":1},"value":{"err":null,"logs":[],"accounts":null}}`
	server, closer := mockJSONRPC(t, stdjson.RawMessage(wrapIntoRPC(responseBody)))
	defer closer()
	client := New(server.URL)

	address := solana.MustPublicKeyFromBase58("7xLk17EQQ5KLDLDe44wCmupJKJjTGd8hs3eSVVhCx932")
	_, err := client.SimulateRawTransactionWithOpts(
		context.Background(),
		[]byte("rawtx"),
		&SimulateTransactionOpts{
			Accounts: &SimulateTransactionAccountsOpts{
				// Encoding intentionally left zero-value.
				Addresses: []solana.PublicKey{address},
			},
		},
	)
	require.NoError(t, err)

	reqBody := server.RequestBody(t)
	params, ok := reqBody["params"].([]any)
	require.True(t, ok, "params must be a JSON array, got %T", reqBody["params"])
	require.Len(t, params, 2)
	cfg, ok := params[1].(map[string]any)
	require.True(t, ok, "config object expected, got %T", params[1])
	accounts, ok := cfg["accounts"].(map[string]any)
	require.True(t, ok, "accounts config expected, got %T", cfg["accounts"])
	assert.Equal(t, string(solana.EncodingBase64), accounts["encoding"], "empty Encoding must default to base64 on the wire")
}

// TestClient_SimulateRawTransactionWithOpts_AccountsEncodingExplicit pins
// that an explicit Encoding (e.g. jsonParsed) is preserved unchanged.
func TestClient_SimulateRawTransactionWithOpts_AccountsEncodingExplicit(t *testing.T) {
	responseBody := `{"context":{"slot":1},"value":{"err":null,"logs":[],"accounts":null}}`
	server, closer := mockJSONRPC(t, stdjson.RawMessage(wrapIntoRPC(responseBody)))
	defer closer()
	client := New(server.URL)

	address := solana.MustPublicKeyFromBase58("7xLk17EQQ5KLDLDe44wCmupJKJjTGd8hs3eSVVhCx932")
	_, err := client.SimulateRawTransactionWithOpts(
		context.Background(),
		[]byte("rawtx"),
		&SimulateTransactionOpts{
			Accounts: &SimulateTransactionAccountsOpts{
				Encoding:  solana.EncodingJSONParsed,
				Addresses: []solana.PublicKey{address},
			},
		},
	)
	require.NoError(t, err)

	reqBody := server.RequestBody(t)
	params, ok := reqBody["params"].([]any)
	require.True(t, ok, "params must be a JSON array, got %T", reqBody["params"])
	require.Len(t, params, 2)
	cfg, ok := params[1].(map[string]any)
	require.True(t, ok, "config object expected, got %T", params[1])
	accounts, ok := cfg["accounts"].(map[string]any)
	require.True(t, ok, "accounts config expected, got %T", cfg["accounts"])
	assert.Equal(t, string(solana.EncodingJSONParsed), accounts["encoding"], "explicit Encoding must be forwarded unchanged")
}

// The response of Agave for inner instructions in the jsonParsed form
// (UiInstruction::Parsed in transaction-status-client-types/src/lib.rs, v4.5.0):
// one partially decoded instruction and one parsed instruction.
const simulateParsedInnerResponse = `{"context":{"slot":1},"value":{"err":{"InstructionError":[0,{"Custom":6001}]},"logs":[],"accounts":null,"unitsConsumed":5000,"innerInstructions":[{"index":3,"instructions":[
	{"programId":"whirLbMiicVdio4qvUfM5KAg6Ct8VwpYzGff3uctyCc","accounts":["7xLk17EQQ5KLDLDe44wCmupJKJjTGd8hs3eSVVhCx932"],"data":"3Bxs4ThwQbE4vyj5","stackHeight":2},
	{"program":"spl-token","programId":"TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA","parsed":{"type":"transfer","info":{"amount":"42"}},"stackHeight":3}
]}]}}`

// TestClient_SimulateTransaction_ParsedInnerInstructions is a regression test:
// the parsed form used to be decoded into CompiledInstruction, which failed on
// the account addresses, or left the fields zero when every instruction was parsed.
func TestClient_SimulateTransaction_ParsedInnerInstructions(t *testing.T) {
	server, closer := mockJSONRPC(t, stdjson.RawMessage(wrapIntoRPC(simulateParsedInnerResponse)))
	defer closer()

	out, err := New(server.URL).SimulateRawTransactionWithOpts(
		context.Background(),
		[]byte("rawtx"),
		&SimulateTransactionOpts{
			InnerInstructions:         true,
			InnerInstructionsEncoding: solana.EncodingJSONParsed,
		},
	)
	require.NoError(t, err)

	params := server.RequestBody(t)["params"].([]any)
	assert.Equal(t, string(solana.EncodingJSONParsed), params[1].(map[string]any)["innerInstructionsEncoding"])

	check := func(t *testing.T, got *SimulateTransactionResult) {
		assert.Empty(t, got.InnerInstructions)
		require.Len(t, got.ParsedInnerInstructions, 1)
		group := got.ParsedInnerInstructions[0]
		assert.Equal(t, uint64(3), group.Index)
		require.Len(t, group.Instructions, 2)

		partial := group.Instructions[0]
		assert.Equal(t, solana.MustPublicKeyFromBase58("whirLbMiicVdio4qvUfM5KAg6Ct8VwpYzGff3uctyCc"), partial.ProgramId)
		assert.Equal(t, []solana.PublicKey{solana.MustPublicKeyFromBase58("7xLk17EQQ5KLDLDe44wCmupJKJjTGd8hs3eSVVhCx932")}, partial.Accounts)
		assert.Equal(t, "3Bxs4ThwQbE4vyj5", partial.Data.String())
		assert.Equal(t, int64(2), partial.StackHeight)

		parsed := group.Instructions[1]
		assert.Equal(t, "spl-token", parsed.Program)
		assert.Equal(t, solana.TokenProgramID, parsed.ProgramId)
		require.NotNil(t, parsed.Parsed)
		assert.Equal(t, "transfer", parsed.Parsed.asInstructionInfo.InstructionType)
		assert.Equal(t, "42", parsed.Parsed.asInstructionInfo.Info["amount"])
	}
	check(t, out.Value)

	// The other fields decode as they did without the custom UnmarshalJSON.
	assert.Equal(t, uint64(5000), *out.Value.UnitsConsumed)
	assert.Equal(t, map[string]any{"InstructionError": []any{float64(0), map[string]any{"Custom": float64(6001)}}}, out.Value.Err)

	// A result that is marshaled again keeps the parsed instructions.
	data, err := stdjson.Marshal(out.Value)
	require.NoError(t, err)
	var again SimulateTransactionResult
	require.NoError(t, stdjson.Unmarshal(data, &again))
	check(t, &again)
}
