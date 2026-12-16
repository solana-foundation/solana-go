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

package ws

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gagliardetto/solana-go"
)

// TestVoteSubscribe_DecodesSignature sends one voteNotification through the
// mock server and checks that every field of the result is decoded. The
// transaction signature used to be dropped on the way in.
func TestVoteSubscribe_DecodesSignature(t *testing.T) {
	const (
		voteHash      = "4wBqpZM9xaSheZzJSMawUKKwhdpChKbZ5eu5ky4Vigw"
		voteSignature = "2Ana1pUpv2ZbMVkwF5FXapYeBEjdxDatLn7nvJkhgTSXbs59SyZSx866bXirPgj8QQVB57uxHJBG1YFvkRbFj4T"
		votePubkey    = "D8nKyjNgbSJAbuA15Kc4haUkXe4748MsVnojmnQQAVf6"
		subID         = 241
	)

	m := newMockWSServer(t)
	defer m.stop()

	c := connectClient(t, m)
	defer c.Close()

	sub, err := c.VoteSubscribe()
	require.NoError(t, err)
	defer sub.Unsubscribe()

	m.waitForSubscriptionAndRespond(t, subID)
	m.send(t, fmt.Sprintf(
		`{"jsonrpc":"2.0","method":"voteNotification","params":{"subscription":%d,"result":{"hash":%q,"slots":[123456789,123456790,123456791],"timestamp":1700000000,"signature":%q,"votePubkey":%q}}}`,
		subID, voteHash, voteSignature, votePubkey,
	))

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	got, err := sub.Recv(ctx)
	require.NoError(t, err)

	require.Equal(t, solana.MustHashFromBase58(voteHash), got.Hash)
	require.Equal(t, []uint64{123456789, 123456790, 123456791}, got.Slots)
	require.NotNil(t, got.Timestamp)
	require.Equal(t, solana.UnixTimeSeconds(1700000000), *got.Timestamp)
	require.Equal(t, solana.MustSignatureFromBase58(voteSignature), got.Signature)
	require.Equal(t, solana.MustPublicKeyFromBase58(votePubkey), got.VotePubkey)
}
