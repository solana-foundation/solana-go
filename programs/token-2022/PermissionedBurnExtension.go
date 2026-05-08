package token2022

import (
	"encoding/binary"
	"errors"
	"fmt"

	ag_binary "github.com/gagliardetto/binary"
	ag_treeout "github.com/gagliardetto/treeout"
	ag_solanago "github.com/solana-foundation/solana-go/v2"
	ag_format "github.com/solana-foundation/solana-go/v2/text/format"
)

// PermissionedBurn sub-instruction IDs.
const (
	PermissionedBurn_Initialize uint8 = iota
	PermissionedBurn_Burn
	PermissionedBurn_BurnChecked
	PermissionedBurn_ConfidentialBurn
)

// PermissionedBurnExtension is the instruction wrapper for the PermissionedBurn extension (ID 46).
// Sub-instructions: Initialize, Burn, BurnChecked, ConfidentialBurn.
type PermissionedBurnExtension struct {
	SubInstruction uint8

	// For Initialize: the authority that has to sign every burn.
	Authority *ag_solanago.PublicKey `bin:"-"`

	// For Burn and BurnChecked: the amount of tokens to burn.
	Amount *uint64 `bin:"-"`

	// For BurnChecked: the expected decimals of the mint.
	Decimals *uint8 `bin:"-"`

	// For ConfidentialBurn: the new balance, the auditor ciphertexts and the proof offsets.
	ConfidentialBurnData *ConfidentialMintBurnBurnData `bin:"-"`

	// For Initialize:
	// [0] = [WRITE] mint - The mint to initialize.
	//
	// For Burn/BurnChecked/ConfidentialBurn:
	// [0] = [WRITE] source - The account to burn from.
	// [1] = [WRITE] mint - The token mint.
	// [2] = [SIGNER] permissionedBurnAuthority - The permissioned burn authority of the mint.
	// [3] = [] owner - The owner/delegate of the source account. Signs unless it is a multisig.
	// [4...] = [SIGNER] signers
	//
	// ConfidentialBurn has the instructions sysvar and the proof context accounts,
	// if any, between the mint and the permissioned burn authority.
	ag_solanago.AccountMetaSlice `bin:"-" borsh_skip:"true"`
}

func NewPermissionedBurnExtensionInstructionBuilder() *PermissionedBurnExtension {
	nd := &PermissionedBurnExtension{
		AccountMetaSlice: make(ag_solanago.AccountMetaSlice, 1),
	}
	return nd
}

// SetAuthority sets the authority that has to sign every burn. Initialize requires it.
func (inst *PermissionedBurnExtension) SetAuthority(authority ag_solanago.PublicKey) *PermissionedBurnExtension {
	inst.Authority = &authority
	return inst
}

// SetMintAccount sets the mint account of Initialize.
func (inst *PermissionedBurnExtension) SetMintAccount(mint ag_solanago.PublicKey) *PermissionedBurnExtension {
	inst.AccountMetaSlice[0] = ag_solanago.Meta(mint).WRITE()
	return inst
}

// GetMintAccount returns the mint account of any sub-instruction, or nil if it is not set.
func (inst *PermissionedBurnExtension) GetMintAccount() *ag_solanago.AccountMeta {
	switch inst.SubInstruction {
	case PermissionedBurn_Burn, PermissionedBurn_BurnChecked, PermissionedBurn_ConfidentialBurn:
		return inst.Get(1)
	}
	return inst.Get(0)
}

func (inst PermissionedBurnExtension) Build() *Instruction {
	return &Instruction{BaseVariant: ag_binary.BaseVariant{
		Impl:   &inst,
		TypeID: ag_binary.TypeIDFromUint8(Instruction_PermissionedBurnExtension),
	}}
}

func (inst PermissionedBurnExtension) ValidateAndBuild() (*Instruction, error) {
	if err := inst.Validate(); err != nil {
		return nil, err
	}
	return inst.Build(), nil
}

func (inst *PermissionedBurnExtension) Validate() error {
	if inst.GetMintAccount() == nil {
		return errors.New("accounts.Mint is not set")
	}
	// Only the burns can fail here: index 0 is the mint of Initialize.
	if inst.Get(0) == nil {
		return errors.New("accounts.Source is not set")
	}
	switch inst.SubInstruction {
	case PermissionedBurn_Initialize:
		if inst.Authority == nil {
			return errors.New("authority parameter is not set")
		}
		if inst.Authority.IsZero() {
			return errors.New("authority parameter must be non-zero")
		}
	case PermissionedBurn_Burn, PermissionedBurn_BurnChecked:
		if inst.Amount == nil {
			return errors.New("amount parameter is not set")
		}
		if inst.SubInstruction == PermissionedBurn_BurnChecked && inst.Decimals == nil {
			return errors.New("decimals parameter is not set")
		}
		if inst.Get(2) == nil {
			return errors.New("accounts.PermissionedBurnAuthority is not set")
		}
		if inst.Get(3) == nil {
			return errors.New("accounts.Owner is not set")
		}
		numSigners := len(inst.AccountMetaSlice) - 4
		if !inst.Get(3).IsSigner && numSigners == 0 {
			return errors.New("accounts.Signers is not set")
		}
		if numSigners > MAX_SIGNERS {
			return fmt.Errorf("too many signers; got %v, but max is 11", numSigners)
		}
	case PermissionedBurn_ConfidentialBurn:
		if inst.ConfidentialBurnData == nil {
			return errors.New("confidentialBurnData parameter is not set")
		}
	}
	return nil
}

func (inst *PermissionedBurnExtension) EncodeToTree(parent ag_treeout.Branches) {
	name := "Unknown"
	var labels []string
	switch inst.SubInstruction {
	case PermissionedBurn_Initialize:
		name, labels = "Initialize", []string{"mint"}
	case PermissionedBurn_Burn:
		name, labels = "Burn", []string{"source", "mint", "permissionedBurnAuthority", "owner"}
	case PermissionedBurn_BurnChecked:
		name, labels = "BurnChecked", []string{"source", "mint", "permissionedBurnAuthority", "owner"}
	case PermissionedBurn_ConfidentialBurn:
		// The proof locations decide which accounts follow the mint.
		name, labels = "ConfidentialBurn", []string{"source", "mint"}
	}
	parent.Child(ag_format.Program(ProgramName, ProgramID)).
		ParentFunc(func(programBranch ag_treeout.Branches) {
			programBranch.Child(ag_format.Instruction("PermissionedBurn." + name)).
				ParentFunc(func(instructionBranch ag_treeout.Branches) {
					instructionBranch.Child("Params").ParentFunc(func(paramsBranch ag_treeout.Branches) {
						switch inst.SubInstruction {
						case PermissionedBurn_Initialize:
							paramsBranch.Child(ag_format.Param("Authority", inst.Authority))
						case PermissionedBurn_Burn:
							paramsBranch.Child(ag_format.Param("Amount", *inst.Amount))
						case PermissionedBurn_BurnChecked:
							paramsBranch.Child(ag_format.Param("  Amount", *inst.Amount))
							paramsBranch.Child(ag_format.Param("Decimals", *inst.Decimals))
						case PermissionedBurn_ConfidentialBurn:
							paramsBranch.Child(ag_format.Param("Data", inst.ConfidentialBurnData))
						}
					})
					instructionBranch.Child("Accounts").ParentFunc(func(accountsBranch ag_treeout.Branches) {
						for i, account := range inst.AccountMetaSlice {
							label := fmt.Sprintf("[%d]", i)
							if i < len(labels) {
								label = labels[i]
							}
							accountsBranch.Child(ag_format.Meta(label, account))
						}
					})
				})
		})
}

func (obj PermissionedBurnExtension) MarshalWithEncoder(encoder *ag_binary.Encoder) (err error) {
	if err = encoder.WriteUint8(obj.SubInstruction); err != nil {
		return err
	}
	switch obj.SubInstruction {
	case PermissionedBurn_Initialize:
		if obj.Authority == nil {
			return errors.New("authority parameter is not set")
		}
		return encoder.WriteBytes(obj.Authority[:], false)
	case PermissionedBurn_Burn, PermissionedBurn_BurnChecked:
		if obj.Amount == nil {
			return errors.New("amount parameter is not set")
		}
		if err = encoder.WriteUint64(*obj.Amount, binary.LittleEndian); err != nil {
			return err
		}
		if obj.SubInstruction == PermissionedBurn_BurnChecked {
			if obj.Decimals == nil {
				return errors.New("decimals parameter is not set")
			}
			return encoder.WriteUint8(*obj.Decimals)
		}
	case PermissionedBurn_ConfidentialBurn:
		if obj.ConfidentialBurnData == nil {
			return errors.New("confidentialBurnData parameter is not set")
		}
		return encoder.WriteBytes(obj.ConfidentialBurnData.bytes(), false)
	}
	return nil
}

func (obj *PermissionedBurnExtension) UnmarshalWithDecoder(decoder *ag_binary.Decoder) (err error) {
	obj.SubInstruction, err = decoder.ReadUint8()
	if err != nil {
		return err
	}
	switch obj.SubInstruction {
	case PermissionedBurn_Initialize:
		v, err := decoder.ReadNBytes(32)
		if err != nil {
			return err
		}
		obj.Authority = ag_solanago.PublicKeyFromBytes(v).ToPointer()
		return rejectTrailingBytes(decoder)
	case PermissionedBurn_Burn, PermissionedBurn_BurnChecked:
		amount, err := decoder.ReadUint64(binary.LittleEndian)
		if err != nil {
			return err
		}
		obj.Amount = &amount
		if obj.SubInstruction == PermissionedBurn_BurnChecked {
			decimals, err := decoder.ReadUint8()
			if err != nil {
				return err
			}
			obj.Decimals = &decimals
		}
		return rejectTrailingBytes(decoder)
	case PermissionedBurn_ConfidentialBurn:
		data, err := decoder.ReadNBytes(decoder.Remaining())
		if err != nil {
			return err
		}
		obj.ConfidentialBurnData = new(ConfidentialMintBurnBurnData)
		return obj.ConfidentialBurnData.UnmarshalBinary(data)
	}
	return nil
}

// rejectTrailingBytes reports data left after a sub-instruction whose length the program checks.
func rejectTrailingBytes(decoder *ag_binary.Decoder) error {
	if n := decoder.Remaining(); n != 0 {
		return fmt.Errorf("instruction data has %d trailing bytes", n)
	}
	return nil
}

// NewInitializePermissionedBurnInstruction creates an instruction to initialize the permissioned burn extension.
//
// Deprecated: use [NewInitializePermissionedBurnConfigInstruction]. This one leaves the authority unset,
// and the instruction is invalid without it.
func NewInitializePermissionedBurnInstruction(
	mint ag_solanago.PublicKey,
) *PermissionedBurnExtension {
	inst := NewPermissionedBurnExtensionInstructionBuilder()
	inst.SubInstruction = PermissionedBurn_Initialize
	inst.SetMintAccount(mint)
	return inst
}

// NewInitializePermissionedBurnConfigInstruction creates an instruction to initialize the permissioned burn extension.
// The mint comes first, then the authority that has to sign every burn.
func NewInitializePermissionedBurnConfigInstruction(mint, authority ag_solanago.PublicKey) *PermissionedBurnExtension {
	return NewInitializePermissionedBurnInstruction(mint).SetAuthority(authority)
}

// NewPermissionedBurnInstruction creates an instruction to burn tokens with the signature of the
// permissioned burn authority. The program rejects the standard Burn while the mint has one.
func NewPermissionedBurnInstruction(
	source ag_solanago.PublicKey,
	mint ag_solanago.PublicKey,
	permissionedBurnAuthority ag_solanago.PublicKey,
	owner ag_solanago.PublicKey,
	multisigSigners []ag_solanago.PublicKey,
	amount uint64,
) *PermissionedBurnExtension {
	accounts, signers := confidentialAuthorityAccounts(ag_solanago.AccountMetaSlice{
		ag_solanago.Meta(source).WRITE(),
		ag_solanago.Meta(mint).WRITE(),
		ag_solanago.Meta(permissionedBurnAuthority).SIGNER(),
	}, owner, multisigSigners)
	return &PermissionedBurnExtension{
		SubInstruction:   PermissionedBurn_Burn,
		Amount:           &amount,
		AccountMetaSlice: append(accounts, signers...),
	}
}

// NewPermissionedBurnCheckedInstruction is [NewPermissionedBurnInstruction] with a check of the
// mint decimals. The program rejects the standard BurnChecked while the mint has a permissioned
// burn authority.
func NewPermissionedBurnCheckedInstruction(
	source ag_solanago.PublicKey,
	mint ag_solanago.PublicKey,
	permissionedBurnAuthority ag_solanago.PublicKey,
	owner ag_solanago.PublicKey,
	multisigSigners []ag_solanago.PublicKey,
	amount uint64,
	decimals uint8,
) *PermissionedBurnExtension {
	inst := NewPermissionedBurnInstruction(source, mint, permissionedBurnAuthority, owner, multisigSigners, amount)
	inst.SubInstruction = PermissionedBurn_BurnChecked
	inst.Decimals = &decimals
	return inst
}
