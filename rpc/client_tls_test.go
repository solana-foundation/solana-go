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
	"crypto/tls"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The public mainnet RPC answers the Go 1.26+ default ClientHello with 403
// (issue #543), so the default client must offer the pre-Go 1.26 groups.
func TestClient_DefaultTLSGroups(t *testing.T) {
	groups := make(chan []tls.CurveID, 1)
	server := httptest.NewUnstartedServer(http.NotFoundHandler())
	server.TLS = &tls.Config{GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
		select {
		case groups <- hello.SupportedCurves:
		default:
		}
		return nil, nil
	}}
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.StartTLS()
	defer server.Close()

	// The client rejects the test certificate, so the call fails after the ClientHello.
	_, _ = New(server.URL).GetBlockHeight(t.Context(), CommitmentConfirmed)

	select {
	case got := <-groups:
		assert.ElementsMatch(t, []tls.CurveID{
			tls.X25519MLKEM768, tls.X25519, tls.CurveP256, tls.CurveP384, tls.CurveP521,
		}, got)
	case <-time.After(5 * time.Second):
		require.FailNow(t, "no ClientHello recorded")
	}
}
