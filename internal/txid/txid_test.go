package txid

import (
	"bytes"
	"encoding/hex"
	"strings"
	"testing"

	bin "github.com/gagliardetto/binary"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gagliardetto/solana-go"
)

// Vectors of blueshift-gg/solana-sdk 68650ae7 message/src/versions/mod.rs
// `test_txid_message_vectors`.
const (
	legacyMessage = "010001030101010101010101010101010101010101010101010101010101010101010101020202020202020202020202020202020202020202020202020202020202020203030303030303030303030303030303030303030303030303030303030303030404040404040404040404040404040404040404040404040404040404040404010202000103010203"
	v0Message     = "8001000102010101010101010101010101010101010101010101010101010101010101010103030303030303030303030303030303030303030303030303030303030303030404040404040404040404040404040404040404040404040404040404040404010102000203010203010505050505050505050505050505050505050505050505050505050505050505010000"
	v1Message     = "81010001040000000404040404040404040404040404040404040404040404040404040404040404010301010101010101010101010101010101010101010101010101010101010101010202020202020202020202020202020202020202020202020202020202020202030303030303030303030303030303030303030303030303030303030303030310270000020203000001010203"
	v2Message     = "82010001040000000404040404040404040404040404040404040404040404040404040404040404010301010101010101010101010101010101010101010101010101010101010101010202020202020202020202020202020202020202020202020202020202020202030303030303030303030303030303030303030303030303030303030303030310270000020203000001010203"
	v2ID          = "d5fbdabcd1c7d623af43ddc21cf404e3e3ea62459c2520de5448ae318e5dac9f"
)

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	out, err := hex.DecodeString(s)
	require.NoError(t, err)
	return out
}

func TestMessageID(t *testing.T) {
	for _, tc := range []struct{ name, message, id string }{
		{"legacy", legacyMessage, "d2054d557329effb32b86bc7af058c28cc68d6df34207cbedda68b0d8e1f3242"},
		{"v0", v0Message, "38ea2be94560b54d24513cbf14f117420119067ee5406e4eb0557d1682e4ac74"},
		{"v1", v1Message, "63705e472420737f6eb598de74931caeb5d812981e798d593831413262153d96"},
		{"v2", v2Message, v2ID},
		// `test_txid_raw_message_vectors` in the same file.
		{"empty", "", "794a539e81ca6392362871431c3db146c088f025db658ed4d7047d6f7e4cf7b8"},
		{"bytes 0 to 99", "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f202122232425262728292a2b2c2d2e2f303132333435363738393a3b3c3d3e3f404142434445464748494a4b4c4d4e4f505152535455565758595a5b5c5d5e5f60616263", "a14de2f4dc05db618d1cbcb7e247ef9cfec109242c40446040913046ab7ce418"},
		// V2_MESSAGE_BYTES of anza-xyz/kit 66fa2db5
		// packages/transactions/src/__tests__/signatures-test.ts.
		{"kit v2", "820100010c00000002bf6b2c89f99cea06f82dcd853a190d13de86e61a6cf2c92bd576efafce15e9010324a12ff76a37120689bf781a4a3e42e77b903dfce24c7a548a5f0b4a7dfa202cf44873784402d706ef171cc45086b21330186d630e94c42e2428f0e34e01badb0000000000000000000000000000000000000000000000000000000000000000102700000000010002020c000001020000008096980000000000", "5e383dd9fc263b336ee30067bead1955379db7430ec85f495ec71fee9ba20b27"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id := messageID(mustHex(t, tc.message))
			assert.Equal(t, tc.id, hex.EncodeToString(id[:]))
		})
	}
}

func unsignedTx(t *testing.T, message string) *solana.Transaction {
	t.Helper()
	var tx solana.Transaction
	require.NoError(t, tx.Message.UnmarshalWithDecoder(bin.NewBinDecoder(mustHex(t, message))))
	return &tx
}

// The v2 cases follow `getSignatureFromTransaction` in anza-xyz/kit
// 66fa2db5 packages/transactions/src/__tests__/signatures-test.ts.
func TestSignature(t *testing.T) {
	first, second := solana.Signature(bytes.Repeat([]byte{9}, 64)), solana.Signature(bytes.Repeat([]byte{7}, 64))
	key := func(id string) solana.Signature {
		return solana.Signature(mustHex(t, id+strings.Repeat("ff", 32)))
	}
	var parsed solana.Signature
	require.NoError(t, parsed.UnmarshalText([]byte(v2ID)))
	require.Equal(t, key(v2ID), parsed)

	for _, tc := range []struct {
		name       string
		message    string
		signatures []solana.Signature
		typed      []solana.TypedSignature
		want       solana.Signature
	}{
		{name: "legacy", message: legacyMessage, signatures: []solana.Signature{first, second}, want: first},
		{name: "v0", message: v0Message, signatures: []solana.Signature{first, second}, want: first},
		{name: "v1", message: v1Message, signatures: []solana.Signature{first, second}, want: first},
		{name: "v1 without signatures", message: v1Message},
		{name: "v1 not signed by the fee payer", message: v1Message, signatures: []solana.Signature{{}, second}},
		{name: "v2", message: v2Message, typed: []solana.TypedSignature{{Signature: first[:]}}, want: key(v2ID)},
		{
			name:    "v2 with ML-DSA-44",
			message: v2Message,
			typed: []solana.TypedSignature{{
				Scheme: solana.SignatureSchemeMLDSA44, Bump: 254, PublicKey: bytes.Repeat([]byte{8}, 1312), Signature: bytes.Repeat([]byte{9}, 2420),
			}},
			want: key(v2ID),
		},
		{
			name:    "v2 with zero ML-DSA-44 signature",
			message: v2Message,
			typed: []solana.TypedSignature{{
				Scheme: solana.SignatureSchemeMLDSA44, Bump: 254, PublicKey: bytes.Repeat([]byte{8}, 1312), Signature: make([]byte, 2420),
			}},
			want: key(v2ID),
		},
		{name: "v2 without signatures", message: v2Message},
		{name: "v2 not signed by the fee payer", message: v2Message, typed: []solana.TypedSignature{{Signature: make([]byte, 64)}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tx := unsignedTx(t, tc.message)
			tx.Signatures = tc.signatures
			for i, sig := range tc.typed {
				require.NoError(t, tx.SetTypedSignature(i, sig))
			}

			got, err := Signature(tx)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestSignature_ReturnsEncodeError(t *testing.T) {
	tx := unsignedTx(t, v2Message)
	require.NoError(t, tx.SetTypedSignature(0, solana.TypedSignature{Signature: bytes.Repeat([]byte{9}, 64)}))
	tx.Message.AddressTableLookups = solana.MessageAddressTableLookupSlice{{}}

	_, err := Signature(tx)

	require.ErrorContains(t, err, "address table lookups")
}
