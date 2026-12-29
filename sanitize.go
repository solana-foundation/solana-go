package solana

import (
	"errors"
	"fmt"
)

// sanitizeError represents a message or transaction validation error.
type sanitizeError struct {
	msg string
}

func (e *sanitizeError) Error() string {
	return e.msg
}

func newSanitizeError(format string, args ...any) error {
	return &sanitizeError{msg: fmt.Sprintf(format, args...)}
}

// IsSanitizeError reports whether err is a sanitization validation error.
func IsSanitizeError(err error) bool {
	var se *sanitizeError
	return errors.As(err, &se)
}

// maxAccountKeys is the maximum number of accounts a message can reference.
// Account indices are encoded as u8, so the limit is 256.
const maxAccountKeys = 256

// V1Limits holds the SIMD-0385 runtime policy limits that Sanitize applies to
// v1 and v2 messages: the maximum number of required signatures, account
// addresses, and instructions. Legacy and v0 messages ignore them.
//
// These are cluster policy rather than wire-format rules, so they can change
// behind a feature gate. SIMD-0596 (Draft) would raise MaxAddresses to 96 for
// v1 only, and solana-sdk #1007 moved these checks out of the Rust parsers into
// the runtime. Callers that track the cluster's limits can pass their own
// values to SanitizeWithV1Limits; everyone else should use DefaultV1Limits.
// Raising a limit does not make a cluster accept the message: use a raised
// limit only after the target cluster has activated the matching feature.
//
// The limits never relax the wire format. A v1 message carries at most 255
// addresses and 255 instructions however large a limit is, and every other
// structural check still applies. Neither the limits nor Sanitize compare the
// serialized size with MaxTransactionSizeV1; the cluster enforces that.
//
// Each field is an ordinary maximum count. The zero value rejects every v1
// message, and so does a zero MaxSignatures or MaxAddresses alone, because
// every v1 message has a fee payer. A zero MaxInstructions still accepts a
// message with no instructions.
type V1Limits struct {
	// MaxSignatures is the maximum number of required signatures.
	MaxSignatures int
	// MaxAddresses is the maximum number of account addresses.
	MaxAddresses int
	// MaxInstructions is the maximum number of instructions.
	MaxInstructions int
}

// DefaultV1Limits returns the SIMD-0385 limits: MaxSignaturesV1,
// MaxAddressesV1, and MaxInstructionsV1. Sanitize uses these.
func DefaultV1Limits() V1Limits {
	return V1Limits{
		MaxSignatures:   MaxSignaturesV1,
		MaxAddresses:    MaxAddressesV1,
		MaxInstructions: MaxInstructionsV1,
	}
}

// Sanitize validates the structural integrity of a Message.
// V1 and v2 messages are checked against DefaultV1Limits.
// Ported from solana-sdk/message legacy.rs, v0/mod.rs sanitize() and v1 validate().
func (m *Message) Sanitize() error {
	return m.SanitizeWithV1Limits(DefaultV1Limits())
}

// SanitizeWithV1Limits is Sanitize with caller-supplied v1 policy limits.
// The limits apply only to v1 and v2 messages; every other v1 check (wire-format
// counts, duplicate addresses, heap size, address table lookups, header and
// index bounds) and all legacy and v0 checks are unchanged.
func (m *Message) SanitizeWithV1Limits(limits V1Limits) error {
	switch m.version {
	case MessageVersionV1, MessageVersionV2:
		return m.sanitizeV1(limits)
	case MessageVersionV0:
		return m.sanitizeV0()
	default:
		return m.sanitizeLegacy()
	}
}

// sanitizeHeader checks the header against the number of static keys.
func (m *Message) sanitizeHeader(numStaticKeys int, keysLabel string) error {
	// Signing area and read-only non-signing area should not overlap.
	if int(m.Header.NumRequiredSignatures)+int(m.Header.NumReadonlyUnsignedAccounts) > numStaticKeys {
		return newSanitizeError("header references more accounts than available: required_signatures(%d) + readonly_unsigned(%d) > %s(%d)",
			m.Header.NumRequiredSignatures, m.Header.NumReadonlyUnsignedAccounts, keysLabel, numStaticKeys)
	}
	// There should be at least 1 RW fee-payer account.
	if m.Header.NumReadonlySignedAccounts >= m.Header.NumRequiredSignatures {
		return newSanitizeError("no writable signer: readonly_signed(%d) >= required_signatures(%d)",
			m.Header.NumReadonlySignedAccounts, m.Header.NumRequiredSignatures)
	}
	return nil
}

// sanitizeInstructions checks program and account indices against the given bounds.
func (m *Message) sanitizeInstructions(maxProgramIdx, maxAccountIdx int, programErr string) error {
	for i, ci := range m.Instructions {
		if int(ci.ProgramIDIndex) > maxProgramIdx {
			return newSanitizeError("instruction %d: program_id_index %d "+programErr, i, ci.ProgramIDIndex, maxProgramIdx)
		}
		// A program cannot be the payer.
		if ci.ProgramIDIndex == 0 {
			return newSanitizeError("instruction %d: program_id_index cannot be 0 (fee payer)", i)
		}
		for _, ai := range ci.Accounts {
			if int(ai) > maxAccountIdx {
				return newSanitizeError("instruction %d: account index %d out of bounds (max %d)", i, ai, maxAccountIdx)
			}
		}
	}
	return nil
}

func (m *Message) sanitizeLegacy() error {
	numKeys := len(m.AccountKeys)
	if err := m.sanitizeHeader(numKeys, "account_keys"); err != nil {
		return err
	}
	return m.sanitizeInstructions(numKeys-1, numKeys-1, "out of bounds (max %d)")
}

func (m *Message) sanitizeV0() error {
	numStaticKeys := len(m.AccountKeys)
	if err := m.sanitizeHeader(numStaticKeys, "static_keys"); err != nil {
		return err
	}

	// Count dynamic keys from address table lookups.
	numDynamicKeys := 0
	for _, lookup := range m.AddressTableLookups {
		numLookupIndexes := len(lookup.WritableIndexes) + len(lookup.ReadonlyIndexes)
		// Each lookup table must be used to load at least one account.
		if numLookupIndexes == 0 {
			return newSanitizeError("address table lookup for %s loads no accounts", lookup.AccountKey)
		}
		numDynamicKeys += numLookupIndexes
	}

	if numStaticKeys == 0 {
		return newSanitizeError("message has no account keys")
	}

	// The combined number of static and dynamic account keys must be <= 256
	// since account indices are encoded as u8.
	totalKeys := numStaticKeys + numDynamicKeys
	if totalKeys > maxAccountKeys {
		return newSanitizeError("total account keys %d exceeds maximum %d", totalKeys, maxAccountKeys)
	}

	// Program IDs must be in static keys only (not from lookup tables).
	return m.sanitizeInstructions(numStaticKeys-1, totalKeys-1, "exceeds static keys (max %d)")
}

// sanitizeV1 validates a V1 (SIMD-0385) message against the given policy limits.
// Ported from solana-sdk message/src/versions/v1/message.rs validate() (+ #699 heap bounds).
func (m *Message) sanitizeV1(limits V1Limits) error {
	if len(m.AddressTableLookups) > 0 {
		return newSanitizeError("v%d messages do not support address table lookups (got %d)", m.version-1, len(m.AddressTableLookups))
	}
	if int(m.Header.NumRequiredSignatures) > limits.MaxSignatures {
		return newSanitizeError("too many signatures: required_signatures(%d) > max %d", m.Header.NumRequiredSignatures, limits.MaxSignatures)
	}
	if len(m.Instructions) > limits.MaxInstructions {
		return newSanitizeError("too many instructions: %d > max %d", len(m.Instructions), limits.MaxInstructions)
	}
	numKeys := len(m.AccountKeys)
	if numKeys > limits.MaxAddresses {
		return newSanitizeError("too many addresses: %d > max %d", numKeys, limits.MaxAddresses)
	}
	// The wire format stores both counts in one byte whatever the policy
	// limits are. These run after the policy checks, so the default limits
	// keep reporting the policy error first.
	if len(m.Instructions) > maxV1WireCount {
		return newSanitizeError("too many instructions: %d > wire limit %d", len(m.Instructions), maxV1WireCount)
	}
	if numKeys > maxV1WireCount {
		return newSanitizeError("too many addresses: %d > wire limit %d", numKeys, maxV1WireCount)
	}
	if err := m.sanitizeHeader(numKeys, "account_keys"); err != nil {
		return err
	}
	if m.HasDuplicates() {
		return newSanitizeError("duplicate addresses found in message")
	}
	// Invalid mask bits only exist on the wire and are rejected by UnmarshalV1.
	if hs := m.TransactionConfig.HeapSize; hs != nil {
		if *hs%1024 != 0 {
			return newSanitizeError("heap size %d is not a multiple of 1024", *hs)
		}
		if *hs < MinHeapSizeV1 || *hs > MaxHeapSizeV1 {
			return newSanitizeError("heap size %d out of bounds [%d, %d]", *hs, MinHeapSizeV1, MaxHeapSizeV1)
		}
	}
	if numKeys == 0 {
		return newSanitizeError("message has no account keys")
	}
	for i, ci := range m.Instructions {
		if len(ci.Accounts) > maxV1WireCount {
			return newSanitizeError("instruction %d: too many accounts (%d), max %d", i, len(ci.Accounts), maxV1WireCount)
		}
		if len(ci.Data) > maxV1InstructionDataLen {
			return newSanitizeError("instruction %d: data too large (%d bytes), max %d", i, len(ci.Data), maxV1InstructionDataLen)
		}
	}
	return m.sanitizeInstructions(numKeys-1, numKeys-1, "out of bounds (max %d)")
}

// HasDuplicates checks if the message has duplicate account keys.
// Uses O(n^2) comparison but requires no heap allocation, which is faster
// for the typically small number of accounts in a message.
// Ported from solana-sdk/message/legacy.rs has_duplicates().
func (m *Message) HasDuplicates() bool {
	keys := m.AccountKeys
	for i := 1; i < len(keys); i++ {
		for j := i; j < len(keys); j++ {
			if keys[i-1].Equals(keys[j]) {
				return true
			}
		}
	}
	return false
}

// Sanitize validates the structural integrity of a Transaction.
// It checks that the signature count matches the message header and
// that the message itself is valid. V1 and v2 messages are checked against
// DefaultV1Limits. A v2 transaction can have at most 8192 bytes; a cluster
// without SIMD-0742 accepts only 4096.
// Ported from solana-sdk/transaction: lib.rs and versioned/mod.rs sanitize().
func (tx *Transaction) Sanitize() error {
	return tx.SanitizeWithV1Limits(DefaultV1Limits())
}

// SanitizeWithV1Limits is Sanitize with caller-supplied v1 policy limits.
// See Message.SanitizeWithV1Limits.
func (tx *Transaction) SanitizeWithV1Limits(limits V1Limits) error {
	if err := tx.checkSignatureFields(); err != nil {
		return err
	}
	numSigs := len(tx.Signatures)
	if tx.Message.version == MessageVersionV2 {
		numSigs = len(tx.typedSignatures)
	}
	numRequired := int(tx.Message.Header.NumRequiredSignatures)
	numStaticKeys := len(tx.Message.AccountKeys)

	// Signature count must exactly match num_required_signatures.
	if numRequired > numSigs {
		return newSanitizeError("not enough signatures: required %d, got %d", numRequired, numSigs)
	}
	if numRequired < numSigs {
		return newSanitizeError("too many signatures: required %d, got %d", numRequired, numSigs)
	}

	// Signatures must not exceed static account keys count
	// (signatures are verified before lookup keys are loaded).
	if numSigs > numStaticKeys {
		return newSanitizeError("more signatures (%d) than static account keys (%d)", numSigs, numStaticKeys)
	}

	if err := tx.Message.SanitizeWithV1Limits(limits); err != nil {
		return err
	}
	if tx.Message.version == MessageVersionV2 {
		size := tx.Message.sizeV1()
		for _, sig := range tx.typedSignatures {
			size += len(sig.appendTo(nil))
		}
		if size > maxTransactionSizeV2 {
			return newSanitizeError("v2 transaction: %d bytes, max %d", size, maxTransactionSizeV2)
		}
	}
	return nil
}

// VerifyWithResults verifies each signature independently and returns
// a per-signature boolean result.
// Ported from solana-sdk/transaction/lib.rs verify_with_results().
func (tx *Transaction) VerifyWithResults() ([]bool, error) {
	msg, err := tx.Message.MarshalBinary()
	if err != nil {
		return nil, err
	}

	signatures := tx.TypedSignatures()
	results := make([]bool, len(signatures))
	for i, sig := range signatures {
		if i < len(tx.Message.AccountKeys) {
			results[i] = sig.verify(tx.Message.AccountKeys[i], msg)
		}
	}
	return results, nil
}

// isAdvanceNonceInstructionData checks if the instruction data starts with
// the AdvanceNonceAccount discriminant (u32 LE value 4).
func isAdvanceNonceInstructionData(data []byte) bool {
	return len(data) >= 4 && data[0] == 4 && data[1] == 0 && data[2] == 0 && data[3] == 0
}

// nonceAdvanceInstruction returns the first instruction if it is a
// System Program AdvanceNonceAccount instruction, or nil otherwise.
func (tx *Transaction) nonceAdvanceInstruction() *CompiledInstruction {
	if len(tx.Message.Instructions) == 0 {
		return nil
	}
	ix := &tx.Message.Instructions[0]

	// Check that the program is the System Program.
	if int(ix.ProgramIDIndex) >= len(tx.Message.AccountKeys) {
		return nil
	}
	if !tx.Message.AccountKeys[ix.ProgramIDIndex].Equals(SystemProgramID) {
		return nil
	}
	if !isAdvanceNonceInstructionData(ix.Data) {
		return nil
	}
	return ix
}

// UsesDurableNonce checks whether this transaction uses a durable nonce
// by inspecting the first instruction. Returns true if the first instruction
// is a System Program AdvanceNonceAccount instruction.
// Ported from solana-sdk/transaction: uses_durable_nonce().
func (tx *Transaction) UsesDurableNonce() bool {
	return tx.nonceAdvanceInstruction() != nil
}

// GetNonceAccount returns the public key of the nonce account if this
// transaction uses a durable nonce. The nonce account is the first account
// of the first instruction (the AdvanceNonceAccount instruction).
// Returns the zero PublicKey and false if this is not a nonce transaction.
func (tx *Transaction) GetNonceAccount() (PublicKey, bool) {
	ix := tx.nonceAdvanceInstruction()
	if ix == nil {
		return PublicKey{}, false
	}
	if len(ix.Accounts) == 0 {
		return PublicKey{}, false
	}
	nonceAccountIdx := ix.Accounts[0]
	if int(nonceAccountIdx) >= len(tx.Message.AccountKeys) {
		return PublicKey{}, false
	}
	return tx.Message.AccountKeys[nonceAccountIdx], true
}
