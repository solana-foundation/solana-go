package stake

import (
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/require"
)

// The vectors are the bincode of StakeInstruction from solana-stake-interface 5.1.1.
func TestReencodeDecoded_SetLockup(t *testing.T) {
	const custodian = "0404040404040404040404040404040404040404040404040404040404040404"
	for name, vector := range map[string]string{
		"SetLockup all set":           "06000000" + "010b00000000000000" + "010c00000000000000" + "01" + custodian,
		"SetLockup custodian only":    "06000000" + "00" + "00" + "01" + custodian,
		"SetLockup clear":             "06000000" + "010000000000000000" + "010000000000000000" + "00",
		"SetLockupChecked all set":    "0c000000" + "010b00000000000000" + "010c00000000000000",
		"SetLockupChecked epoch only": "0c000000" + "00" + "010c00000000000000",
	} {
		t.Run(name, func(t *testing.T) {
			data, err := hex.DecodeString(vector)
			require.NoError(t, err)

			decoded, err := DecodeInstruction(nil, data)
			require.NoError(t, err)

			encoded, err := decoded.Data()
			require.NoError(t, err)
			require.Equal(t, vector, hex.EncodeToString(encoded))
		})
	}
}

func TestRoundTrip_SetLockup(t *testing.T) {
	ts := int64(999)
	epoch := uint64(100)
	custodian := pubkeyOf(7)
	inst := NewSetLockupInstructionBuilder().
		SetStakeAccount(pubkeyOf(1)).
		SetAuthority(pubkeyOf(2)).
		SetLockupTimestamp(ts).
		SetLockupEpoch(epoch).
		SetCustodian(custodian)

	data, err := encodeInst(inst)
	require.NoError(t, err)
	require.Equal(t, u32LE(Instruction_SetLockup), data[:4])

	decoded, err := DecodeInstruction(nil, data)
	require.NoError(t, err)
	sl := decoded.Impl.(*SetLockup)
	require.Equal(t, ts, *sl.LockupArgs.UnixTimestamp)
	require.Equal(t, epoch, *sl.LockupArgs.Epoch)
	require.Equal(t, custodian, *sl.LockupArgs.Custodian)
}
