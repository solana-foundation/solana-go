package vote

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRoundTrip_UpdateCommissionCollector(t *testing.T) {
	for _, kind := range []CommissionKind{CommissionKindInflationRewards, CommissionKindBlockRevenue} {
		inst := NewUpdateCommissionCollectorInstruction(kind, pubkeyOf(1), pubkeyOf(2), pubkeyOf(3))
		data, err := encodeInst(inst)
		require.NoError(t, err)

		expected := concat(u32LE(Instruction_UpdateCommissionCollector), u32LE(uint32(kind)))
		require.Equal(t, expected, data)

		decoded, err := DecodeInstruction(nil, data)
		require.NoError(t, err)
		u := decoded.Impl.(*UpdateCommissionCollector)
		require.Equal(t, kind, *u.Kind)
	}
}

func TestRoundTrip_UpdateCommissionBps(t *testing.T) {
	for _, kind := range []CommissionKind{CommissionKindInflationRewards, CommissionKindBlockRevenue} {
		inst := NewUpdateCommissionBpsInstruction(500, kind, pubkeyOf(1), pubkeyOf(2))
		data, err := encodeInst(inst)
		require.NoError(t, err)

		expected := concat(u32LE(Instruction_UpdateCommissionBps), []byte{0xf4, 0x01}, u32LE(uint32(kind)))
		require.Equal(t, expected, data)

		decoded, err := DecodeInstruction(nil, data)
		require.NoError(t, err)
		u := decoded.Impl.(*UpdateCommissionBps)
		require.Equal(t, uint16(500), *u.CommissionBps)
		require.Equal(t, kind, *u.Kind)
	}
}

func TestDecode_UpdateCommissionRejectsInvalidKind(t *testing.T) {
	for name, kind := range map[string][]byte{
		"three bytes":     {1, 0, 0},
		"unknown variant": u32LE(2),
		"above one byte":  u32LE(256),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := DecodeInstruction(nil, concat(u32LE(Instruction_UpdateCommissionCollector), kind))
			require.Error(t, err)

			_, err = DecodeInstruction(nil, concat(u32LE(Instruction_UpdateCommissionBps), []byte{0xf4, 0x01}, kind))
			require.Error(t, err)
		})
	}
}

func TestRoundTrip_DepositDelegatorRewards(t *testing.T) {
	inst := NewDepositDelegatorRewardsInstruction(5_000_000, pubkeyOf(1), pubkeyOf(2))
	data, err := encodeInst(inst)
	require.NoError(t, err)
	require.Equal(t, u32LE(Instruction_DepositDelegatorRewards), data[:4])

	expected := concat(u32LE(Instruction_DepositDelegatorRewards), u64LE(5_000_000))
	require.Equal(t, expected, data)

	decoded, err := DecodeInstruction(nil, data)
	require.NoError(t, err)
	d := decoded.Impl.(*DepositDelegatorRewards)
	require.Equal(t, uint64(5_000_000), *d.Deposit)
}
