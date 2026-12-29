package ws

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSlotsUpdatesResult_DeadCarriesErr(t *testing.T) {
	msg := []byte(`{
		"jsonrpc": "2.0",
		"method": "slotsUpdatesNotification",
		"params": {
			"result": {
				"type": "dead",
				"slot": 311234567,
				"timestamp": 1734567890123,
				"err": "failed to load entries, error: shred missing"
			},
			"subscription": 7
		}
	}`)

	var res SlotsUpdatesResult
	require.NoError(t, decodeResponseFromMessage(msg, &res))
	require.Equal(t, SlotsUpdatesDead, res.Type)
	require.Equal(t, uint64(311234567), res.Slot)
	require.NotNil(t, res.Timestamp)
	require.Equal(t, "failed to load entries, error: shred missing", res.Err)
}

func TestSlotsUpdatesResult_FrozenHasNoErr(t *testing.T) {
	msg := []byte(`{
		"jsonrpc": "2.0",
		"method": "slotsUpdatesNotification",
		"params": {
			"result": {
				"type": "frozen",
				"slot": 311234568,
				"timestamp": 1734567890456,
				"stats": {
					"numTransactionEntries": 64,
					"numSuccessfulTransactions": 1200,
					"numFailedTransactions": 31,
					"maxTransactionsPerEntry": 64
				}
			},
			"subscription": 7
		}
	}`)

	var res SlotsUpdatesResult
	require.NoError(t, decodeResponseFromMessage(msg, &res))
	require.Equal(t, SlotsUpdatesFrozen, res.Type)
	require.Empty(t, res.Err)
	require.NotNil(t, res.Stats)
	require.Equal(t, uint64(31), res.Stats.NumFailedTransactions)
}
