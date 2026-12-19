package solana

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// metaValues copies the flags of metas, so a test can compare them after
// NewTransaction has run.
func metaValues(metas []*AccountMeta) []AccountMeta {
	out := make([]AccountMeta, len(metas))
	for i, meta := range metas {
		out[i] = *meta
	}
	return out
}

// NewTransaction promotes the fee payer to a writable signer in the message.
// That must not leak into the instruction, which may be used again with
// another fee payer.
func TestNewTransaction_FeePayerPromotionDoesNotChangeInstruction(t *testing.T) {
	user := PublicKey{0x01}
	relayerA := PublicKey{0x02}
	relayerB := PublicKey{0x03}
	programID := PublicKey{0x04}

	// The user pays relayerA back for the fee, so relayerA is a writable
	// non-signer of the instruction.
	refund := newTestInstruction(programID, []*AccountMeta{
		{PublicKey: user, IsSigner: true, IsWritable: true},
		{PublicKey: relayerA, IsWritable: true},
	}, []byte{0x01})
	before := metaValues(refund.Accounts())

	tx, err := NewTransaction([]Instruction{refund}, Hash{}, TransactionPayer(relayerA))
	require.NoError(t, err)
	assert.Equal(t, PublicKeySlice{relayerA, user, programID}, tx.Message.AccountKeys)
	assert.Equal(t, uint8(2), tx.Message.Header.NumRequiredSignatures)
	assert.Equal(t, before, metaValues(refund.Accounts()), "NewTransaction changed the accounts of the instruction")

	// The same instruction with another fee payer needs the signatures of
	// that fee payer and the user only.
	tx, err = NewTransaction([]Instruction{refund}, Hash{}, TransactionPayer(relayerB))
	require.NoError(t, err)
	assert.Equal(t, PublicKeySlice{relayerB, user, relayerA, programID}, tx.Message.AccountKeys)
	assert.Equal(t, uint8(2), tx.Message.Header.NumRequiredSignatures)
	assert.Equal(t, uint8(0), tx.Message.Header.NumReadonlySignedAccounts)
	assert.Equal(t, uint8(1), tx.Message.Header.NumReadonlyUnsignedAccounts)
	assert.False(t, tx.IsSigner(relayerA))
	writable, err := tx.IsWritable(relayerA)
	require.NoError(t, err)
	assert.True(t, writable)
}

// A key that is read-only in one instruction and writable in another is
// writable in the message, but stays read-only in the first instruction.
func TestNewTransaction_WritableMergeDoesNotChangeInstruction(t *testing.T) {
	payer := PublicKey{0x01}
	shared := PublicKey{0x02}
	programID := PublicKey{0x03}

	readOnly := newTestInstruction(programID, []*AccountMeta{
		{PublicKey: shared, IsSigner: true},
	}, []byte{0x01})
	writes := newTestInstruction(programID, []*AccountMeta{
		{PublicKey: shared, IsWritable: true},
	}, []byte{0x02})
	before := metaValues(readOnly.Accounts())

	tx, err := NewTransaction([]Instruction{readOnly, writes}, Hash{}, TransactionPayer(payer))
	require.NoError(t, err)
	writable, err := tx.IsWritable(shared)
	require.NoError(t, err)
	assert.True(t, writable)
	assert.Equal(t, before, metaValues(readOnly.Accounts()), "NewTransaction changed the accounts of the instruction")

	// On its own, the first instruction leaves the key a read-only signer.
	tx, err = NewTransaction([]Instruction{readOnly}, Hash{}, TransactionPayer(payer))
	require.NoError(t, err)
	assert.Equal(t, uint8(2), tx.Message.Header.NumRequiredSignatures)
	assert.Equal(t, uint8(1), tx.Message.Header.NumReadonlySignedAccounts)
	writable, err = tx.IsWritable(shared)
	require.NoError(t, err)
	assert.False(t, writable)
}

// The accounts of a v0 message come out the same when the instruction is
// built into a transaction a second time.
func TestNewTransaction_V0RebuildWithOtherPayer(t *testing.T) {
	user := PublicKey{0x01}
	relayerA := PublicKey{0x02}
	relayerB := PublicKey{0x03}
	programID := PublicKey{0x04}
	tableID := PublicKey{0x05}
	looked := PublicKey{0x06}

	ix := newTestInstruction(programID, []*AccountMeta{
		{PublicKey: user, IsSigner: true, IsWritable: true},
		{PublicKey: relayerA, IsWritable: true},
		{PublicKey: looked, IsWritable: true},
	}, []byte{0x01})
	tables := map[PublicKey]PublicKeySlice{tableID: {relayerA, looked}}

	_, err := NewTransaction([]Instruction{ix}, Hash{}, TransactionPayer(relayerA), TransactionAddressTables(tables))
	require.NoError(t, err)

	tx, err := NewTransaction([]Instruction{ix}, Hash{}, TransactionPayer(relayerB), TransactionAddressTables(tables))
	require.NoError(t, err)
	// relayerA is an ordinary writable account again, so it is loaded from
	// the table instead of being a static signer.
	assert.Equal(t, PublicKeySlice{relayerB, user, programID}, tx.Message.AccountKeys)
	assert.Equal(t, uint8(2), tx.Message.Header.NumRequiredSignatures)
	require.Len(t, tx.Message.AddressTableLookups, 1)
	assert.Equal(t, Uint8SliceAsNum{0, 1}, tx.Message.AddressTableLookups[0].WritableIndexes)
}

// Building transactions from shared instructions in parallel must not race.
// Run with -race, as CI does.
func TestNewTransaction_SharedInstructionsConcurrent(t *testing.T) {
	payer := PublicKey{0x01}
	shared := PublicKey{0x02}
	programID := PublicKey{0x03}
	instructions := []Instruction{
		newTestInstruction(programID, []*AccountMeta{
			{PublicKey: shared},
			{PublicKey: payer},
		}, []byte{0x01}),
		newTestInstruction(programID, []*AccountMeta{
			{PublicKey: shared, IsWritable: true},
		}, []byte{0x02}),
	}

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			tx, err := NewTransaction(instructions, Hash{}, TransactionPayer(payer))
			assert.NoError(t, err)
			if err == nil {
				assert.Equal(t, PublicKeySlice{payer, shared, programID}, tx.Message.AccountKeys)
			}
		})
	}
	wg.Wait()
}
