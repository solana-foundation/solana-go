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

package solana

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"slices"

	"github.com/davecgh/go-spew/spew"
	bin "github.com/gagliardetto/binary"
	"github.com/gagliardetto/solana-go/base58"
	"github.com/gagliardetto/solana-go/text"
	"github.com/gagliardetto/treeout"
	"go.uber.org/zap"
)

// Transaction is a message of any version and its signatures.
type Transaction struct {
	// A list of base-58 encoded signatures applied to the transaction.
	// The list is always of length `message.header.numRequiredSignatures` and not empty.
	// The signature at index `i` corresponds to the public key at index
	// `i` in `message.account_keys`. The first one is used as the transaction id.
	// Wire: legacy/v0 = compact-u16 count + sigs + message; v1 = message + sigs.
	// Empty for v2: see TypedSignatures.
	Signatures []Signature `json:"signatures"`

	// Defines the content of the transaction.
	Message Message `json:"message"`

	typedSignatures []TypedSignature // v2 only
}

// UnmarshalBase64 decodes a base64 encoded transaction.
func (tx *Transaction) UnmarshalBase64(b64 string) error {
	b, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return err
	}
	return tx.UnmarshalWithDecoder(bin.NewBinDecoder(b))
}

var _ bin.EncoderDecoder = &Transaction{}

func (t *Transaction) HasAccount(account PublicKey) (bool, error) {
	return t.Message.HasAccount(account)
}

func (t *Transaction) IsSigner(account PublicKey) bool {
	return t.Message.IsSigner(account)
}

func (t *Transaction) IsWritable(account PublicKey) (bool, error) {
	return t.Message.IsWritable(account)
}

func (t *Transaction) AccountMetaList() ([]*AccountMeta, error) {
	return t.Message.AccountMetaList()
}

func (t *Transaction) ResolveProgramIDIndex(programIDIndex uint16) (PublicKey, error) {
	return t.Message.ResolveProgramIDIndex(programIDIndex)
}

func (t *Transaction) GetAccountIndex(account PublicKey) (uint16, error) {
	return t.Message.GetAccountIndex(account)
}

// TransactionFromDecoder decodes a transaction from a decoder.
func TransactionFromDecoder(decoder *bin.Decoder) (*Transaction, error) {
	var out *Transaction
	err := decoder.Decode(&out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// TransactionFromBytes decodes a transaction from the whole slice.
// For v1 and v2, trailing bytes are rejected (SIMD-0385); legacy/v0 stay lenient.
// Streaming callers can use TransactionFromDecoder, which is always lenient.
func TransactionFromBytes(data []byte) (*Transaction, error) {
	decoder := bin.NewBinDecoder(data)
	tx, err := TransactionFromDecoder(decoder)
	if err != nil {
		return nil, err
	}
	if tx.Message.hasV1Layout() && decoder.Remaining() > 0 {
		return nil, fmt.Errorf("v%d transaction: %d trailing bytes after signatures", tx.Message.version-1, decoder.Remaining())
	}
	return tx, nil
}

func TransactionFromBase64(b64 string) (*Transaction, error) {
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, err
	}
	return TransactionFromBytes(data)
}

func TransactionFromBase58(b58 string) (*Transaction, error) {
	data, err := base58.Decode(b58)
	if err != nil {
		return nil, err
	}
	return TransactionFromBytes(data)
}

// MustTransactionFromDecoder decodes a transaction from a decoder.
// Panics on error.
func MustTransactionFromDecoder(decoder *bin.Decoder) *Transaction {
	out, err := TransactionFromDecoder(decoder)
	if err != nil {
		panic(err)
	}
	return out
}

const (
	AccountsTypeIndex = "Fee"
	AccountsTypeKey   = "Key"
)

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
	Data Base58 `json:"data"`
}

func (ci *CompiledInstruction) ResolveInstructionAccounts(message *Message) ([]*AccountMeta, error) {
	out := make([]*AccountMeta, len(ci.Accounts))
	metas, err := message.AccountMetaList()
	if err != nil {
		return nil, err
	}
	for i, acct := range ci.Accounts {
		if int(acct) >= len(metas) {
			return nil, fmt.Errorf("instruction account index %d out of range (message has %d accounts)", acct, len(metas))
		}
		out[i] = metas[acct]
	}

	return out, nil
}

type Instruction interface {
	ProgramID() PublicKey     // the programID the instruction acts on
	Accounts() []*AccountMeta // returns the list of accounts the instructions requires
	Data() ([]byte, error)    // the binary encoded instructions
}

type TransactionOption interface {
	apply(opts *transactionOptions)
}

type transactionOptions struct {
	payer         PublicKey
	addressTables map[PublicKey]PublicKeySlice // [tablePubkey]addresses
	version       MessageVersion               // requested message version; zero value = auto (legacy, or v0 if lookups are used)
	config        TransactionConfig            // v1 and v2 only
	v1Limits      *V1Limits                    // v1 and v2 only; nil = DefaultV1Limits
}

type transactionOptionFunc func(opts *transactionOptions)

func (f transactionOptionFunc) apply(opts *transactionOptions) {
	f(opts)
}

func TransactionPayer(payer PublicKey) TransactionOption {
	return transactionOptionFunc(func(opts *transactionOptions) { opts.payer = payer })
}

func TransactionAddressTables(tables map[PublicKey]PublicKeySlice) TransactionOption {
	return transactionOptionFunc(func(opts *transactionOptions) { opts.addressTables = tables })
}

// TransactionMessageVersion selects the message version built by NewTransaction.
// V1 and V2 reject address tables and ComputeBudget instructions; prefer TransactionV1Config.
func TransactionMessageVersion(version MessageVersion) TransactionOption {
	return transactionOptionFunc(func(opts *transactionOptions) { opts.version = version })
}

// TransactionV1Config sets the v1 inline compute budget and implies
// MessageVersionV1, unless MessageVersionV2 is selected.
func TransactionV1Config(config TransactionConfig) TransactionOption {
	return transactionOptionFunc(func(opts *transactionOptions) {
		opts.config = config
		if opts.version != MessageVersionV2 {
			opts.version = MessageVersionV1
		}
	})
}

// TransactionV1Limits sets the v1 policy limits NewTransaction checks a v1 or v2
// message against (default DefaultV1Limits). It does not select v1 by itself
// and has no effect on legacy or v0 messages.
//
// The limits are not recorded in the transaction. Validate it later with
// Transaction.SanitizeWithV1Limits and the same limits; Transaction.Sanitize
// keeps using DefaultV1Limits.
func TransactionV1Limits(limits V1Limits) TransactionOption {
	return transactionOptionFunc(func(opts *transactionOptions) { opts.v1Limits = &limits })
}

var debugNewTransaction = false

type TransactionBuilder struct {
	instructions    []Instruction
	recentBlockHash Hash
	opts            []TransactionOption
}

// NewTransactionBuilder creates a new instruction builder.
func NewTransactionBuilder() *TransactionBuilder {
	return &TransactionBuilder{}
}

// AddInstruction adds the provided instruction to the builder.
func (builder *TransactionBuilder) AddInstruction(instruction Instruction) *TransactionBuilder {
	builder.instructions = append(builder.instructions, instruction)
	return builder
}

// SetRecentBlockHash sets the recent blockhash for the instruction builder.
func (builder *TransactionBuilder) SetRecentBlockHash(recentBlockHash Hash) *TransactionBuilder {
	builder.recentBlockHash = recentBlockHash
	return builder
}

// WithOpt adds a TransactionOption.
func (builder *TransactionBuilder) WithOpt(opt TransactionOption) *TransactionBuilder {
	builder.opts = append(builder.opts, opt)
	return builder
}

// Set transaction fee payer.
// If not set, defaults to first signer account of the first instruction.
func (builder *TransactionBuilder) SetFeePayer(feePayer PublicKey) *TransactionBuilder {
	builder.opts = append(builder.opts, TransactionPayer(feePayer))
	return builder
}

// SetVersion selects the message version (see TransactionMessageVersion).
func (builder *TransactionBuilder) SetVersion(version MessageVersion) *TransactionBuilder {
	builder.opts = append(builder.opts, TransactionMessageVersion(version))
	return builder
}

// SetTransactionConfig sets the v1 inline compute budget (see TransactionV1Config).
func (builder *TransactionBuilder) SetTransactionConfig(config TransactionConfig) *TransactionBuilder {
	builder.opts = append(builder.opts, TransactionV1Config(config))
	return builder
}

// Build builds and returns a *Transaction.
func (builder *TransactionBuilder) Build() (*Transaction, error) {
	return NewTransaction(
		builder.instructions,
		builder.recentBlockHash,
		builder.opts...,
	)
}

type addressTablePubkeyWithIndex struct {
	addressTable PublicKey
	index        uint8
}

// NewTransaction compiles the instructions into an unsigned transaction.
func NewTransaction(instructions []Instruction, recentBlockHash Hash, opts ...TransactionOption) (*Transaction, error) {
	if len(instructions) == 0 {
		return nil, fmt.Errorf("requires at-least one instruction to create a transaction")
	}

	options := transactionOptions{}
	for _, opt := range opts {
		opt.apply(&options)
	}

	switch options.version {
	case MessageVersionLegacy, MessageVersionV0:
		if !options.config.IsEmpty() {
			return nil, fmt.Errorf("TransactionV1Config requires MessageVersionV1 or MessageVersionV2 (got version %d)", options.version)
		}
	case MessageVersionV1, MessageVersionV2:
		if len(options.addressTables) > 0 {
			return nil, fmt.Errorf("v%d transactions do not support address lookup tables; drop TransactionAddressTables or use v0", options.version-1)
		}
		for i, ix := range instructions {
			if ix.ProgramID().Equals(ComputeBudget) {
				return nil, fmt.Errorf("instruction %d: ComputeBudget instructions are no-ops in v%d transactions; use TransactionV1Config", i, options.version-1)
			}
		}
	default:
		return nil, fmt.Errorf("invalid message version: %d", options.version)
	}

	feePayer := options.payer
	if feePayer.IsZero() {
		found := false
		for _, act := range instructions[0].Accounts() {
			if act.IsSigner {
				feePayer = act.PublicKey
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("cannot determine fee payer. You can either pass the fee payer via the 'TransactionWithInstructions' option parameter or it falls back to the first instruction's first signer")
		}
	}

	totalTableEntries := 0
	for _, t := range options.addressTables {
		totalTableEntries += len(t)
	}
	addressLookupKeysMap := make(map[PublicKey]addressTablePubkeyWithIndex, totalTableEntries) // all accounts from tables as map
	sortedTableKeys := make(PublicKeySlice, 0, len(options.addressTables))
	for k := range options.addressTables {
		sortedTableKeys = append(sortedTableKeys, k)
	}
	slices.SortFunc(sortedTableKeys, func(a, b PublicKey) int {
		return bytes.Compare(a[:], b[:])
	})
	for _, addressTablePubKey := range sortedTableKeys {
		addressTable := options.addressTables[addressTablePubKey]
		if len(addressTable) > 256 {
			return nil, fmt.Errorf("max lookup table index exceeded for %s table", addressTablePubKey)
		}

		for i, address := range addressTable {
			_, ok := addressLookupKeysMap[address]
			if ok {
				continue
			}

			addressLookupKeysMap[address] = addressTablePubkeyWithIndex{
				addressTable: addressTablePubKey,
				index:        uint8(i),
			}
		}
	}

	totalAccounts := 0
	for _, instruction := range instructions {
		totalAccounts += len(instruction.Accounts())
	}
	programIDs := make(PublicKeySlice, 0, len(instructions))
	accounts := make([]*AccountMeta, 0, totalAccounts+len(instructions))
	for _, instruction := range instructions {
		accounts = append(accounts, instruction.Accounts()...)
		programIDs.UniqueAppend(instruction.ProgramID())
	}

	// for IsInvoked check
	programIDsMap := make(map[PublicKey]struct{}, len(programIDs))
	// Add programID to the account list
	for _, programID := range programIDs {
		accounts = append(accounts, &AccountMeta{
			PublicKey:  programID,
			IsSigner:   false,
			IsWritable: false,
		})

		programIDsMap[programID] = struct{}{}
	}

	// Sort. Prioritizing first by signer, then by writable
	compareAccounts := func(a, b *AccountMeta) int {
		if a.less(b) {
			return -1
		}
		if b.less(a) {
			return 1
		}
		return 0
	}
	slices.SortStableFunc(accounts, compareAccounts)

	// Hint the map only above a threshold: for small txs, an empty map is
	// cheaper than a single pre-allocated bucket (~640B for PublicKey keys).
	// For larger txs, the hint avoids several bucket-grow operations.
	var uniqAccountsMap map[PublicKey]uint64
	if len(accounts) > 16 {
		uniqAccountsMap = make(map[PublicKey]uint64, len(accounts))
	} else {
		uniqAccountsMap = map[PublicKey]uint64{}
	}
	uniqAccounts := make([]*AccountMeta, 0, len(accounts))
	for _, acc := range accounts {
		if index, found := uniqAccountsMap[acc.PublicKey]; found {
			uniqAccounts[index].IsWritable = uniqAccounts[index].IsWritable || acc.IsWritable
			continue
		}
		uniqAccounts = append(uniqAccounts, acc)
		uniqAccountsMap[acc.PublicKey] = uint64(len(uniqAccounts) - 1)
	}
	// Merging can turn a read-only signer into a writable one. The header only
	// counts read-only signers, so they have to stay after the writable ones.
	slices.SortStableFunc(uniqAccounts, compareAccounts)

	if debugNewTransaction {
		zlog.Debug("unique account sorted", zap.Int("account_count", len(uniqAccounts)))
	}
	// Move fee payer to the front
	feePayerIndex := -1
	for idx, acc := range uniqAccounts {
		if acc.PublicKey.Equals(feePayer) {
			feePayerIndex = idx
		}
	}
	if debugNewTransaction {
		zlog.Debug("current fee payer index", zap.Int("fee_payer_index", feePayerIndex))
	}

	accountCount := len(uniqAccounts)
	if feePayerIndex < 0 {
		// fee payer is not part of accounts we want to add it
		accountCount++
	}
	allKeys := make([]*AccountMeta, accountCount)

	itr := 1
	for idx, uniqAccount := range uniqAccounts {
		if idx == feePayerIndex {
			uniqAccount.IsSigner = true
			uniqAccount.IsWritable = true
			allKeys[0] = uniqAccount
			continue
		}
		allKeys[itr] = uniqAccount
		itr++
	}

	if feePayerIndex < 0 {
		// fee payer is not part of accounts we want to add it
		feePayerAccount := &AccountMeta{
			PublicKey:  feePayer,
			IsSigner:   true,
			IsWritable: true,
		}
		allKeys[0] = feePayerAccount
	}

	message := Message{
		RecentBlockhash: recentBlockHash,
	}
	lookupsMap := make(map[PublicKey]struct { // extended MessageAddressTableLookup
		AccountKey      PublicKey // The account key of the address table.
		WritableIndexes []uint8
		Writable        []PublicKey
		ReadonlyIndexes []uint8
		Readonly        []PublicKey
	})
	for idx, acc := range allKeys {

		if debugNewTransaction {
			zlog.Debug("transaction account",
				zap.Int("account_index", idx),
				zap.Stringer("account_pub_key", acc.PublicKey),
			)
		}

		addressLookupKeyEntry, isPresentedInTables := addressLookupKeysMap[acc.PublicKey]
		_, isInvoked := programIDsMap[acc.PublicKey]
		// skip fee payer
		if isPresentedInTables && idx != 0 && !acc.IsSigner && !isInvoked {
			lookup := lookupsMap[addressLookupKeyEntry.addressTable]
			if acc.IsWritable {
				lookup.WritableIndexes = append(lookup.WritableIndexes, addressLookupKeyEntry.index)
				lookup.Writable = append(lookup.Writable, acc.PublicKey)
			} else {
				lookup.ReadonlyIndexes = append(lookup.ReadonlyIndexes, addressLookupKeyEntry.index)
				lookup.Readonly = append(lookup.Readonly, acc.PublicKey)
			}

			lookupsMap[addressLookupKeyEntry.addressTable] = lookup
			continue // prevent changing message.Header properties
		}

		message.AccountKeys = append(message.AccountKeys, acc.PublicKey)

		if acc.IsSigner {
			message.Header.NumRequiredSignatures++
			if !acc.IsWritable {
				message.Header.NumReadonlySignedAccounts++
			}
			continue
		}

		if !acc.IsWritable {
			message.Header.NumReadonlyUnsignedAccounts++
		}
	}

	var lookupsWritableKeys []PublicKey
	var lookupsReadOnlyKeys []PublicKey
	if len(lookupsMap) > 0 {
		lookups := make([]MessageAddressTableLookup, 0, len(lookupsMap))

		sortedLookupKeys := make(PublicKeySlice, 0, len(lookupsMap))
		var totalWritable, totalReadonly int
		for k, l := range lookupsMap {
			sortedLookupKeys = append(sortedLookupKeys, k)
			totalWritable += len(l.Writable)
			totalReadonly += len(l.Readonly)
		}
		lookupsWritableKeys = make([]PublicKey, 0, totalWritable)
		lookupsReadOnlyKeys = make([]PublicKey, 0, totalReadonly)
		slices.SortFunc(sortedLookupKeys, func(a, b PublicKey) int {
			return bytes.Compare(a[:], b[:])
		})
		for _, tablePubKey := range sortedLookupKeys {
			l := lookupsMap[tablePubKey]
			lookupsWritableKeys = append(lookupsWritableKeys, l.Writable...)
			lookupsReadOnlyKeys = append(lookupsReadOnlyKeys, l.Readonly...)

			lookups = append(lookups, MessageAddressTableLookup{
				AccountKey:      tablePubKey,
				WritableIndexes: l.WritableIndexes,
				ReadonlyIndexes: l.ReadonlyIndexes,
			})
		}

		// prevent error created in ResolveLookups
		err := message.SetAddressTables(options.addressTables)
		if err != nil {
			return nil, fmt.Errorf("SetAddressTables: %w", err)
		}
		message.SetAddressTableLookups(lookups)
	}

	var idx uint16
	accountKeyIndex := make(map[PublicKey]uint16, len(message.AccountKeys)+len(lookupsWritableKeys)+len(lookupsReadOnlyKeys))
	for _, acc := range message.AccountKeys {
		accountKeyIndex[acc] = idx
		idx++
	}
	for _, acc := range lookupsWritableKeys {
		accountKeyIndex[acc] = idx
		idx++
	}
	for _, acc := range lookupsReadOnlyKeys {
		accountKeyIndex[acc] = idx
		idx++
	}

	if debugNewTransaction {
		zlog.Debug("message header compiled",
			zap.Uint8("num_required_signatures", message.Header.NumRequiredSignatures),
			zap.Uint8("num_readonly_signed_accounts", message.Header.NumReadonlySignedAccounts),
			zap.Uint8("num_readonly_unsigned_accounts", message.Header.NumReadonlyUnsignedAccounts),
		)
	}

	message.Instructions = make([]CompiledInstruction, 0, len(instructions))
	for txIdx, instruction := range instructions {
		accounts = instruction.Accounts()
		accountIndex := make([]uint16, len(accounts))
		for idx, acc := range accounts {
			accountIndex[idx] = accountKeyIndex[acc.PublicKey]
		}
		data, err := instruction.Data()
		if err != nil {
			return nil, fmt.Errorf("unable to encode instructions [%d]: %w", txIdx, err)
		}
		message.Instructions = append(message.Instructions, CompiledInstruction{
			ProgramIDIndex: accountKeyIndex[instruction.ProgramID()],
			Accounts:       accountIndex,
			Data:           data,
		})
	}

	switch options.version {
	case MessageVersionV0:
		message.version = MessageVersionV0
	case MessageVersionV1, MessageVersionV2:
		message.version = options.version
		message.TransactionConfig = options.config
		// Fail early on the SIMD-0385 structural limits.
		limits := DefaultV1Limits()
		if options.v1Limits != nil {
			limits = *options.v1Limits
		}
		if err := message.sanitizeV1(limits); err != nil {
			return nil, fmt.Errorf("v%d transaction: %w", options.version-1, err)
		}
	}

	return &Transaction{
		Message: message,
	}, nil
}

type privateKeyGetter func(key PublicKey) *PrivateKey

// MarshalBinary encodes the transaction, with zeros for missing signatures. It
// fails for v2 when Signatures is set or there are more entries than signers.
func (tx *Transaction) MarshalBinary() ([]byte, error) {
	messageContent, err := tx.Message.MarshalBinary()
	if err != nil {
		return nil, fmt.Errorf("failed to encode tx.Message to binary: %w", err)
	}

	if err := tx.checkSignatureFields(); err != nil {
		return nil, err
	}
	if tx.Message.version == MessageVersionV2 {
		if numRequired := int(tx.Message.Header.NumRequiredSignatures); len(tx.typedSignatures) > numRequired {
			return nil, fmt.Errorf("v2 transaction: %d signatures but header requires %d", len(tx.typedSignatures), numRequired)
		}
		for _, sig := range tx.paddedTypedSignatures() {
			messageContent = sig.appendTo(messageContent)
		}
		return messageContent, nil
	}

	signatures := tx.Signatures
	if missing := int(tx.Message.Header.NumRequiredSignatures) - len(signatures); missing > 0 {
		// append zero-valued dummy signatures to the transaction, without them
		// the serialized transaction will be invalid.
		// reference: https://github.com/solana-labs/solana-web3.js/blob/4e9988cfc561f3ed11f4c5016a29090a61d129a8/src/transaction/versioned.ts#L36
		signatures = append(signatures, make([]Signature, missing)...)
	}

	if tx.Message.version == MessageVersionV1 {
		// V1: prefixed message, then exactly numRequiredSignatures signatures.
		if numRequired := int(tx.Message.Header.NumRequiredSignatures); len(signatures) > numRequired {
			return nil, fmt.Errorf("v1 transaction: %d signatures but header requires %d (the v1 wire format has no signature count)", len(signatures), numRequired)
		}
		binaryTx := make([]byte, 0, len(messageContent)+len(signatures)*64)
		binaryTx = append(binaryTx, messageContent...)
		for _, sig := range signatures {
			binaryTx = append(binaryTx, sig[:]...)
		}
		return binaryTx, nil
	}

	var signaturesCountBytes []byte
	bin.EncodeCompactU16Length(&signaturesCountBytes, len(signatures))

	binaryTx := make([]byte, 0, len(signaturesCountBytes)+len(signatures)*64+len(messageContent))
	binaryTx = append(binaryTx, signaturesCountBytes...)
	for _, sig := range signatures {
		binaryTx = append(binaryTx, sig[:]...)
	}

	binaryTx = append(binaryTx, messageContent...)
	return binaryTx, nil
}

func (tx Transaction) MarshalWithEncoder(encoder *bin.Encoder) error {
	out, err := tx.MarshalBinary()
	if err != nil {
		return err
	}
	return encoder.WriteBytes(out, false)
}

// UnmarshalWithDecoder decodes a transaction of any version. It leaves trailing
// bytes unread; TransactionFromBytes rejects them for v1 and v2.
func (tx *Transaction) UnmarshalWithDecoder(decoder *bin.Decoder) (err error) {
	// First byte: compact-u16 signature count (< 0x80) for legacy/v0, 0x81 for v1, 0x82 for v2.
	first, err := decoder.Peek(1)
	if err != nil {
		return fmt.Errorf("unable to peek transaction discriminator: %w", err)
	}
	tx.typedSignatures = nil
	if first[0] == messageVersionV1Prefix || first[0] == messageVersionV2Prefix {
		return tx.unmarshalV1(decoder)
	}
	if first[0]&messageVersionPrefix != 0 {
		return fmt.Errorf("invalid transaction discriminator: 0x%02x", first[0])
	}
	{
		numSignatures, err := decoder.ReadCompactU16()
		if err != nil {
			return fmt.Errorf("unable to read numSignatures: %w", err)
		}
		if numSignatures > decoder.Remaining()/64 {
			return fmt.Errorf("numSignatures %d is too large for remaining bytes %d", numSignatures, decoder.Remaining())
		}

		tx.Signatures = make([]Signature, numSignatures)
		for i := range numSignatures {
			_, err := decoder.Read(tx.Signatures[i][:])
			if err != nil {
				return fmt.Errorf("unable to read tx.Signatures[%d]: %w", i, err)
			}
		}
	}
	{
		err := tx.Message.UnmarshalWithDecoder(decoder)
		if err != nil {
			return fmt.Errorf("unable to decode tx.Message: %w", err)
		}
		// v1 or v2 message in a legacy/v0 envelope is malformed (upstream #566).
		if tx.Message.hasV1Layout() {
			return fmt.Errorf("invalid message version: v%d message in a legacy/v0 transaction envelope", tx.Message.version-1)
		}
	}
	return nil
}

// unmarshalV1 decodes a v1 or v2 transaction: message, then numRequiredSignatures signatures.
func (tx *Transaction) unmarshalV1(decoder *bin.Decoder) error {
	if err := tx.Message.UnmarshalWithDecoder(decoder); err != nil {
		return fmt.Errorf("unable to decode tx.Message: %w", err)
	}
	numSignatures := int(tx.Message.Header.NumRequiredSignatures)
	if numSignatures > len(tx.Message.AccountKeys) {
		return fmt.Errorf("v%d transaction: header requires %d signatures but only %d account keys", tx.Message.version-1, numSignatures, len(tx.Message.AccountKeys))
	}
	if tx.Message.version == MessageVersionV2 {
		tx.Signatures = nil
		typedSignatures := make([]TypedSignature, numSignatures)
		for i := range typedSignatures {
			if err := typedSignatures[i].unmarshal(decoder); err != nil {
				return fmt.Errorf("unable to read typed signature %d: %w", i, err)
			}
		}
		tx.typedSignatures = typedSignatures
		return nil
	}
	if numSignatures*64 > decoder.Remaining() {
		return fmt.Errorf("v1 transaction: header requires %d signatures (%d bytes) but only %d bytes remain", numSignatures, numSignatures*64, decoder.Remaining())
	}
	tx.Signatures = make([]Signature, numSignatures)
	for i := range tx.Signatures {
		if _, err := decoder.Read(tx.Signatures[i][:]); err != nil {
			return fmt.Errorf("unable to read tx.Signatures[%d]: %w", i, err)
		}
	}
	return nil
}

// PartialSign signs for the signers whose key the getter returns, keeps the
// other signatures, and returns tx.Signatures. For a v2 transaction it stores
// Ed25519 entries (see TypedSignatures) and returns nil, and so does Sign.
func (tx *Transaction) PartialSign(getter privateKeyGetter) (out []Signature, err error) {
	messageContent, err := tx.Message.MarshalBinary()
	if err != nil {
		return nil, fmt.Errorf("unable to encode message for signing: %w", err)
	}
	signerKeys := tx.Message.signerKeys()

	if tx.Message.version == MessageVersionV2 {
		typedSignatures := tx.paddedTypedSignatures()
		for i, key := range signerKeys {
			if privateKey := getter(key); privateKey != nil {
				s, err := privateKey.Sign(messageContent)
				if err != nil {
					return nil, fmt.Errorf("failed to sign with key %q: %w", key.String(), err)
				}
				typedSignatures[i] = TypedSignature{Signature: s[:]}
			}
		}
		tx.typedSignatures = typedSignatures
		return nil, nil
	}

	// Ensure that the transaction has the correct number of signatures initialized
	if len(tx.Signatures) == 0 {
		// Initialize the Signatures slice to the correct length if it's empty
		tx.Signatures = make([]Signature, len(signerKeys))
	} else if len(tx.Signatures) != len(signerKeys) {
		// Return an error if the current length of the Signatures slice doesn't match the expected number
		return nil, fmt.Errorf("invalid signatures length, expected %d, actual %d", len(signerKeys), len(tx.Signatures))
	}

	for i, key := range signerKeys {
		privateKey := getter(key)
		if privateKey != nil {
			s, err := privateKey.Sign(messageContent)
			if err != nil {
				return nil, fmt.Errorf("failed to signed with key %q: %w", key.String(), err)
			}
			// Directly assign the signature to the corresponding position in the transaction's signature slice
			tx.Signatures[i] = s
		}
	}
	return tx.Signatures, nil
}

// Sign is PartialSign for all signers: it fails, and signs nothing, when the
// getter has no key for one of them. It returns nil for a v2 transaction.
func (tx *Transaction) Sign(getter privateKeyGetter) (out []Signature, err error) {
	signerKeys := tx.Message.signerKeys()
	for _, key := range signerKeys {
		if getter(key) == nil {
			return nil, fmt.Errorf("signer key %q not found. Ensure all the signer keys are in the vault", key.String())
		}
	}
	return tx.PartialSign(getter)
}

func (tx *Transaction) EncodeTree(encoder *text.TreeEncoder) (int, error) {
	tx.EncodeToTree(encoder)
	return encoder.WriteString(encoder.Tree.String())
}

// String returns a human-readable string representation of the transaction data.
// To disable colors, set "github.com/gagliardetto/solana-go/text".DisableColors = true
func (tx *Transaction) String() string {
	buf := new(bytes.Buffer)
	_, err := tx.EncodeTree(text.NewTreeEncoder(buf, ""))
	if err != nil {
		panic(err)
	}
	return buf.String()
}

func (tx Transaction) ToBase64() (string, error) {
	out, err := tx.MarshalBinary()
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(out), nil
}

func (tx Transaction) MustToBase64() string {
	out, err := tx.ToBase64()
	if err != nil {
		panic(err)
	}
	return out
}

// EncodeToTree adds the signatures, the message and the decoded instructions to parent.
func (tx *Transaction) EncodeToTree(parent treeout.Branches) {
	parent.ParentFunc(func(txTree treeout.Branches) {
		signatures := tx.TypedSignatures()
		txTree.Child(fmt.Sprintf("Signatures[len=%v]", len(signatures))).ParentFunc(func(signaturesBranch treeout.Branches) {
			for _, sig := range signatures {
				encoded := base58.Encode(sig.Signature)
				if sig.Scheme != SignatureSchemeEd25519 {
					encoded = fmt.Sprintf("scheme %d: %s", sig.Scheme, encoded)
				}
				signaturesBranch.Child(encoded)
			}
		})

		txTree.Child("Message").ParentFunc(func(messageBranch treeout.Branches) {
			tx.Message.EncodeToTree(messageBranch)
		})
	})

	parent.Child(fmt.Sprintf("Instructions[len=%v]", len(tx.Message.Instructions))).ParentFunc(func(message treeout.Branches) {
		for _, inst := range tx.Message.Instructions {

			progKey, err := tx.ResolveProgramIDIndex(inst.ProgramIDIndex)
			if err == nil {
				accounts, err := inst.ResolveInstructionAccounts(&tx.Message)
				if err != nil {
					message.Child(fmt.Sprintf(text.RedBG("cannot ResolveInstructionAccounts: %s"), err))
					return
				}
				decodedInstruction, err := DecodeInstruction(progKey, accounts, inst.Data)
				if err == nil {
					if enToTree, ok := decodedInstruction.(text.EncodableToTree); ok {
						enToTree.EncodeToTree(message)
					} else {
						message.Child(spew.Sdump(decodedInstruction))
					}
				} else {
					message.Child(fmt.Sprintf(text.RedBG("cannot decode instruction for %s program: %s"), progKey, err)).
						Child(text.IndigoBG("Program") + ": " + text.Bold("<unknown>") + " " + text.ColorizeBG(progKey.String())).
						//
						ParentFunc(func(programBranch treeout.Branches) {
							programBranch.Child(text.Purple(text.Bold("Instruction")) + ": " + text.Bold("<unknown>")).
								//
								ParentFunc(func(instructionBranch treeout.Branches) {
									// Data of the instruction call:
									instructionBranch.Child(text.Sf("data[len=%v bytes]", len(inst.Data))).ParentFunc(func(paramsBranch treeout.Branches) {
										paramsBranch.Child(bin.FormatByteSlice(inst.Data))
									})

									// Accounts of the instruction call:
									instructionBranch.Child(text.Sf("accounts[len=%v]", len(accounts))).ParentFunc(func(accountsBranch treeout.Branches) {
										for i := range accounts {
											accountsBranch.Child(formatMeta(text.Sf("accounts[%v]", i), accounts[i]))
										}
									})
								})
						})
				}
			} else {
				message.Child(fmt.Sprintf(text.RedBG("cannot ResolveProgramIDIndex: %s"), err))
			}
		}
	})
}

func formatMeta(name string, meta *AccountMeta) string {
	if meta == nil {
		return text.Shakespeare(name) + ": " + "<nil>"
	}
	out := text.Shakespeare(name) + ": " + text.ColorizeBG(meta.PublicKey.String())
	out += " ["
	if meta.IsWritable {
		out += "WRITE"
	}
	if meta.IsSigner {
		if meta.IsWritable {
			out += ", "
		}
		out += "SIGN"
	}
	out += "] "
	return out
}

// VerifySignatures verifies all the signatures in the transaction, Ed25519 and
// ML-DSA-44, against the addresses of the signers.
func (tx *Transaction) VerifySignatures() error {
	msg, err := tx.Message.MarshalBinary()
	if err != nil {
		return err
	}

	signatures := tx.TypedSignatures()
	signers := tx.Message.Signers()

	if len(signers) != len(signatures) {
		return fmt.Errorf(
			"got %v signers, but %v signatures",
			len(signers),
			len(signatures),
		)
	}

	for i, sig := range signatures {
		if !sig.verify(signers[i], msg) {
			return fmt.Errorf("invalid signature by %s", signers[i].String())
		}
	}

	return nil
}

func (tx *Transaction) GetProgramIDs() (PublicKeySlice, error) {
	programIDs := make(PublicKeySlice, 0)
	for ixi, inst := range tx.Message.Instructions {
		progKey, err := tx.ResolveProgramIDIndex(inst.ProgramIDIndex)
		if err == nil {
			programIDs = append(programIDs, progKey)
		} else {
			return nil, fmt.Errorf("cannot resolve program ID for instruction %d: %w", ixi, err)
		}
	}
	return programIDs, nil
}

func (tx *Transaction) NumWriteableAccounts() int {
	return countWriteableAccounts(tx)
}

func (tx *Transaction) NumSigners() int {
	return countSigners(tx)
}

func countSigners(tx *Transaction) (count int) {
	if tx == nil {
		return -1
	}
	return tx.Message.Signers().Len()
}

func (tx *Transaction) NumReadonlyAccounts() int {
	return countReadonlyAccounts(tx)
}

func countReadonlyAccounts(tx *Transaction) (count int) {
	if tx == nil {
		return -1
	}
	return int(tx.Message.Header.NumReadonlyUnsignedAccounts) + int(tx.Message.Header.NumReadonlySignedAccounts)
}

func countWriteableAccounts(tx *Transaction) (count int) {
	if tx == nil {
		return -1
	}
	if !tx.Message.IsVersioned() {
		metas, err := tx.Message.AccountMetaList()
		if err != nil {
			return -1
		}
		for _, meta := range metas {
			if meta.IsWritable {
				count++
			}
		}
		return count
	}
	numStaticKeys := tx.Message.numStaticAccounts()
	h := tx.Message.Header
	numSig := int(h.NumRequiredSignatures)
	numWritableSigned := max(numSig-int(h.NumReadonlySignedAccounts), 0)
	numWritableUnsigned := max(numStaticKeys-numSig-int(h.NumReadonlyUnsignedAccounts), 0)
	count += numWritableSigned + numWritableUnsigned
	count += tx.Message.NumWritableLookups()
	return count
}

func (tx *Transaction) IsVote() bool {
	// is vote if any of the instructions are of the vote program
	for _, inst := range tx.Message.Instructions {
		progKey, err := tx.ResolveProgramIDIndex(inst.ProgramIDIndex)
		if err == nil {
			if progKey.Equals(VoteProgramID) {
				return true
			}
		}
	}
	return false
}
