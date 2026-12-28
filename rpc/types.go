// Copyright 2021 github.com/gagliardetto
// This file has been modified by github.com/gagliardetto
//
// Copyright 2020 dfuse Platform Inc.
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
	"cmp"
	"encoding/base64"
	"fmt"
	"math/big"

	bin "github.com/gagliardetto/binary"
	"github.com/gagliardetto/solana-go"
	stdjson "github.com/goccy/go-json"
)

type Context struct {
	Slot       uint64  `json:"slot"`
	ApiVersion *string `json:"apiVersion,omitempty"`
}

type RPCContext struct {
	Context Context `json:"context,omitempty"`
}

type GetBalanceResult struct {
	RPCContext
	Value uint64 `json:"value"`
}

type GetStakeMinimumDelegationResult struct {
	RPCContext
	Value uint64 `json:"value"`
}

type FeeCalculator struct {
	LamportsPerSignature uint64 `json:"lamportsPerSignature"`
}

type BlockReward struct {
	// The public key of the account that received the reward.
	Pubkey solana.PublicKey `json:"pubkey"`

	// Number of reward lamports credited or debited by the account, as a i64.
	Lamports int64 `json:"lamports"`

	// Account balance in lamports after the reward was applied.
	PostBalance uint64 `json:"postBalance"`

	// Type of reward credited to the account.
	RewardType RewardType `json:"rewardType"`

	// Vote account commission when the reward was credited,
	// only present for voting, staking, and deactivated-stake rewards.
	Commission *uint8 `json:"commission,omitempty"`

	// Vote account commission in basis points when the reward was credited,
	// only present for voting, staking, and deactivated-stake rewards.
	CommissionBps *uint16 `json:"commissionBps,omitempty"`
}

type RewardType string

const (
	RewardTypeFee                 RewardType = "Fee"
	RewardTypeRent                RewardType = "Rent"
	RewardTypeVoting              RewardType = "Voting"
	RewardTypeStaking             RewardType = "Staking"
	RewardTypeDeactivatedStake    RewardType = "DeactivatedStake"
	RewardTypeBlockRevenueSharing RewardType = "BlockRevenueSharing"
)

type TransactionWithMeta struct {
	// The slot this transaction was processed in.
	Slot uint64 `json:"slot"`

	// Estimated production time, as Unix timestamp (seconds since the Unix epoch)
	// of when the transaction was processed.
	// Nil if not available.
	BlockTime *solana.UnixTimeSeconds `json:"blockTime" bin:"optional"`

	Transaction *DataBytesOrJSON `json:"transaction"`

	// Transaction status metadata object
	Meta    *TransactionMeta   `json:"meta,omitempty"`
	Version TransactionVersion `json:"version"`
}

// jsonVersionError rejects a JSON transaction above v1: the JSON message of a v2
// transaction has no version, so it would decode as v1.
func jsonVersionError(version TransactionVersion) error {
	return fmt.Errorf("cannot decode a version %d transaction from JSON, request it with the base64 encoding and full transaction details", version)
}

// GetParsedTransaction decodes a JSON transaction. It fails above version 1.
func (dt TransactionWithMeta) GetParsedTransaction() (*solana.Transaction, error) {
	if dt.Transaction == nil {
		return nil, fmt.Errorf("transaction is nil")
	}
	if dt.Transaction.rawDataEncoding != solana.EncodingJSONParsed {
		return nil, fmt.Errorf("data is not in JSONParsed encoding")
	}
	if dt.Version > 1 {
		return nil, jsonVersionError(dt.Version)
	}
	var parsedTransaction solana.Transaction
	if err := json.Unmarshal(dt.Transaction.asJSON, &parsedTransaction); err != nil {
		return nil, err
	}
	return &parsedTransaction, nil
}

func (twm TransactionWithMeta) MustGetTransaction() *solana.Transaction {
	tx, err := twm.GetTransaction()
	if err != nil {
		panic(err)
	}
	return tx
}

// GetTransaction decodes the transaction. It fails for JSON above version 1.
func (twm TransactionWithMeta) GetTransaction() (*solana.Transaction, error) {
	if twm.Transaction == nil {
		return nil, fmt.Errorf("transaction is nil")
	}
	// EncodingJSON: the RPC returned a JSON object — unmarshal directly.
	if raw := twm.Transaction.GetRawJSON(); raw != nil {
		if twm.Version > 1 {
			return nil, jsonVersionError(twm.Version)
		}
		var tx solana.Transaction
		if err := json.Unmarshal(raw, &tx); err != nil {
			return nil, err
		}
		if tx.Message.AccountKeys == nil {
			return nil, fmt.Errorf("transaction has no message: block may have been fetched with transactionDetails=accounts; use GetAccountKeys instead")
		}
		return &tx, nil
	}
	tx := new(solana.Transaction)
	if err := tx.UnmarshalWithDecoder(bin.NewBinDecoder(twm.Transaction.GetBinary())); err != nil {
		return nil, err
	}
	return tx, nil
}

// GetAccountKeys returns the account keys when the block was fetched with
// TransactionDetailsAccounts. In this mode the transaction field contains
// {"signatures": [...], "accountKeys": [...]} instead of the full encoded transaction.
func (twm TransactionWithMeta) GetAccountKeys() (*TransactionAccountKeys, error) {
	if twm.Transaction == nil {
		return nil, fmt.Errorf("transaction is nil")
	}
	raw := twm.Transaction.GetRawJSON()
	if raw == nil {
		return nil, fmt.Errorf("transaction is not JSON (accounts mode requires transactionDetails=accounts)")
	}
	var out TransactionAccountKeys
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("failed to unmarshal account keys: %w", err)
	}
	return &out, nil
}

// TransactionAccountKeys is the transaction representation returned when
// transactionDetails is "accounts". Instead of the full message, it contains
// only the signatures and the list of account keys with their roles.
type TransactionAccountKeys struct {
	Signatures  []solana.Signature `json:"signatures"`
	AccountKeys []AccountKey       `json:"accountKeys"`
}

// AccountKey represents a single account involved in a transaction,
// as returned in the "accounts" transaction detail mode.
type AccountKey struct {
	// The account's public key.
	Pubkey solana.PublicKey `json:"pubkey"`

	// Whether this account signed the transaction.
	Signer bool `json:"signer"`

	// Whether the transaction marks this account as writable.
	Writable bool `json:"writable"`

	// The source of the account key: "transaction" for keys from the
	// message itself, "lookupTable" for keys resolved from address
	// lookup tables. Nil for legacy transactions.
	Source *AccountKeySource `json:"source,omitempty"`
}

type AccountKeySource string

const (
	AccountKeySourceTransaction AccountKeySource = "transaction"
	AccountKeySourceLookupTable AccountKeySource = "lookupTable"
)

type TransactionParsed struct {
	Meta        *TransactionMeta    `json:"meta,omitempty"`
	Transaction *solana.Transaction `json:"transaction"`
}

type TokenBalance struct {
	// Index of the account in which the token balance is provided for.
	AccountIndex uint16 `json:"accountIndex"`

	// Pubkey of token balance's owner.
	Owner *solana.PublicKey `json:"owner,omitempty"`
	// Pubkey of token program.
	ProgramId *solana.PublicKey `json:"programId,omitempty"`

	// Pubkey of the token's mint.
	Mint          solana.PublicKey `json:"mint"`
	UiTokenAmount *UiTokenAmount   `json:"uiTokenAmount"`
}

type UiTokenAmount struct {
	// Raw amount of tokens as a string, ignoring decimals.
	Amount string `json:"amount"`

	// TODO: <number> == int64 ???
	// Number of decimals configured for token's mint.
	Decimals uint8 `json:"decimals"`

	// DEPRECATED: Token amount as a float, accounting for decimals.
	UiAmount *float64 `json:"uiAmount"`

	// Token amount as a string, accounting for decimals.
	UiAmountString string `json:"uiAmountString"`
}

type LoadedAddresses struct {
	ReadOnly solana.PublicKeySlice `json:"readonly"`
	Writable solana.PublicKeySlice `json:"writable"`
}

type TransactionMeta struct {
	// Error if transaction failed, null if transaction succeeded.
	// https://github.com/solana-labs/solana/blob/master/sdk/src/transaction.rs#L24
	Err any `json:"err"`

	// Fee this transaction was charged
	Fee uint64 `json:"fee"`

	// Array of u64 account balances from before the transaction was processed
	PreBalances []uint64 `json:"preBalances"`

	// Array of u64 account balances after the transaction was processed
	PostBalances []uint64 `json:"postBalances"`

	// List of inner instructions or omitted if inner instruction recording
	// was not yet enabled during this transaction
	InnerInstructions []InnerInstruction `json:"innerInstructions"`

	// List of token balances from before the transaction was processed
	// or omitted if token balance recording was not yet enabled during this transaction
	PreTokenBalances []TokenBalance `json:"preTokenBalances"`

	// List of token balances from after the transaction was processed
	// or omitted if token balance recording was not yet enabled during this transaction
	PostTokenBalances []TokenBalance `json:"postTokenBalances"`

	// Array of string log messages or omitted if log message
	// recording was not yet enabled during this transaction
	LogMessages []string `json:"logMessages"`

	// DEPRECATED: Transaction status.
	Status DeprecatedTransactionMetaStatus `json:"status"`

	Rewards []BlockReward `json:"rewards"`

	LoadedAddresses LoadedAddresses `json:"loadedAddresses"`

	ReturnData ReturnData `json:"returnData"`

	ComputeUnitsConsumed *uint64 `json:"computeUnitsConsumed"`

	// The cost the block cost model charged this transaction against the block
	// limits. Nil when the RPC node does not report it.
	CostUnits *uint64 `json:"costUnits"`
}

type ReturnData struct {
	ProgramId solana.PublicKey `json:"programId"`
	Data      solana.Data      `json:"data"`
}

type InnerInstruction struct {
	// TODO: <number> == int64 ???
	// Index of the transaction instruction from which the inner instruction(s) originated
	Index uint16 `json:"index"`

	// Ordered list of inner program instructions that were invoked during a single transaction instruction.
	Instructions []CompiledInstruction `json:"instructions"`
}

type CompiledInstruction struct {
	// Index into the message.accountKeys array indicating the program account that executes this instruction.
	// NOTE: it is actually a uint8, but using a uint16 because uint8 is treated as a byte everywhere,
	// and that can be an issue.
	ProgramIDIndex uint16 `json:"programIdIndex"`

	// List of ordered indices into the message.accountKeys array indicating which accounts to pass to the program.
	// NOTE: it is actually a []uint8, but using a uint16 because []uint8 is treated as a []byte everywhere,
	// and that can be an issue.
	Accounts []uint16 `json:"accounts"`

	// The program input data encoded in a base-58 string.
	Data solana.Base58 `json:"data"`

	StackHeight uint16 `json:"stackHeight"`
}

// Ok  interface{} `json:"Ok"`  // <null> Transaction was successful
// Err interface{} `json:"Err"` // Transaction failed with TransactionError
type DeprecatedTransactionMetaStatus M

type TransactionSignature struct {
	// Error if transaction failed, nil if transaction succeeded.
	Err any `json:"err"`

	// Memo associated with the transaction, nil if no memo is present.
	Memo *string `json:"memo"`

	// Transaction signature.
	Signature solana.Signature `json:"signature"`

	// The slot that contains the block with the transaction.
	Slot uint64 `json:"slot,omitempty"`

	// Estimated production time, as Unix timestamp (seconds since the Unix epoch)
	// of when transaction was processed. Nil if not available.
	BlockTime *solana.UnixTimeSeconds `json:"blockTime,omitempty"`

	ConfirmationStatus ConfirmationStatusType `json:"confirmationStatus,omitempty"`

	// The transaction's index within the block.
	TransactionIndex *uint32 `json:"transactionIndex,omitempty"`
}

type GetAccountInfoResult struct {
	RPCContext
	Value *Account `json:"value"`
}

// GetBinary returns the binary representation of the account data.
func (a *GetAccountInfoResult) GetBinary() []byte {
	if a == nil {
		return nil
	}
	if a.Value == nil {
		return nil
	}
	if a.Value.Data == nil {
		return nil
	}
	return a.Value.Data.GetBinary()
}

// Bytes returns the binary representation of the account data.
func (a *GetAccountInfoResult) Bytes() []byte {
	return a.GetBinary()
}

type IsValidBlockhashResult struct {
	RPCContext
	Value bool `json:"value"` // True if the blockhash is still valid.
}

type Account struct {
	// Number of lamports assigned to this account
	Lamports uint64 `json:"lamports"`

	// Pubkey of the program this account has been assigned to
	Owner solana.PublicKey `json:"owner"`

	// Data associated with the account, either as encoded binary data or JSON format {<program>: <state>}, depending on encoding parameter
	Data *DataBytesOrJSON `json:"data"`

	// Boolean indicating if the account contains a program (and is strictly read-only)
	Executable bool `json:"executable"`

	// The epoch at which this account will next owe rent
	RentEpoch *big.Int `json:"rentEpoch"`

	// The amount of storage space required to store the token account
	Space uint64 `json:"space"`
}

type DataBytesOrJSON struct {
	rawDataEncoding solana.EncodingType
	asDecodedBinary solana.Data
	asJSON          stdjson.RawMessage
}

func DataBytesOrJSONFromBase64(stringBase64 string) (*DataBytesOrJSON, error) {
	decodedData, err := base64.StdEncoding.DecodeString(stringBase64)
	if err != nil {
		return nil, err
	}
	return DataBytesOrJSONFromBytes(decodedData), nil
}

// DataBytesOrJSONFromBytes creates a new `DataBytesOrJSON` from the provided bytes.
func DataBytesOrJSONFromBytes(data []byte) *DataBytesOrJSON {
	return &DataBytesOrJSON{
		rawDataEncoding: solana.EncodingBase64,
		asDecodedBinary: solana.Data{
			Encoding: solana.EncodingBase64,
			Content:  data,
		},
	}
}

func (dt DataBytesOrJSON) MarshalJSON() ([]byte, error) {
	if dt.rawDataEncoding == solana.EncodingJSONParsed || dt.rawDataEncoding == solana.EncodingJSON {
		return json.Marshal(dt.asJSON)
	}
	return json.Marshal(dt.asDecodedBinary)
}

func (wrap *DataBytesOrJSON) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || (len(data) == 4 && string(data) == "null") {
		// TODO: is this an error?
		return nil
	}

	firstChar := data[0]

	switch firstChar {
	// Check if first character is `[`, standing for a JSON array.
	case '[':
		// It's base64 (or similar)
		{
			err := wrap.asDecodedBinary.UnmarshalJSON(data)
			if err != nil {
				return err
			}
			wrap.rawDataEncoding = wrap.asDecodedBinary.Encoding
		}
	case '{':
		// It's JSON, most likely.
		// TODO: is it always JSON???
		{
			// Store raw bytes, and unmarshal on request.
			wrap.asJSON = data
			wrap.rawDataEncoding = solana.EncodingJSONParsed
		}
	default:
		return fmt.Errorf("unknown kind: %v", data)
	}

	return nil
}

// GetBinary returns the decoded bytes if the encoding is
// "base58", "base64", or "base64+zstd".
func (dt *DataBytesOrJSON) GetBinary() []byte {
	if dt == nil {
		return nil
	}
	return dt.asDecodedBinary.Content
}

// GetRawJSON returns a stdjson.RawMessage when the data
// encoding is "jsonParsed".
func (dt *DataBytesOrJSON) GetRawJSON() stdjson.RawMessage {
	return dt.asJSON
}

type DataSlice struct {
	Offset *uint64 `json:"offset,omitempty"`
	Length *uint64 `json:"length,omitempty"`
}
type GetProgramAccountsOpts struct {
	Commitment CommitmentType `json:"commitment,omitempty"`

	Encoding solana.EncodingType `json:"encoding,omitempty"`

	// Limit the returned account data
	DataSlice *DataSlice `json:"dataSlice,omitempty"`

	// Filter on accounts, implicit AND between filters.
	// Filter results using various filter objects;
	// account must meet all filter criteria to be included in results.
	Filters []RPCFilter `json:"filters,omitempty"`

	// Wrap the result in an RpcResponse JSON object with context.
	WithContext *bool `json:"withContext,omitempty"`

	// Sort the results (useful for deterministic pagination).
	SortResults *bool `json:"sortResults,omitempty"`

	// The minimum slot that the request can be evaluated at.
	MinContextSlot *uint64 `json:"minContextSlot,omitempty"`
}

type GetProgramAccountsResult []*KeyedAccount

type GetProgramAccountsWithContextResult struct {
	RPCContext
	Value GetProgramAccountsResult `json:"value"`
}

type KeyedAccount struct {
	Pubkey  solana.PublicKey `json:"pubkey"`
	Account *Account         `json:"account"`
}

type RPCFilter struct {
	Memcmp   *RPCFilterMemcmp `json:"memcmp,omitempty"`
	DataSize uint64           `json:"dataSize,omitempty"`
}

type RPCFilterMemcmp struct {
	Offset uint64        `json:"offset"`
	Bytes  solana.Base58 `json:"bytes"`
}

type CommitmentType string

const (
	// The node will query the most recent block confirmed by supermajority
	// of the cluster as having reached maximum lockout,
	// meaning the cluster has recognized this block as finalized.
	CommitmentFinalized CommitmentType = "finalized"

	// The node will query the most recent block that has been voted on by supermajority of the cluster.
	// - It incorporates votes from gossip and replay.
	// - It does not count votes on descendants of a block, only direct votes on that block.
	// - This confirmation level also upholds "optimistic confirmation" guarantees in release 1.3 and onwards.
	CommitmentConfirmed CommitmentType = "confirmed"

	// The node will query its most recent block. Note that the block may still be skipped by the cluster.
	CommitmentProcessed CommitmentType = "processed"
)

// CompareCommitment orders commitment levels from weakest to strongest:
// processed, confirmed, finalized. It returns a negative number when a is
// weaker than b, 0 when they are the same level, and a positive number when a
// is stronger. Any other value is weaker than processed, so a status without a
// known level never satisfies a required one.
//
// This is the comparator of @solana/rpc-types (commitmentComparator), which
// throws on unknown values instead.
func CompareCommitment(a, b CommitmentType) int {
	return cmp.Compare(commitmentRank(a), commitmentRank(b))
}

func commitmentRank(c CommitmentType) int {
	switch c {
	case CommitmentProcessed:
		return 1
	case CommitmentConfirmed:
		return 2
	case CommitmentFinalized:
		return 3
	default:
		return 0
	}
}

type ParsedTransaction struct {
	Signatures []solana.Signature `json:"signatures"`
	Message    ParsedMessage      `json:"message"`
}

type ParsedTransactionMeta struct {
	// Error if transaction failed, null if transaction succeeded.
	// https://github.com/solana-labs/solana/blob/master/sdk/src/transaction.rs#L24
	Err any `json:"err"`

	// Fee this transaction was charged
	Fee uint64 `json:"fee"`

	// Array of u64 account balances from before the transaction was processed
	PreBalances []uint64 `json:"preBalances"`

	// Array of u64 account balances after the transaction was processed
	PostBalances []uint64 `json:"postBalances"`

	// List of inner instructions or omitted if inner instruction recording
	// was not yet enabled during this transaction
	InnerInstructions []ParsedInnerInstruction `json:"innerInstructions"`

	// List of token balances from before the transaction was processed
	// or omitted if token balance recording was not yet enabled during this transaction
	PreTokenBalances []TokenBalance `json:"preTokenBalances"`

	// List of token balances from after the transaction was processed
	// or omitted if token balance recording was not yet enabled during this transaction
	PostTokenBalances []TokenBalance `json:"postTokenBalances"`

	// Array of string log messages or omitted if log message
	// recording was not yet enabled during this transaction
	LogMessages []string `json:"logMessages"`

	// DEPRECATED: Transaction status.
	Status DeprecatedTransactionMetaStatus `json:"status"`

	Rewards []BlockReward `json:"rewards"`

	LoadedAddresses LoadedAddresses `json:"loadedAddresses"`

	ReturnData ReturnData `json:"returnData"`

	ComputeUnitsConsumed *uint64 `json:"computeUnitsConsumed"`

	// The cost the block cost model charged this transaction against the block
	// limits. Nil when the RPC node does not report it.
	CostUnits *uint64 `json:"costUnits"`
}

type ParsedInnerInstruction struct {
	Index        uint64               `json:"index"`
	Instructions []*ParsedInstruction `json:"instructions"`
}

type ParsedMessageAccount struct {
	PublicKey solana.PublicKey `json:"pubkey"`
	Signer    bool             `json:"signer"`
	Writable  bool             `json:"writable"`
}

type ParsedMessage struct {
	AccountKeys     []ParsedMessageAccount `json:"accountKeys"`
	Instructions    []*ParsedInstruction   `json:"instructions"`
	RecentBlockHash string                 `json:"recentBlockhash"`

	// Inline compute budget configuration; only present for v1 (SIMD-0385)
	// transactions.
	TransactionConfig *solana.TransactionConfig `json:"transactionConfig,omitempty"`
}

type ParsedInstruction struct {
	Program     string                   `json:"program,omitempty"`
	ProgramId   solana.PublicKey         `json:"programId,omitempty"`
	Parsed      *InstructionInfoEnvelope `json:"parsed,omitempty"`
	Data        solana.Base58            `json:"data,omitempty"`
	Accounts    []solana.PublicKey       `json:"accounts,omitempty"`
	StackHeight int64                    `json:"stackHeight"`
}

type InstructionInfoEnvelope struct {
	asString          string
	asInstructionInfo *InstructionInfo
}

type InstructionInfo struct {
	Info            map[string]any `json:"info"`
	InstructionType string         `json:"type"`
}

type TransactionOpts struct {
	Encoding            solana.EncodingType `json:"encoding,omitempty"`
	SkipPreflight       bool                `json:"skipPreflight,omitempty"`
	PreflightCommitment CommitmentType      `json:"preflightCommitment,omitempty"`
	MaxRetries          *uint               `json:"maxRetries"`
	MinContextSlot      *uint64             `json:"minContextSlot"`
}

func (opts *TransactionOpts) ToMap() M {
	obj := M{}

	if opts.Encoding == "" {
		// default to base64 encoding
		obj["encoding"] = "base64"
	} else {
		obj["encoding"] = opts.Encoding
	}

	obj["skipPreflight"] = opts.SkipPreflight

	if opts.PreflightCommitment != "" {
		obj["preflightCommitment"] = opts.PreflightCommitment
	}

	if opts.MaxRetries != nil {
		obj["maxRetries"] = *opts.MaxRetries
	}

	if opts.MinContextSlot != nil {
		obj["minContextSlot"] = *opts.MinContextSlot
	}

	return obj
}

type M map[string]any
