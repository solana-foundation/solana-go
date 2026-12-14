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
	"crypto"
	crypto_rand "crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"errors"
	"fmt"
	"math"
	"os"
	"sort"

	"github.com/gagliardetto/solana-go/base58"
	"github.com/oasisprotocol/curve25519-voi/curve"
	"github.com/oasisprotocol/curve25519-voi/curve/scalar"
	voied25519 "github.com/oasisprotocol/curve25519-voi/primitives/ed25519"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type PrivateKey []byte

// IsValid returns whether the private key is valid.
func (k PrivateKey) IsValid() bool {
	_, err := ValidatePrivateKey(k)
	return err == nil
}

func (k PrivateKey) Validate() error {
	_, err := ValidatePrivateKey(k)
	return err
}

func MustPrivateKeyFromBase58(in string) PrivateKey {
	out, err := PrivateKeyFromBase58(in)
	if err != nil {
		panic(err)
	}
	return out
}

func PrivateKeyFromBase58(privkey string) (PrivateKey, error) {
	res, err := base58.Decode(privkey)
	if err != nil {
		return nil, err
	}
	if _, err := ValidatePrivateKey(res); err != nil {
		return nil, err
	}
	return res, nil
}

func ValidatePrivateKey(b []byte) (bool, error) {
	if len(b) != voied25519.PrivateKeySize {
		return false, fmt.Errorf("invalid private key size, expected %v, got %d", voied25519.PrivateKeySize, len(b))
	}

	// ed25519 private keys are seed(32) + public(32); ensure they match.
	derived := voied25519.NewKeyFromSeed(b[:voied25519.SeedSize])
	if !bytes.Equal(derived, b) {
		if !IsOnCurve(b[voied25519.SeedSize:]) {
			return false, errors.New("invalid private key: seed/public key mismatch (provided public key is NOT on the ed25519 curve)")
		}
		return false, errors.New("invalid private key: seed/public key mismatch")
	}
	return true, nil
}

func PrivateKeyFromSolanaKeygenFile(file string) (PrivateKey, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("read keygen file: %w", err)
	}
	return PrivateKeyFromSolanaKeygenFileBytes(content)
}

func PrivateKeyFromSolanaKeygenFileBytes(content []byte) (PrivateKey, error) {
	var values []byte
	err := json.Unmarshal(content, &values)
	if err != nil {
		return nil, fmt.Errorf("decode keygen file: %w", err)
	}
	// check private key length, should be 64 bytes (TODO: are private keys always 64 bytes?)
	if len(values) != 64 {
		return nil, fmt.Errorf("invalid private key length %d", len(values))
	}
	prk := PrivateKey([]byte(values))
	if _, err := ValidatePrivateKey(prk); err != nil {
		return nil, fmt.Errorf("invalid private key: %w", err)
	}
	return prk, nil
}

func (k PrivateKey) String() string {
	return base58.Encode(k)
}

func NewRandomPrivateKey() (PrivateKey, error) {
	pub, priv, err := voied25519.GenerateKey(crypto_rand.Reader)
	if err != nil {
		return nil, err
	}
	var publicKey PublicKey
	copy(publicKey[:], pub)
	return PrivateKey(priv), nil
}

func (k PrivateKey) Sign(payload []byte) (Signature, error) {
	if err := k.Validate(); err != nil {
		return Signature{}, err
	}
	p := voied25519.PrivateKey(k)
	signData, err := p.Sign(crypto_rand.Reader, payload, crypto.Hash(0))
	if err != nil {
		return Signature{}, err
	}

	var signature Signature
	copy(signature[:], signData)

	return signature, err
}

func (k PrivateKey) PublicKey() PublicKey {
	if err := k.Validate(); err != nil {
		panic(err)
	}

	p := voied25519.PrivateKey(k)
	pub := p.Public().(voied25519.PublicKey)

	var publicKey PublicKey
	copy(publicKey[:], pub)

	return publicKey
}

// ErrUninitializedSigner is returned by [Signer.Sign] and panicked by
// [Signer.PublicKey] when the [Signer] is nil or its zero value.
var ErrUninitializedSigner = errors.New("uninitialized signer")

// Signer holds a validated, pre-expanded Ed25519 signing key.
//
// Unlike [PrivateKey.Sign] and [PrivateKey.PublicKey], which re-validate the
// seed-to-public-key pairing on every call because [PrivateKey] is a mutable
// byte slice, Signer validates the key once in [NewSigner] and stores the
// expanded secret scalar, nonce prefix, and [PublicKey] in unexported value
// fields. Later mutations to the source [PrivateKey] slice do not affect a
// Signer.
//
// The zero value is not ready to use; construct one with [NewSigner] or
// [MustNewSigner]. A Signer is immutable after construction and safe for
// concurrent use by multiple goroutines.
type Signer struct {
	scalar    scalar.Scalar
	prefix    [32]byte
	publicKey PublicKey
	valid     bool
}

// NewSigner validates k with [PrivateKey.Validate] and returns an immutable
// [Signer] with pre-expanded Ed25519 key material. It returns the validation
// error if k does not have length [PrivateKeyLength] or if its seed and public
// key halves do not match.
func NewSigner(k PrivateKey) (*Signer, error) {
	if err := k.Validate(); err != nil {
		return nil, err
	}
	extsk := sha512.Sum512(k[:voied25519.SeedSize])
	defer clear(extsk[:])
	extsk[0] &= 248
	extsk[31] &= 127
	extsk[31] |= 64

	var s Signer
	if _, err := s.scalar.SetBits(extsk[:32]); err != nil {
		return nil, fmt.Errorf("expand ed25519 scalar: %w", err)
	}
	copy(s.prefix[:], extsk[32:])
	copy(s.publicKey[:], k[voied25519.SeedSize:])
	s.valid = true
	return &s, nil
}

// MustNewSigner is like [NewSigner] but panics if k is invalid.
func MustNewSigner(k PrivateKey) *Signer {
	s, err := NewSigner(k)
	if err != nil {
		panic(err)
	}
	return s
}

// PublicKey returns the cached [PublicKey] paired with s without re-deriving
// it from the seed. It panics with [ErrUninitializedSigner] if s is nil or the
// zero value.
func (s *Signer) PublicKey() PublicKey {
	if s == nil || !s.valid {
		panic(ErrUninitializedSigner)
	}
	return s.publicKey
}

// Sign signs payload with Ed25519 (RFC 8032), returning the same deterministic
// 64-byte [Signature] as [PrivateKey.Sign] without re-deriving the public key
// or re-hashing the seed. It returns [ErrUninitializedSigner] if s is nil or
// the zero value.
func (s *Signer) Sign(payload []byte) (Signature, error) {
	if s == nil || !s.valid {
		return Signature{}, ErrUninitializedSigner
	}

	var hashr [sha512.Size]byte
	h := sha512.New()
	_, _ = h.Write(s.prefix[:])
	_, _ = h.Write(payload)
	h.Sum(hashr[:0])

	var r scalar.Scalar
	if _, err := r.SetBytesModOrderWide(hashr[:]); err != nil {
		return Signature{}, fmt.Errorf("ed25519: reduce nonce scalar: %w", err)
	}

	var (
		R           curve.EdwardsPoint
		rCompressed curve.CompressedEdwardsY
	)
	rCompressed.SetEdwardsPoint(R.MulBasepoint(curve.ED25519_BASEPOINT_TABLE, &r))

	var hram [sha512.Size]byte
	h.Reset()
	_, _ = h.Write(rCompressed[:])
	_, _ = h.Write(s.publicKey[:])
	_, _ = h.Write(payload)
	h.Sum(hram[:0])

	var S scalar.Scalar
	if _, err := S.SetBytesModOrderWide(hram[:]); err != nil {
		return Signature{}, fmt.Errorf("ed25519: reduce challenge scalar: %w", err)
	}
	S.Mul(&S, &s.scalar)
	S.Add(&S, &r)

	var sig Signature
	copy(sig[:32], rCompressed[:])
	if err := S.ToBytes(sig[32:]); err != nil {
		return Signature{}, fmt.Errorf("ed25519: encode signature scalar: %w", err)
	}
	return sig, nil
}

// PK is a convenience alias for PublicKey
type PK = PublicKey

// done to keep verify the same as stdlib crypto/ed25519
var verifyOptsStdLib = &voied25519.Options{
	Verify: voied25519.VerifyOptionsStdLib,
}

func (p PublicKey) Verify(message []byte, signature Signature) bool {
	return voied25519.VerifyWithOptions(p[:], message, signature[:], verifyOptsStdLib)
}

type PublicKey [PublicKeyLength]byte

// PublicKeyFromBytes creates a PublicKey from a byte slice that must be 32 bytes long.
// NOTE: it will accept on- and off-curve pubkeys.
func PublicKeyFromBytes(in []byte) (out PublicKey) {
	byteCount := len(in)

	if byteCount != PublicKeyLength {
		panic(fmt.Errorf("invalid public key size, expected %v, got %d", PublicKeyLength, byteCount))
	}

	copy(out[:], in)
	return
}

// MPK is a convenience alias for MustPublicKeyFromBase58
func MPK(in string) PublicKey {
	return MustPublicKeyFromBase58(in)
}

func MustPublicKeyFromBase58(in string) PublicKey {
	out, err := PublicKeyFromBase58(in)
	if err != nil {
		panic(err)
	}
	return out
}

// PublicKeyFromBase58 creates a PublicKey from a base58 encoded string.
// NOTE: it will accept on- and off-curve pubkeys.
func PublicKeyFromBase58(in string) (out PublicKey, err error) {
	if err = base58.Decode32(in, (*[32]byte)(&out)); err != nil {
		// Fall back to the variable-length decoder to produce a more
		// informative error when the input decodes to a wrong-length value.
		val, decErr := base58.Decode(in)
		if decErr != nil {
			return out, fmt.Errorf("decode: %w", decErr)
		}
		if len(val) != PublicKeyLength {
			return out, fmt.Errorf("invalid length, expected %v, got %d", PublicKeyLength, len(val))
		}
		return out, fmt.Errorf("decode: %w", err)
	}
	return
}

func (p PublicKey) MarshalText() ([]byte, error) {
	buf := make([]byte, 0, base58.EncodedMaxLen32)
	return base58.AppendEncode32(buf, (*[32]byte)(&p)), nil
}

func (p *PublicKey) UnmarshalText(data []byte) error {
	return p.Set(string(data))
}

func (p PublicKey) MarshalJSON() ([]byte, error) {
	// Write directly into a JSON-quoted buffer. Base58 characters are all ASCII
	// and never contain JSON-escape characters, so we can skip json.Marshal.
	buf := make([]byte, 0, base58.EncodedMaxLen32+2)
	buf = append(buf, '"')
	buf = base58.AppendEncode32(buf, (*[32]byte)(&p))
	buf = append(buf, '"')
	return buf, nil
}

func (p *PublicKey) UnmarshalJSON(data []byte) (err error) {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	*p, err = PublicKeyFromBase58(s)
	if err != nil {
		return fmt.Errorf("invalid public key %q: %w", s, err)
	}
	return
}

// MarshalBSON implements the bson.Marshaler interface.
func (p PublicKey) MarshalBSON() ([]byte, error) {
	return bson.Marshal(p.String())
}

// UnmarshalBSON implements the bson.Unmarshaler interface.
func (p *PublicKey) UnmarshalBSON(data []byte) (err error) {
	var s string
	if err := bson.Unmarshal(data, &s); err != nil {
		return err
	}

	*p, err = PublicKeyFromBase58(s)
	if err != nil {
		return fmt.Errorf("invalid public key %q: %w", s, err)
	}
	return nil
}

// MarshalBSONValue implements the bson.ValueMarshaler interface.
func (p PublicKey) MarshalBSONValue() (bson.Type, []byte, error) {
	return bson.MarshalValue(p.String())
}

// UnmarshalBSONValue implements the bson.ValueUnmarshaler interface.
func (p *PublicKey) UnmarshalBSONValue(t bson.Type, data []byte) (err error) {
	var s string
	if err := bson.UnmarshalValue(t, data, &s); err != nil {
		return err
	}

	*p, err = PublicKeyFromBase58(s)
	if err != nil {
		return fmt.Errorf("invalid public key %q: %w", s, err)
	}
	return nil
}

func (p PublicKey) Equals(pb PublicKey) bool {
	return p == pb
}

// IsAnyOf checks if p is equals to any of the provided keys.
func (p PublicKey) IsAnyOf(keys ...PublicKey) bool {
	for _, k := range keys {
		if p.Equals(k) {
			return true
		}
	}
	return false
}

// ToPointer returns a pointer to the pubkey.
func (p PublicKey) ToPointer() *PublicKey {
	return &p
}

func (p PublicKey) Bytes() []byte {
	return []byte(p[:])
}

// Check if a `Pubkey` is on the voied25519 curve.
func (p PublicKey) IsOnCurve() bool {
	return IsOnCurve(p[:])
}

var zeroPublicKey = PublicKey{}

// IsZero returns whether the public key is zero.
// NOTE: the System Program public key is also zero.
func (p PublicKey) IsZero() bool {
	return p == zeroPublicKey
}

func (p *PublicKey) Set(s string) (err error) {
	*p, err = PublicKeyFromBase58(s)
	if err != nil {
		return fmt.Errorf("invalid public key %s: %w", s, err)
	}
	return
}

func (p PublicKey) String() string {
	return base58.Encode(p[:])
}

// Short returns a shortened pubkey string,
// only including the first n chars, ellipsis, and the last n characters.
// NOTE: this is ONLY for visual representation for humans,
// and cannot be used for anything else.
func (p PublicKey) Short(n int) string {
	return formatShortPubkey(n, p)
}

func formatShortPubkey(n int, pubkey PublicKey) string {
	str := pubkey.String()
	if n > (len(str)/2)-1 {
		n = (len(str) / 2) - 1
	}
	if n < 2 {
		n = 2
	}
	return str[:n] + "..." + str[len(str)-n:]
}

type PublicKeySlice []PublicKey

// UniqueAppend appends the provided pubkey only if it is not
// already present in the slice.
// Returns true when the provided pubkey wasn't already present.
func (slice *PublicKeySlice) UniqueAppend(pubkey PublicKey) bool {
	if !slice.Has(pubkey) {
		slice.Append(pubkey)
		return true
	}
	return false
}

func (slice *PublicKeySlice) Append(pubkeys ...PublicKey) {
	*slice = append(*slice, pubkeys...)
}

func (slice PublicKeySlice) Has(pubkey PublicKey) bool {
	for _, key := range slice {
		if key.Equals(pubkey) {
			return true
		}
	}
	return false
}

func (slice PublicKeySlice) Len() int {
	return len(slice)
}

func (slice PublicKeySlice) Less(i, j int) bool {
	return bytes.Compare(slice[i][:], slice[j][:]) < 0
}

func (slice PublicKeySlice) Swap(i, j int) {
	slice[i], slice[j] = slice[j], slice[i]
}

// Sort sorts the slice.
func (slice PublicKeySlice) Sort() {
	sort.Sort(slice)
}

// Dedupe returns a new slice with all duplicate pubkeys removed.
func (slice PublicKeySlice) Dedupe() PublicKeySlice {
	slice.Sort()
	deduped := make(PublicKeySlice, 0)
	for i := 0; i < len(slice); i++ {
		if i == 0 || !slice[i].Equals(slice[i-1]) {
			deduped = append(deduped, slice[i])
		}
	}
	return deduped
}

// Contains returns true if the slice contains the provided pubkey.
func (slice PublicKeySlice) Contains(pubkey PublicKey) bool {
	for _, key := range slice {
		if key.Equals(pubkey) {
			return true
		}
	}
	return false
}

// ContainsAll returns true if all the provided pubkeys are present in the slice.
func (slice PublicKeySlice) ContainsAll(pubkeys PublicKeySlice) bool {
	for _, pubkey := range pubkeys {
		if !slice.Contains(pubkey) {
			return false
		}
	}
	return true
}

// ContainsAny returns true if any of the provided pubkeys are present in the slice.
func (slice PublicKeySlice) ContainsAny(pubkeys ...PublicKey) bool {
	for _, pubkey := range pubkeys {
		if slice.Contains(pubkey) {
			return true
		}
	}
	return false
}

func (slice PublicKeySlice) ToBase58() []string {
	out := make([]string, len(slice))
	for i, pubkey := range slice {
		out[i] = pubkey.String()
	}
	return out
}

func (slice PublicKeySlice) ToBytes() [][]byte {
	out := make([][]byte, len(slice))
	for i, pubkey := range slice {
		out[i] = pubkey.Bytes()
	}
	return out
}

func (slice PublicKeySlice) ToPointers() []*PublicKey {
	out := make([]*PublicKey, len(slice))
	for i, pubkey := range slice {
		out[i] = pubkey.ToPointer()
	}
	return out
}

// Removed returns the elements that are present in `a` but not in `b`.
func (a PublicKeySlice) Removed(b PublicKeySlice) PublicKeySlice {
	var diff PublicKeySlice
	for _, pubkey := range a {
		if !b.Contains(pubkey) {
			diff = append(diff, pubkey)
		}
	}
	return diff.Dedupe()
}

// Added returns the elements that are present in `b` but not in `a`.
func (a PublicKeySlice) Added(b PublicKeySlice) PublicKeySlice {
	return b.Removed(a)
}

// Intersect returns the intersection of two PublicKeySlices, i.e. the elements
// that are in both PublicKeySlices.
// The returned PublicKeySlice is sorted and deduped.
func (prev PublicKeySlice) Intersect(next PublicKeySlice) PublicKeySlice {
	var intersect PublicKeySlice
	for _, pubkey := range prev {
		if next.Contains(pubkey) {
			intersect = append(intersect, pubkey)
		}
	}
	return intersect.Dedupe()
}

// Equals returns true if the two PublicKeySlices are equal (same order of same keys).
func (slice PublicKeySlice) Equals(other PublicKeySlice) bool {
	if len(slice) != len(other) {
		return false
	}
	for i, pubkey := range slice {
		if !pubkey.Equals(other[i]) {
			return false
		}
	}
	return true
}

// Same returns true if the two slices contain the same public keys,
// but not necessarily in the same order.
func (slice PublicKeySlice) Same(other PublicKeySlice) bool {
	if len(slice) != len(other) {
		return false
	}
	for _, pubkey := range slice {
		if !other.Contains(pubkey) {
			return false
		}
	}
	return true
}

// Split splits the slice into chunks of the specified size.
func (slice PublicKeySlice) Split(chunkSize int) []PublicKeySlice {
	divided := make([]PublicKeySlice, 0)
	if len(slice) == 0 || chunkSize < 1 {
		return divided
	}
	if len(slice) == 1 {
		return append(divided, slice)
	}

	for i := 0; i < len(slice); i += chunkSize {
		end := i + chunkSize

		if end > len(slice) {
			end = len(slice)
		}

		divided = append(divided, slice[i:end])
	}

	return divided
}

// Last returns the last element of the slice.
// Returns nil if the slice is empty.
func (slice PublicKeySlice) Last() *PublicKey {
	if len(slice) == 0 {
		return nil
	}
	return slice[len(slice)-1].ToPointer()
}

// First returns the first element of the slice.
// Returns nil if the slice is empty.
func (slice PublicKeySlice) First() *PublicKey {
	if len(slice) == 0 {
		return nil
	}
	return slice[0].ToPointer()
}

// GetAddedRemoved compares to the `next` pubkey slice, and returns
// two slices:
// - `added` is the slice of pubkeys that are present in `next` but NOT present in `previous`.
// - `removed` is the slice of pubkeys that are present in `previous` but are NOT present in `next`.
func (prev PublicKeySlice) GetAddedRemoved(next PublicKeySlice) (added PublicKeySlice, removed PublicKeySlice) {
	return next.Removed(prev), prev.Removed(next)
}

// GetAddedRemovedPubkeys accepts two slices of pubkeys (`previous` and `next`), and returns
// two slices:
// - `added` is the slice of pubkeys that are present in `next` but NOT present in `previous`.
// - `removed` is the slice of pubkeys that are present in `previous` but are NOT present in `next`.
func GetAddedRemovedPubkeys(previous PublicKeySlice, next PublicKeySlice) (added PublicKeySlice, removed PublicKeySlice) {
	added = make(PublicKeySlice, 0)
	removed = make(PublicKeySlice, 0)

	for _, prev := range previous {
		if !next.Has(prev) {
			removed = append(removed, prev)
		}
	}

	for _, nx := range next {
		if !previous.Has(nx) {
			added = append(added, nx)
		}
	}

	return
}

var nativeProgramIDs = PublicKeySlice{
	BPFLoaderProgramID,
	BPFLoaderDeprecatedProgramID,
	FeatureProgramID,
	ConfigProgramID,
	StakeProgramID,
	VoteProgramID,
	Secp256k1ProgramID,
	SystemProgramID,
	SysVarPubkey,
	SysVarClockPubkey,
	SysVarEpochRewardsPubkey,
	SysVarEpochSchedulePubkey,
	SysVarFeesPubkey,
	SysVarInstructionsPubkey,
	SysVarLastRestartSlotPubkey,
	SysVarRecentBlockHashesPubkey,
	SysVarRentPubkey,
	SysVarRewardsPubkey,
	SysVarSlotHashesPubkey,
	SysVarSlotHistoryPubkey,
	SysVarStakeHistoryPubkey,
}

// https://github.com/solana-labs/solana/blob/216983c50e0a618facc39aa07472ba6d23f1b33a/sdk/program/src/pubkey.rs#L372
func isNativeProgramID(key PublicKey) bool {
	return nativeProgramIDs.Has(key)
}

const (
	// Number of bytes in a pubkey.
	PublicKeyLength = 32
	// Maximum length of derived pubkey seed.
	MaxSeedLength = 32
	// Maximum number of seeds.
	MaxSeeds = 16
	// Number of bytes in a signature.
	SignatureLength = 64

	// Number of bytes in a private key.
	PrivateKeyLength = voied25519.PrivateKeySize

	// // Maximum string length of a base58 encoded pubkey.
	// MaxBase58Length = 44
)

// Ported from https://github.com/solana-labs/solana/blob/216983c50e0a618facc39aa07472ba6d23f1b33a/sdk/program/src/pubkey.rs#L159
func CreateWithSeed(base PublicKey, seed string, owner PublicKey) (PublicKey, error) {
	if len(seed) > MaxSeedLength {
		return PublicKey{}, ErrMaxSeedLengthExceeded
	}

	// Reject an owner whose trailing bytes equal the PDA marker, mirroring
	// solana-labs' Pubkey::create_with_seed. Without this an owner ending in
	// PDA_MARKER lets create_with_seed produce an address that collides with a
	// program-derived address for that owner.
	if marker := []byte(PDA_MARKER); len(owner) >= len(marker) &&
		bytes.Equal(owner[len(owner)-len(marker):], marker) {
		return PublicKey{}, ErrIllegalOwner
	}

	b := make([]byte, 0, 64+len(seed))
	b = append(b, base[:]...)
	b = append(b, seed[:]...)
	b = append(b, owner[:]...)
	hash := sha256.Sum256(b)
	return PublicKeyFromBytes(hash[:]), nil
}

const PDA_MARKER = "ProgramDerivedAddress"

var ErrMaxSeedLengthExceeded = errors.New("max seed length exceeded")

// ErrIllegalOwner is returned by CreateWithSeed when the owner ends with the
// program-derived-address marker, which is disallowed.
var ErrIllegalOwner = errors.New("provided owner is not allowed")

// Create a program address.
// Ported from https://github.com/solana-labs/solana/blob/216983c50e0a618facc39aa07472ba6d23f1b33a/sdk/program/src/pubkey.rs#L204
func CreateProgramAddress(seeds [][]byte, programID PublicKey) (PublicKey, error) {
	if len(seeds) > MaxSeeds {
		return PublicKey{}, ErrMaxSeedLengthExceeded
	}

	for _, seed := range seeds {
		if len(seed) > MaxSeedLength {
			return PublicKey{}, ErrMaxSeedLengthExceeded
		}
	}

	buf := []byte{}
	for _, seed := range seeds {
		buf = append(buf, seed...)
	}

	buf = append(buf, programID[:]...)
	buf = append(buf, []byte(PDA_MARKER)...)
	hash := sha256.Sum256(buf)

	if IsOnCurve(hash[:]) {
		return PublicKey{}, errors.New("invalid seeds; address must fall off the curve")
	}

	return PublicKeyFromBytes(hash[:]), nil
}

// Check if the provided `b` is on the ed25519 curve.
func IsOnCurve(b []byte) bool {
	if len(b) != voied25519.PublicKeySize {
		return false
	}
	var compressed curve.CompressedEdwardsY
	if _, err := compressed.SetBytes(b); err != nil {
		return false
	}
	var p curve.EdwardsPoint
	if _, err := p.SetCompressedY(&compressed); err != nil {
		return false
	}
	return true
}

// Find a valid program address and its corresponding bump seed.
func FindProgramAddress(seed [][]byte, programID PublicKey) (PublicKey, uint8, error) {
	var address PublicKey
	var err error
	bumpSeed := uint8(math.MaxUint8)
	for bumpSeed != 0 {
		// Build a fresh seed set each iteration instead of append(seed, ...):
		// appending onto the caller's slice can write into its backing array
		// (when it has spare capacity), corrupting the caller's data and causing
		// a data race when FindProgramAddress is called concurrently on shared
		// seeds.
		seeds := make([][]byte, len(seed), len(seed)+1)
		copy(seeds, seed)
		seeds = append(seeds, []byte{byte(bumpSeed)})

		address, err = CreateProgramAddress(seeds, programID)
		if err == nil {
			return address, bumpSeed, nil
		}
		bumpSeed--
	}
	return PublicKey{}, bumpSeed, errors.New("unable to find a valid program address")
}

func FindAssociatedTokenAddress(
	wallet PublicKey,
	mint PublicKey,
) (PublicKey, uint8, error) {
	return FindAssociatedTokenAddressWithProgram(
		wallet,
		mint,
		TokenProgramID,
	)
}

// FindAssociatedTokenAddressWithProgram returns the associated token account PDA
// for the provided wallet, mint, and token program.
func FindAssociatedTokenAddressWithProgram(
	wallet PublicKey,
	mint PublicKey,
	tokenProgram PublicKey,
) (PublicKey, uint8, error) {
	return findAssociatedTokenAddressAndBumpSeed(
		wallet,
		mint,
		tokenProgram,
		SPLAssociatedTokenAccountProgramID,
	)
}

func findAssociatedTokenAddressAndBumpSeed(
	walletAddress PublicKey,
	splTokenMintAddress PublicKey,
	tokenProgram PublicKey,
	programID PublicKey,
) (PublicKey, uint8, error) {
	return FindProgramAddress([][]byte{
		walletAddress[:],
		tokenProgram[:],
		splTokenMintAddress[:],
	},
		programID,
	)
}

// FindTokenMetadataAddress returns the token metadata program-derived address given a SPL token mint address.
func FindTokenMetadataAddress(mint PublicKey) (PublicKey, uint8, error) {
	seed := [][]byte{
		[]byte("metadata"),
		TokenMetadataProgramID[:],
		mint[:],
	}
	return FindProgramAddress(seed, TokenMetadataProgramID)
}

// Get the marketAuthority(PDA) from the Market Initialization
func GetAssociatedAuthority(programID PublicKey, marketAddr PublicKey) (PublicKey, uint8, error) {
	var address PublicKey
	var err error
	bumpSeed := uint8(0)
	endSeed := []byte{0, 0, 0, 0, 0, 0, 0}
	for bumpSeed < 100 {
		address, err = CreateProgramAddress([][]byte{marketAddr[:], {byte(bumpSeed)}, endSeed}, programID)
		if err == nil {
			return address, bumpSeed, nil
		}
		bumpSeed++
	}
	return PublicKey{}, bumpSeed, errors.New("unable to find a valid program address")
}
