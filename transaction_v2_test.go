package solana

import (
	"encoding/hex"
	"slices"
	"strings"
	"testing"

	bin "github.com/gagliardetto/binary"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gagliardetto/solana-go/base58"
)

// Signer seeds [1;32] and [2;32].
const v2GoldenTx = "8202010107000000bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb01048a88e3dd7409" +
	"f195fd52db2d3cba5d72ca6709bf1d94121bf3748801b40f6f5c8139770ea87d175f56a35466c34c7ecccb8d8a91b4ee" +
	"37a25df60f5b8fc9b3940404040404040404040404040404040404040404040404040404040404040404101010101010" +
	"10101010101010101010101010101010101010101010101010108813000000000000400d030003030300000102010203" +
	"00a70803841f331a1e292e8f79d10c993dcbbe21e9d461beec218ef6414a9614c854b11e256451543544d09dabdd080f" +
	"135702a08d8e25c2abeca7fad9495b1100007ac46e82ea2c3f61473ffed21c35a71ff642be91b80779599f8ff74cf280" +
	"b407c8d177263370a49999ef11b14e76f71dcb2865c64314d4fa0be48f9fbb22ec03"

// Vectors of blueshift-gg/solana-sdk 68650ae7 message/src/versions/mod.rs
// `test_txid_message_vectors`.
const (
	legacyMessage = "010001030101010101010101010101010101010101010101010101010101010101010101020202020202020202020202020202020202020202020202020202020202020203030303030303030303030303030303030303030303030303030303030303030404040404040404040404040404040404040404040404040404040404040404010202000103010203"
	v0Message     = "8001000102010101010101010101010101010101010101010101010101010101010101010103030303030303030303030303030303030303030303030303030303030303030404040404040404040404040404040404040404040404040404040404040404010102000203010203010505050505050505050505050505050505050505050505050505050505050505010000"
	v1Message     = "81010001040000000404040404040404040404040404040404040404040404040404040404040404010301010101010101010101010101010101010101010101010101010101010101010202020202020202020202020202020202020202020202020202020202020202030303030303030303030303030303030303030303030303030303030303030310270000020203000001010203"
	v2Message     = "82010001040000000404040404040404040404040404040404040404040404040404040404040404010301010101010101010101010101010101010101010101010101010101010101010202020202020202020202020202020202020202020202020202020202020202030303030303030303030303030303030303030303030303030303030303030310270000020203000001010203"
	v2ID          = "d5fbdabcd1c7d623af43ddc21cf404e3e3ea62459c2520de5448ae318e5dac9f"
)

// Fixtures of anza-xyz/kit 66fa2db5 transaction-codec-v2-test.ts.
var (
	v2KitMLDSASigner   = MustPublicKeyFromBase58("7EqQdEULxWcraVx3mXKFjc84LhCkMGZCkRuDpvcMwJeK")
	v2KitEd25519Signer = MustPublicKeyFromBase58("H4RdPRWYk3pKw2CkNznxQK6J6herjgQke2pzFJW4GC6x")

	v2KitMLDSASignature = TypedSignature{
		Scheme:    SignatureSchemeMLDSA44,
		Bump:      254,
		PublicKey: bytesRepeat(8, 1312),
		Signature: bytesRepeat(9, 2420),
	}
	v2KitEd25519Signature = TypedSignature{Signature: bytesRepeat(7, 64)}

	v2KitMLDSAEntry   = slices.Concat([]byte{1, 254}, bytesRepeat(8, 1312), bytesRepeat(9, 2420))
	v2KitEd25519Entry = slices.Concat([]byte{0}, bytesRepeat(7, 64))
)

// v2KitMessage returns the bytes of a message without config and instructions.
func v2KitMessage(signers ...PublicKey) []byte {
	numSigners := byte(len(signers))
	blockhash := MustHashFromBase58("J4yED2jcMAHyQUg61DBmm4njmEydUr2WqrV9cdEcDDgL")
	out := append([]byte{0x82, numSigners, 0, 0, 0, 0, 0, 0}, blockhash[:]...)
	out = append(out, 0, numSigners)
	for _, signer := range signers {
		out = append(out, signer[:]...)
	}
	return out
}

func v2KitMixedTx() []byte {
	return slices.Concat(v2KitMessage(v2KitMLDSASigner, v2KitEd25519Signer), v2KitMLDSAEntry, v2KitEd25519Entry)
}

func v2UnsignedTx(t *testing.T, message []byte) *Transaction {
	t.Helper()
	var tx Transaction
	require.NoError(t, tx.Message.UnmarshalWithDecoder(bin.NewBinDecoder(message)))
	return &tx
}

func mustMarshalTx(t *testing.T, tx *Transaction) []byte {
	t.Helper()
	out, err := tx.MarshalBinary()
	require.NoError(t, err)
	return out
}

// Port of blueshift-gg/solana-sdk 68650ae7 message/src/versions/mod.rs
// `test_txid_message_vectors`.
func TestV2_ReferenceMessages(t *testing.T) {
	config := TransactionV1Config(TransactionConfig{}.WithComputeUnitLimit(10_000))
	payer, recipient := pubkeyRepeat(1), pubkeyRepeat(2)
	ix := NewInstruction(pubkeyRepeat(3), AccountMetaSlice{
		Meta(payer).WRITE().SIGNER(),
		Meta(recipient).WRITE(),
	}, []byte{1, 2, 3})

	cases := []struct {
		name string
		opts []TransactionOption
		hex  string
	}{
		{name: "legacy", hex: legacyMessage},
		{
			name: "v0",
			opts: []TransactionOption{TransactionAddressTables(map[PublicKey]PublicKeySlice{pubkeyRepeat(5): {recipient}})},
			hex:  v0Message,
		},
		{name: "v1", opts: []TransactionOption{config}, hex: v1Message},
		{
			name: "v2_config_last",
			opts: []TransactionOption{TransactionMessageVersion(MessageVersionV2), config},
			hex:  v2Message,
		},
		{
			name: "v2_config_first",
			opts: []TransactionOption{config, TransactionMessageVersion(MessageVersionV2)},
			hex:  v2Message,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := NewTransaction([]Instruction{ix}, hashRepeat(4), append(tc.opts, TransactionPayer(payer))...)
			require.NoError(t, err)
			got, err := tx.Message.MarshalBinary()
			require.NoError(t, err)
			assert.Equal(t, mustHex(t, tc.hex), got)
		})
	}
}

// Port of anza-xyz/kit 66fa2db5 message-test.ts "decodes a v2 transaction using
// the v1 message format" and "errors when decoding a transaction with an
// unsupported version".
func TestV2_DecodeMessage(t *testing.T) {
	raw := slices.Concat([]byte{130, 1, 0, 0, 4, 0, 0, 0}, bytesRepeat(10, 32), []byte{0, 1}, bytesRepeat(11, 32), []byte{64, 13, 3, 0})

	var msg Message
	require.NoError(t, msg.UnmarshalWithDecoder(bin.NewBinDecoder(raw)))
	assert.Equal(t, Message{
		version:           MessageVersionV2,
		Header:            MessageHeader{NumRequiredSignatures: 1},
		AccountKeys:       PublicKeySlice{MustPublicKeyFromBase58("k7FaK87WHGVXzkaoHb7CdVPgkKDQhZ29VLDeBVbDfYn")},
		RecentBlockhash:   MustHashFromBase58("gBxS1f6uyyGPuW5MzGBukidSb71jdsCb5fZaoSzULE5"),
		Instructions:      []CompiledInstruction{},
		TransactionConfig: TransactionConfig{}.WithComputeUnitLimit(200_000),
	}, msg)

	err := msg.UnmarshalWithDecoder(bin.NewBinDecoder([]byte{131, 0, 0, 0, 0}))
	require.ErrorContains(t, err, "unsupported message version: 3")
}

// Port of anza-xyz/kit 66fa2db5 transaction-codec-v2-test.ts, the cases that
// encode and decode.
func TestV2_SignatureCodec(t *testing.T) {
	cases := []struct {
		name       string
		signers    []PublicKey
		signatures []TypedSignature // nil: not signed
		entries    []byte
	}{
		{"ed25519", []PublicKey{v2KitEd25519Signer}, []TypedSignature{v2KitEd25519Signature}, v2KitEd25519Entry},
		{"missing", []PublicKey{v2KitEd25519Signer}, nil, make([]byte, 65)},
		{
			"mixed",
			[]PublicKey{v2KitMLDSASigner, v2KitEd25519Signer},
			[]TypedSignature{v2KitMLDSASignature, v2KitEd25519Signature},
			slices.Concat(v2KitMLDSAEntry, v2KitEd25519Entry),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			message := v2KitMessage(tc.signers...)
			wire := slices.Concat(message, tc.entries)

			tx := v2UnsignedTx(t, message)
			for i, sig := range tc.signatures {
				require.NoError(t, tx.SetTypedSignature(i, sig))
			}
			assert.Equal(t, wire, mustMarshalTx(t, tx))
			assert.Len(t, tx.TypedSignatures(), len(tc.signatures), "encoding adds no placeholders")

			decoded, err := TransactionFromBytes(wire)
			require.NoError(t, err)
			want := tc.signatures
			if want == nil {
				want = []TypedSignature{{Signature: make([]byte, 64)}}
			}
			assert.Equal(t, want, decoded.TypedSignatures())
			assert.Empty(t, decoded.Signatures)
			assert.Equal(t, wire, mustMarshalTx(t, decoded))
		})
	}
}

// Port of anza-xyz/kit 66fa2db5 transaction-codec-v2-test.ts, the cases where
// decoding throws, and of blueshift-gg/solana-sdk 68650ae7
// typed-signature/src/lib.rs `rejects_bad_prefixed_bytes` and
// transaction/src/versioned/mod.rs `deserialize_rejects_malformed_typed_signatures`.
func TestV2_DecodeRejectsMalformedSignatures(t *testing.T) {
	ed25519Message := v2KitMessage(v2KitEd25519Signer)
	mldsaMessage := v2KitMessage(v2KitMLDSASigner)
	mixedMessage := v2KitMessage(v2KitMLDSASigner, v2KitEd25519Signer)
	wrongScheme := v2KitMixedTx()
	wrongScheme[len(mixedMessage)] = 0
	tooFewKeys := slices.Clone(ed25519Message)
	tooFewKeys[1] = 2

	cases := []struct {
		name    string
		wire    []byte
		wantErr string
	}{
		{"unsupported_scheme", slices.Concat(ed25519Message, []byte{2}, make([]byte, 64)), "unsupported signature scheme: 2"},
		{"trailing_bytes", slices.Concat(ed25519Message, v2KitEd25519Entry, []byte{1, 2, 3}), "v2 transaction: 3 trailing bytes"},
		{"mldsa_2000_bytes", slices.Concat(mldsaMessage, v2KitMLDSAEntry[:2000]), "typed signature 0"},
		{"no_signatures", ed25519Message, "typed signature 0"},
		{"mldsa_one_byte_short", slices.Concat(mldsaMessage, bytesRepeat(1, 3733)), "typed signature 0"},
		{"ed25519_one_byte_short", slices.Concat(ed25519Message, make([]byte, 64)), "typed signature 0"},
		{"second_entry_short", slices.Concat(mixedMessage, make([]byte, 66)), "typed signature 1"},
		{"mldsa_entry_as_ed25519", wrongScheme, "unsupported signature scheme: 8"},
		{"more_signatures_than_keys", slices.Concat(tooFewKeys, make([]byte, 2*65)), "only 1 account keys"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := TransactionFromBytes(tc.wire)
			require.ErrorContains(t, err, tc.wantErr)
		})
	}

	_, err := TransactionFromBytes(cases[0].wire)
	require.ErrorIs(t, err, ErrUnsupportedSignatureScheme)
}

// Port of anza-xyz/kit 66fa2db5 transaction-codec-v2-test.ts, the cases where
// encoding throws, and of blueshift-gg/solana-sdk 68650ae7
// typed-signature/src/lib.rs `constructors_check_lengths` and
// transaction/src/versioned/mod.rs `typed_signers_require_v2` and
// `typed_signatures_are_rejected_in_legacy_and_v0`.
func TestV2_SetTypedSignatureRejects(t *testing.T) {
	const ed25519, mldsa = SignatureSchemeEd25519, SignatureSchemeMLDSA44
	cases := []struct {
		name    string
		version MessageVersion
		index   int
		sig     TypedSignature
		wantErr string
	}{
		{"unsupported_scheme", MessageVersionV2, 0, TypedSignature{Scheme: 5, Signature: make([]byte, 70)}, "unsupported signature scheme: 5"},
		{"mldsa_100_bytes", MessageVersionV2, 0, TypedSignature{Scheme: mldsa, Bump: 254, PublicKey: bytesRepeat(8, 98)}, "got 98 and 0"},
		{"ed25519_63_bytes", MessageVersionV2, 0, TypedSignature{Scheme: ed25519, Signature: make([]byte, 63)}, "got 0 and 63"},
		{"mldsa_64_bytes", MessageVersionV2, 0, TypedSignature{Scheme: mldsa, Signature: make([]byte, 64)}, "got 0 and 64"},
		{"mldsa_short_parts", MessageVersionV2, 0, TypedSignature{Scheme: mldsa, Bump: 1, PublicKey: make([]byte, 32), Signature: make([]byte, 64)}, "got 32 and 64"},
		{"mldsa_short_signature", MessageVersionV2, 0, TypedSignature{Scheme: mldsa, Bump: 1, PublicKey: make([]byte, 1312), Signature: make([]byte, 2419)}, "got 1312 and 2419"},
		{"ed25519_public_key", MessageVersionV2, 0, TypedSignature{Scheme: ed25519, PublicKey: make([]byte, 32), Signature: make([]byte, 64)}, "got 32 and 64"},
		{"ed25519_bump", MessageVersionV2, 0, TypedSignature{Scheme: ed25519, Bump: 254, Signature: make([]byte, 64)}, "no bump"},
		{"negative_index", MessageVersionV2, -1, v2KitEd25519Signature, "out of range"},
		{"index_past_signers", MessageVersionV2, 2, v2KitEd25519Signature, "out of range"},
		{"legacy", MessageVersionLegacy, 0, v2KitMLDSASignature, "require a v2 message"},
		{"v0", MessageVersionV0, 0, v2KitMLDSASignature, "require a v2 message"},
		{"v1", MessageVersionV1, 0, v2KitMLDSASignature, "require a v2 message"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tx := v2UnsignedTx(t, v2KitMessage(v2KitMLDSASigner, v2KitEd25519Signer, pubkeyRepeat(3)))
			tx.Message.Header.NumRequiredSignatures = 2
			tx.Message.version = tc.version
			err := tx.SetTypedSignature(tc.index, tc.sig)
			require.ErrorContains(t, err, tc.wantErr)
			assert.Empty(t, tx.typedSignatures)
		})
	}

	tx := v2UnsignedTx(t, v2KitMessage(v2KitEd25519Signer))
	require.ErrorIs(t, tx.SetTypedSignature(0, cases[0].sig), ErrUnsupportedSignatureScheme)
}

// Port of blueshift-gg/solana-sdk 68650ae7 typed-signature/src/lib.rs
// `signatures_mix_schemes`.
func TestV2_SetTypedSignatureReplacesScheme(t *testing.T) {
	message := v2KitMessage(v2KitMLDSASigner, v2KitEd25519Signer)
	ed25519 := TypedSignature{Signature: bytesRepeat(3, 64)}
	ed25519Entry := slices.Concat([]byte{0}, bytesRepeat(3, 64))
	mldsa := TypedSignature{Scheme: SignatureSchemeMLDSA44, Bump: 254, PublicKey: bytesRepeat(4, 1312), Signature: bytesRepeat(5, 2420)}
	mldsaEntry := slices.Concat([]byte{1, 254}, bytesRepeat(4, 1312), bytesRepeat(5, 2420))

	tx := v2UnsignedTx(t, message)
	require.NoError(t, tx.SetTypedSignature(0, mldsa))
	require.NoError(t, tx.SetTypedSignature(1, ed25519))
	before := *tx
	require.NoError(t, tx.SetTypedSignature(0, ed25519))

	assert.Equal(t, slices.Concat(message, mldsaEntry, ed25519Entry), mustMarshalTx(t, &before))
	assert.Equal(t, slices.Concat(message, ed25519Entry, ed25519Entry), mustMarshalTx(t, tx))
}

// Port of blueshift-gg/solana-sdk 68650ae7 transaction/src/versioned/mod.rs
// `partial_sign_typed_mixes_schemes_across_calls` and of
// solana-foundation/solana-web3.js a4822805 transaction-v2-test.ts "is completed
// by a co-signer of the parsed transaction" and "is completed by an ML-DSA-44
// signer of the parsed transaction".
func TestV2_PartialSignMixesSchemes(t *testing.T) {
	message := v2KitMessage(v2KitMLDSASigner, v1TestSigner2Key.PublicKey())
	signature, err := v1TestSigner2Key.Sign(message)
	require.NoError(t, err)
	want := []TypedSignature{v2KitMLDSASignature, {Signature: signature[:]}}

	payerSigns := func(t *testing.T, tx *Transaction) {
		require.NoError(t, tx.SetTypedSignature(0, v2KitMLDSASignature))
	}
	cosignerSigns := func(t *testing.T, tx *Transaction) {
		out, err := tx.PartialSign(v1TestSigner(t, v1TestSigner2Key))
		require.NoError(t, err)
		assert.Nil(t, out)
	}
	parse := func(t *testing.T, tx *Transaction) {
		decoded, err := TransactionFromBytes(mustMarshalTx(t, tx))
		require.NoError(t, err)
		*tx = *decoded
	}

	cases := []struct {
		name  string
		steps []func(*testing.T, *Transaction)
	}{
		{"cosigner_first", []func(*testing.T, *Transaction){cosignerSigns, payerSigns}},
		{"payer_first", []func(*testing.T, *Transaction){payerSigns, cosignerSigns}},
		{"cosigner_of_parsed", []func(*testing.T, *Transaction){payerSigns, parse, cosignerSigns}},
		{"payer_of_parsed", []func(*testing.T, *Transaction){cosignerSigns, parse, payerSigns}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tx := v2UnsignedTx(t, message)
			for _, step := range tc.steps {
				step(t, tx)
			}
			assert.Equal(t, want, tx.TypedSignatures())
			parse(t, tx)
			assert.Equal(t, want, tx.TypedSignatures())
		})
	}
}

func TestV2_FailedPartialSignChangesNothing(t *testing.T) {
	tx := v2UnsignedTx(t, v2KitMessage(v1TestPayerKey.PublicKey(), v1TestSigner2Key.PublicKey()))
	_, err := tx.PartialSign(func(key PublicKey) *PrivateKey {
		if key == v1TestPayerKey.PublicKey() {
			return &v1TestPayerKey
		}
		return &PrivateKey{}
	})
	require.ErrorContains(t, err, v1TestSigner2Key.PublicKey().String())
	assert.Empty(t, tx.TypedSignatures())
}

// Port of blueshift-gg/solana-sdk 68650ae7 transaction/src/versioned/mod.rs
// `v1_and_v2_signatures_are_not_interchangeable`.
func TestV2_SignaturesNotValidForV1(t *testing.T) {
	tx := v2UnsignedTx(t, v2KitMessage(v1TestPayerKey.PublicKey()))
	_, err := tx.Sign(v1TestSigner(t, v1TestPayerKey))
	require.NoError(t, err)
	require.NoError(t, tx.VerifySignatures())

	relabelled := Transaction{Message: tx.Message, Signatures: []Signature{SignatureFromBytes(tx.TypedSignatures()[0].Signature)}}
	_, err = relabelled.Message.SetVersion(MessageVersionV1)
	require.NoError(t, err)
	require.ErrorContains(t, relabelled.VerifySignatures(), "invalid signature")
}

// v2GoldenTx is from VersionedTransaction::try_new_typed of
// blueshift-gg/solana-sdk 68650ae7; NewTransaction and Sign must reproduce it.
func TestV2_GoldenTransactionFromRustSDK(t *testing.T) {
	raw := mustHex(t, v2GoldenTx)
	payer, cosigner := v1TestPayerKey.PublicKey(), v1TestSigner2Key.PublicKey()
	ix := NewInstruction(pubkeyRepeat(0x10), AccountMetaSlice{
		Meta(payer).WRITE().SIGNER(),
		Meta(cosigner).SIGNER(),
		Meta(pubkeyRepeat(0x04)).WRITE(),
	}, []byte{1, 2, 3})
	tx, err := NewTransaction([]Instruction{ix}, hashRepeat(0xBB),
		TransactionPayer(payer),
		TransactionMessageVersion(MessageVersionV2),
		TransactionV1Config(TransactionConfig{}.WithPriorityFee(5000).WithComputeUnitLimit(200_000)),
	)
	require.NoError(t, err)
	assert.True(t, IsSanitizeError(tx.Sanitize()), "not signed yet")
	_, err = tx.Sign(v1TestSigner(t, v1TestPayerKey, v1TestSigner2Key))
	require.NoError(t, err)
	assert.Equal(t, raw, mustMarshalTx(t, tx))

	decoded, err := TransactionFromBytes(raw)
	require.NoError(t, err)
	require.NoError(t, decoded.VerifySignatures())
	require.NoError(t, decoded.Sanitize())
	results, err := decoded.VerifyWithResults()
	require.NoError(t, err)
	assert.Equal(t, []bool{true, true}, results)

	for n := range raw {
		_, err := TransactionFromBytes(raw[:n])
		require.Error(t, err, "prefix of %d/%d bytes must fail", n, len(raw))
	}
}

// Port of solana-foundation/solana-web3.js a4822805 transaction-v2-test.ts "reads
// a copy of the input that later changes cannot affect", for the signatures only,
// and the same for TypedSignatures and SetTypedSignature.
func TestV2_OwnsItsBytes(t *testing.T) {
	for name, wire := range map[string][]byte{"golden": mustHex(t, v2GoldenTx), "mixed": v2KitMixedTx()} {
		t.Run(name, func(t *testing.T) {
			input := slices.Clone(wire)
			tx, err := TransactionFromBytes(input)
			require.NoError(t, err)
			decoded := tx.TypedSignatures()
			clear(input)
			assert.Equal(t, decoded, tx.TypedSignatures(), "decoded input")
			copy(input, wire) // instruction data still points into the input

			got := tx.TypedSignatures()[0]
			clear(got.PublicKey)
			clear(got.Signature)
			assert.Equal(t, wire, mustMarshalTx(t, tx), "returned signature")

			set := tx.TypedSignatures()[0]
			require.NoError(t, tx.SetTypedSignature(0, set))
			clear(set.PublicKey)
			clear(set.Signature)
			assert.Equal(t, wire, mustMarshalTx(t, tx), "stored signature")
		})
	}
}

func TestV1_TypedSignaturesCopiesSignatures(t *testing.T) {
	raw := mustHex(t, v1GoldenTxFullConfig)
	tx, err := TransactionFromBytes(raw)
	require.NoError(t, err)

	got := tx.TypedSignatures()
	assert.Equal(t, []TypedSignature{{Signature: tx.Signatures[0][:]}, {Signature: tx.Signatures[1][:]}}, got)
	clear(got[0].Signature)
	assert.Equal(t, raw, mustMarshalTx(t, tx))
}

func TestV2_DecodeIntoReusedTransaction(t *testing.T) {
	v1, v2 := mustHex(t, v1GoldenTxFullConfig), mustHex(t, v2GoldenTx)
	legacyTx := Transaction{Signatures: []Signature{{6}}, Message: Message{
		Header:      MessageHeader{NumRequiredSignatures: 1},
		AccountKeys: PublicKeySlice{pubkeyRepeat(1)},
	}}
	legacy := mustMarshalTx(t, &legacyTx)

	var tx Transaction
	for i, wire := range [][]byte{v1, v2, v1, v2, legacy} {
		require.NoError(t, tx.UnmarshalWithDecoder(bin.NewBinDecoder(wire)))
		assert.Equal(t, wire, mustMarshalTx(t, &tx), "transaction %d", i)
		if tx.Message.version != MessageVersionV2 {
			assert.Empty(t, tx.typedSignatures, "transaction %d", i)
		}
	}

	// JSON has no v2 form, so its decoder does not clear the typed signatures.
	require.NoError(t, tx.UnmarshalWithDecoder(bin.NewBinDecoder(v1)))
	encoded, err := json.Marshal(tx)
	require.NoError(t, err)
	require.NoError(t, tx.UnmarshalWithDecoder(bin.NewBinDecoder(v2)))
	require.NoError(t, json.Unmarshal(encoded, &tx))
	assert.Equal(t, v1, mustMarshalTx(t, &tx))
	require.NoError(t, tx.VerifySignatures())
}

func TestV2_RejectsMisplacedSignatures(t *testing.T) {
	cases := []struct {
		name    string
		tx      Transaction
		wantErr string
	}{
		{"with_signatures", Transaction{Signatures: make([]Signature, 1), typedSignatures: []TypedSignature{v2KitEd25519Signature}}, "Signatures must be empty"},
		{"too_many", Transaction{typedSignatures: []TypedSignature{v2KitEd25519Signature, v2KitEd25519Signature}}, "2 signatures but header requires 1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.tx.Message = v2UnsignedTx(t, v2KitMessage(v2KitEd25519Signer)).Message
			_, err := tc.tx.MarshalBinary()
			require.ErrorContains(t, err, tc.wantErr)
			assert.True(t, IsSanitizeError(tc.tx.Sanitize()))
		})
	}
}

func TestV2_RejectedByOtherVersionsCodecs(t *testing.T) {
	message := v2KitMessage(v2KitEd25519Signer)
	msg := v2UnsignedTx(t, message).Message

	_, err := TransactionFromBytes(append([]byte{0}, message...))
	require.ErrorContains(t, err, "v2 message in a legacy/v0 transaction envelope")
	require.ErrorContains(t, new(Message).UnmarshalV1(bin.NewBinDecoder(message)), "expected 0x81, got 0x82")
	_, err = msg.MarshalV1()
	require.ErrorContains(t, err, "cannot encode a v2 message")
	_, err = msg.MarshalV0()
	require.ErrorContains(t, err, "cannot encode a v2 message as v0; use MarshalBinary")
	_, err = json.Marshal(Transaction{Message: msg})
	require.ErrorContains(t, err, "use MarshalBinary")
}

// The "mldsa" case is a port of blueshift-gg/solana-sdk 68650ae7
// transaction/src/versioned/mod.rs
// `ml_dsa_signature_with_unrelated_address_fails_verification`.
func TestV2_VerifyRejectsUnverifiedSignatures(t *testing.T) {
	cases := []struct {
		name        string
		change      func(tx *Transaction) error
		wantErr     string
		wantResults []bool
	}{
		{
			"bad_signature",
			func(tx *Transaction) error { return tx.SetTypedSignature(1, v2KitEd25519Signature) },
			"invalid signature by " + v1TestSigner2Key.PublicKey().String(),
			[]bool{true, false},
		},
		{
			"unsigned",
			func(tx *Transaction) error { tx.typedSignatures = nil; return nil },
			"got 2 signers, but 0 signatures",
			[]bool{},
		},
		{
			"placeholder",
			func(tx *Transaction) error {
				return tx.SetTypedSignature(0, TypedSignature{Signature: make([]byte, 64)})
			},
			"invalid signature by " + v1TestPayerKey.PublicKey().String(),
			[]bool{false, true},
		},
		{
			"mldsa",
			func(tx *Transaction) error { return tx.SetTypedSignature(1, v2KitMLDSASignature) },
			"invalid signature by " + v1TestSigner2Key.PublicKey().String(),
			[]bool{true, false},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := TransactionFromBytes(mustHex(t, v2GoldenTx))
			require.NoError(t, err)
			require.NoError(t, tc.change(tx))

			require.ErrorContains(t, tx.VerifySignatures(), tc.wantErr)
			results, err := tx.VerifyWithResults()
			require.NoError(t, err)
			assert.Equal(t, tc.wantResults, results)
		})
	}
}

func TestV2_NewTransactionAppliesV1Rules(t *testing.T) {
	payer, extra := pubkeyRepeat(1), pubkeyRepeat(2)
	tooManyAccounts := AccountMetaSlice{Meta(payer).WRITE().SIGNER()}
	for i := range MaxAddressesV1 {
		tooManyAccounts = append(tooManyAccounts, Meta(pubkeyRepeat(byte(10+i))))
	}
	cases := []struct {
		name    string
		ix      Instruction
		tables  map[PublicKey]PublicKeySlice
		wantErr string
	}{
		{"address_tables", NewInstruction(pubkeyRepeat(3), AccountMetaSlice{Meta(extra)}, nil), map[PublicKey]PublicKeySlice{pubkeyRepeat(5): {extra}}, "address lookup tables"},
		{"compute_budget", NewInstruction(ComputeBudget, nil, []byte{2, 0, 0, 0, 0}), nil, "ComputeBudget"},
		{"too_many_addresses", NewInstruction(pubkeyRepeat(3), tooManyAccounts, nil), nil, "too many addresses"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewTransaction([]Instruction{tc.ix}, hashRepeat(4),
				TransactionPayer(payer),
				TransactionMessageVersion(MessageVersionV2),
				TransactionAddressTables(tc.tables),
			)
			require.ErrorContains(t, err, tc.wantErr)
		})
	}
}

func TestV2_SanitizeLimitsSize(t *testing.T) {
	build := func(dataLen int) (*Transaction, int) {
		ix := NewInstruction(pubkeyRepeat(3), AccountMetaSlice{Meta(v2KitEd25519Signer).SIGNER()}, make([]byte, dataLen))
		tx, err := NewTransaction([]Instruction{ix}, hashRepeat(4),
			TransactionPayer(v2KitMLDSASigner),
			TransactionMessageVersion(MessageVersionV2),
			TransactionV1Config(TransactionConfig{}.WithPriorityFee(5000)),
		)
		require.NoError(t, err)
		require.NoError(t, tx.SetTypedSignature(0, v2KitMLDSASignature))
		require.NoError(t, tx.SetTypedSignature(1, v2KitEd25519Signature))
		return tx, len(mustMarshalTx(t, tx))
	}
	_, overhead := build(0)

	tx, size := build(8192 - overhead)
	require.Equal(t, 8192, size)
	require.NoError(t, tx.Sanitize())

	tx, _ = build(8193 - overhead)
	err := tx.Sanitize()
	require.ErrorContains(t, err, "v2 transaction: 8193 bytes, max 8192")
	assert.True(t, IsSanitizeError(err))
}

func TestV2_HandlesLookupsLikeV1(t *testing.T) {
	msg := Message{version: MessageVersionV2}
	msg.SetAddressTableLookups(nil)
	assert.Equal(t, MessageVersionV2, msg.GetVersion())
	msg.AddAddressTableLookup(MessageAddressTableLookup{AccountKey: pubkeyRepeat(5), WritableIndexes: []uint8{0}})
	assert.Equal(t, MessageVersionV2, msg.GetVersion())
	_, err := msg.SetVersion(MessageVersionV2)
	require.ErrorContains(t, err, "address table lookups")
	require.ErrorContains(t, msg.Sanitize(), "address table lookups")
}

func TestV2_String(t *testing.T) {
	tx, err := TransactionFromBytes(v2KitMixedTx())
	require.NoError(t, err)
	got := tx.String()
	assert.Contains(t, got, "Version: v2")
	assert.Contains(t, got, "TransactionConfig")
	assert.Contains(t, got, "scheme 1: "+base58.Encode(bytesRepeat(9, 2420)))
	assert.Contains(t, got, " "+base58.Encode(bytesRepeat(7, 64)))
}

func TestV2_MessageID(t *testing.T) {
	for _, tc := range []struct{ name, message, id string }{
		{"legacy", legacyMessage, "d2054d557329effb32b86bc7af058c28cc68d6df34207cbedda68b0d8e1f3242"},
		{"v0", v0Message, "38ea2be94560b54d24513cbf14f117420119067ee5406e4eb0557d1682e4ac74"},
		{"v1", v1Message, "63705e472420737f6eb598de74931caeb5d812981e798d593831413262153d96"},
		{"v2", v2Message, v2ID},
		// `test_txid_raw_message_vectors` of the same mod.rs.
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

// The v2 cases follow `getSignatureFromTransaction` in anza-xyz/kit
// 66fa2db5 packages/transactions/src/__tests__/signatures-test.ts.
func TestLookupSignature(t *testing.T) {
	first, second := Signature(bytesRepeat(9, 64)), Signature(bytesRepeat(7, 64))
	key := func(id string) Signature {
		return Signature(mustHex(t, id+strings.Repeat("ff", 32)))
	}
	var parsed Signature
	require.NoError(t, parsed.UnmarshalText([]byte(v2ID)))
	require.Equal(t, key(v2ID), parsed)

	for _, tc := range []struct {
		name       string
		message    string
		signatures []Signature
		typed      []TypedSignature
		want       Signature
		wantErr    error
	}{
		{name: "legacy", message: legacyMessage, signatures: []Signature{first, second}, want: first},
		{name: "v0", message: v0Message, signatures: []Signature{first, second}, want: first},
		{name: "v1", message: v1Message, signatures: []Signature{first, second}, want: first},
		{name: "v1 without signatures", message: v1Message, wantErr: ErrFeePayerSignatureMissing},
		{name: "v1 not signed by the fee payer", message: v1Message, signatures: []Signature{{}, second}, wantErr: ErrFeePayerSignatureMissing},
		{name: "v2", message: v2Message, typed: []TypedSignature{{Signature: first[:]}}, want: key(v2ID)},
		{
			name:    "v2 with ML-DSA-44",
			message: v2Message,
			typed:   []TypedSignature{v2KitMLDSASignature},
			want:    key(v2ID),
		},
		{
			name:    "v2 with zero ML-DSA-44 signature",
			message: v2Message,
			typed: []TypedSignature{{
				Scheme: SignatureSchemeMLDSA44, Bump: 254, PublicKey: bytesRepeat(8, 1312), Signature: make([]byte, 2420),
			}},
			want: key(v2ID),
		},
		{name: "v2 without signatures", message: v2Message, wantErr: ErrFeePayerSignatureMissing},
		{name: "v2 not signed by the fee payer", message: v2Message, typed: []TypedSignature{{Signature: make([]byte, 64)}}, wantErr: ErrFeePayerSignatureMissing},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tx := v2UnsignedTx(t, mustHex(t, tc.message))
			tx.Signatures = tc.signatures
			for i, sig := range tc.typed {
				require.NoError(t, tx.SetTypedSignature(i, sig))
			}

			got, err := tx.LookupSignature()

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestLookupSignature_ReturnsEncodeError(t *testing.T) {
	tx := v2UnsignedTx(t, mustHex(t, v2Message))
	tx.Message.AddressTableLookups = MessageAddressTableLookupSlice{{}}

	_, err := tx.LookupSignature()
	require.ErrorIs(t, err, ErrFeePayerSignatureMissing)

	require.NoError(t, tx.SetTypedSignature(0, TypedSignature{Signature: bytesRepeat(9, 64)}))
	_, err = tx.LookupSignature()
	require.ErrorContains(t, err, "address table lookups")
}
