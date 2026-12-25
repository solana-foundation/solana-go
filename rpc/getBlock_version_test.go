// Copyright 2021 github.com/gagliardetto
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
	"context"
	"testing"

	stdjson "github.com/goccy/go-json"
	"github.com/stretchr/testify/require"
)

// Agave v4.5.2, transaction-status-client-types/src/lib.rs:
// EncodedTransactionWithStatusMeta includes an optional TransactionVersion,
// independent of the transaction encoding.
func TestGetParsedBlockPreservesTransactionVersions(t *testing.T) {
	// Minimal synthetic JSON-RPC fixture, using the upstream parsed transaction shape.
	// Distinct versions show that the decoder retains the field without guessing it.
	response := `{
		"parentSlot": 42,
		"transactions": [
			{"transaction":{"signatures":[],"message":{"accountKeys":[],"instructions":[],"recentBlockhash":"11111111111111111111111111111111"}},"meta":{"err":null,"fee":5000,"preBalances":[],"postBalances":[]},"version":"legacy"},
			{"transaction":{"signatures":[],"message":{"accountKeys":[],"instructions":[],"recentBlockhash":"11111111111111111111111111111111"}},"meta":{"err":null,"fee":5000,"preBalances":[],"postBalances":[]},"version":0},
			{"transaction":{"signatures":[],"message":{"accountKeys":[],"instructions":[],"recentBlockhash":"11111111111111111111111111111111"}},"meta":{"err":null,"fee":5000,"preBalances":[],"postBalances":[]},"version":1},
			{"transaction":{"signatures":[],"message":{"accountKeys":[],"instructions":[],"recentBlockhash":"11111111111111111111111111111111"}},"meta":{"err":null,"fee":5000,"preBalances":[],"postBalances":[]}}
		]
	}`
	server, closer := mockJSONRPC(t, stdjson.RawMessage(wrapIntoRPC(response)))
	defer closer()

	version := uint64(1)
	out, err := New(server.URL).GetParsedBlockWithOpts(context.Background(), 43, &GetBlockOpts{
		MaxSupportedTransactionVersion: &version,
	})
	require.NoError(t, err)
	require.Len(t, out.Transactions, 4)

	// Re-encode each transaction to check exactly which version was retained.
	// This test also compiles against the old type, which dropped the field.
	for i, want := range []string{`"legacy"`, "0", "1", ""} {
		wire, err := stdjson.Marshal(out.Transactions[i])
		require.NoError(t, err)
		var fields map[string]stdjson.RawMessage
		require.NoError(t, stdjson.Unmarshal(wire, &fields))
		require.Equal(t, want, string(fields["version"]), "transaction %d", i)
	}
}
