# Solana SDK library for Go

[![GoDoc](https://pkg.go.dev/badge/github.com/gagliardetto/solana-go?status.svg)](https://pkg.go.dev/github.com/gagliardetto/solana-go?tab=doc)
[![GitHub tag (latest SemVer pre-release)](https://img.shields.io/github/v/tag/gagliardetto/solana-go?include_prereleases&label=release-tag)](https://github.com/gagliardetto/solana-go/releases)
[![Build Status](https://github.com/gagliardetto/solana-go/workflows/tests/badge.svg?branch=main)](https://github.com/gagliardetto/solana-go/actions?query=branch%3Amain)
[![Lint Status](https://github.com/gagliardetto/solana-go/workflows/lint/badge.svg?branch=main)](https://github.com/gagliardetto/solana-go/actions?query=branch%3Amain+workflow%3Alint)
[![TODOs](https://badgen.net/https/api.tickgit.com/badgen/github.com/gagliardetto/solana-go/main)](https://www.tickgit.com/browse?repo=github.com/gagliardetto/solana-go&branch=main)
[![Go Report Card](https://goreportcard.com/badge/github.com/gagliardetto/solana-go)](https://goreportcard.com/report/github.com/gagliardetto/solana-go)

Go library to interface with Solana JSON RPC and WebSocket interfaces.

More contracts to come.

**If you're using/developing Solana programs written in [Anchor Framework](https://github.com/coral-xyz/anchor), you can use [anchor-go](https://github.com/gagliardetto/anchor-go) to generate Golang clients**

<div align="center">
    <img src="https://user-images.githubusercontent.com/15271561/128235229-1d2d9116-23bb-464e-b2cc-8fb6355e3b55.png" margin="auto" height="175"/>
</div>

## Contents

- [Solana SDK library for Go](#solana-sdk-library-for-go)
  - [Contents](#contents)
  - [Features](#features)
  - [Current development status](#current-development-status)
  - [Note](#note)
  - [Requirements](#requirements)
  - [Installation](#installation)
  - [Pretty-Print transactions/instructions](#pretty-print-transactionsinstructions)
  - [SendAndConfirmTransaction](#sendandconfirmtransaction)
    - [Durable nonce transactions](#durable-nonce-transactions)
  - [Address Lookup Tables](#address-lookup-tables)
  - [V1 Transactions (SIMD-0385)](#v1-transactions-simd-0385)
  - [V2 Transactions (SIMD-0759, experimental)](#v2-transactions-simd-0759-experimental)
  - [Parse/decode an instruction from a transaction](#parsedecode-an-instruction-from-a-transaction)
  - [Inspect all instructions of a confirmed transaction](#inspect-all-instructions-of-a-confirmed-transaction)
  - [Borsh encoding/decoding](#borsh-encodingdecoding)
  - [ZSTD account data encoding](#zstd-account-data-encoding)
  - [Working with rate-limited RPC providers](#working-with-rate-limited-rpc-providers)
  - [Custom Headers for authenticating with RPC providers](#custom-headers-for-authenticating-with-rpc-providers)
  - [Timeouts and Custom HTTP Clients](#timeouts-and-custom-http-clients)
  - [Examples](#examples)
    - [Create account (wallet)](#create-account-wallet)
    - [Load/parse private and public keys](#loadparse-private-and-public-keys)
    - [Transfer Sol from one wallet to another wallet](#transfer-sol-from-one-wallet-to-another-wallet)
  - [RPC Methods](#rpc-methods)
  - [WebSocket Subscriptions](#websocket-subscriptions)
  - [About v2](#about-v2)
  - [Contributing](#contributing)
  - [License](#license)
  - [Credits](#credits)

## Features

- [x] [Full JSON RPC API](#rpc-usage-examples)
- [x] Full WebSocket JSON streaming API
- [ ] Wallet, account, and keys management
- [ ] Clients for native programs
  - [x] [system](/programs/system)
  - [ ] config
  - [ ] stake
  - [ ] vote
  - [x] BPF Loader
  - [x] [compute-budget](/programs/compute-budget) (for [V1 transactions](#v1-transactions-simd-0385) use the inline `solana.TransactionConfig` instead)
  - [ ] Secp256k1
- [ ] Clients for Solana Program Library (SPL)
  - [x] [SPL token](/programs/token)
  - [x] [associated-token-account](/programs/associated-token-account)
  - [x] memo
  - [ ] name-service
  - [ ] ...
- [x] [Metaplex](https://github.com/gagliardetto/metaplex-go):
  - [x] auction
  - [x] metaplex
  - [x] token-metadata
  - [x] token-vault
  - [x] nft-candy-machine
- [ ] More programs

## Current development status

`solana-go` ships from two parallel branches:

- **`main` (v1) — recommended default.** Backward-compatible improvements only.
- **`v2` — opt-in.** Same content as `main` plus breaking API cleanups. See [About v2](#about-v2) below.

The latest version of each line is on the [releases page](https://github.com/solana-foundation/solana-go/releases).

Most users should stay on v1. Only choose v2 if you specifically want the changes listed in [About v2](#about-v2).

The RPC and WS client implementation is based on the [Solana RPC API documentation](https://solana.com/docs/rpc).

## Note

- solana-go is in active development, so all APIs are subject to change.
- This code is unaudited. Use at your own risk.

## Requirements

- Go 1.26 or later

## Installation

```bash
$ cd my-project
$ go get github.com/gagliardetto/solana-go@latest
```

> Looking for v2? See [About v2](#about-v2).

## Pretty-Print transactions/instructions

![pretty-printed](https://user-images.githubusercontent.com/15271561/136708519-399c9498-3d20-48d6-89fa-bdf43aac6d83.png)

Instructions can be pretty-printed with the `String()` method on a `Transaction`:

```go
tx, err := solana.NewTransaction(
  []solana.Instruction{
    system.NewTransferInstruction(
      amount,
      accountFrom.PublicKey(),
      accountTo,
    ).Build(),
  },
  recent.Value.Blockhash,
  solana.TransactionPayer(accountFrom.PublicKey()),
)

...

// Pretty print the transaction:
fmt.Println(tx.String())
// OR you can choose a destination and a title:
// tx.EncodeTree(text.NewTreeEncoder(os.Stdout, "Transfer SOL"))
```

## SendAndConfirmTransaction

The `github.com/gagliardetto/solana-go/rpc/sendAndConfirmTransaction` package sends a transaction and waits until it reaches a commitment level, or until it can no longer land (for a complete example: [see here](#transfer-sol-from-one-wallet-to-another-wallet)). It is built on the `confirmation` package, a port of `@solana/transaction-confirmation` from the [Solana Kit](https://github.com/anza-xyz/kit).

A transaction that uses a recent blockhash expires once the block height passes the `LastValidBlockHeight` that `GetLatestBlockhash` returns with the blockhash:

```go
recent, err := rpcClient.GetLatestBlockhash(ctx, rpc.CommitmentConfirmed)
if err != nil {
  panic(err)
}
// Build the transaction with recent.Value.Blockhash and sign it, then:
sig, err := confirm.SendAndConfirmTransactionWithBlockhashLifetime(
  ctx,
  rpcClient,
  wsClient,
  tx,
  recent.Value.LastValidBlockHeight,
  rpc.CommitmentConfirmed,
  rpc.TransactionOpts{},
)
var txErr *confirmation.TransactionError
switch {
case err == nil:
  fmt.Println("confirmed:", sig)
case errors.Is(err, confirmation.ErrBlockHeightExceeded):
  // The blockhash expired before the transaction landed. At the confirmed or
  // finalized commitment it can no longer land, so it is safe to sign it
  // again with a new blockhash.
case errors.As(err, &txErr):
  // The transaction landed, but it failed. txErr.Err holds the reason.
default:
  panic(err)
}
```

Any other error, including a canceled context, means that the outcome is unknown: check the signature status before you sign the transaction again. Before it reports an expired blockhash, the helper reads the signature status until it is conclusive, because the transaction can still land in the block at which the expiry is seen. The recent status cache answers this, so it works on every RPC node, with or without transaction history.

When the commitment is below finalized and `PreflightCommitment` is empty, the transaction is simulated at the same commitment, as in the Kit. `RequestAndConfirmAirdrop` requests an airdrop on a test cluster and waits until it lands.

To wait for a transaction that you sent yourself, use the waiters of the `confirmation` package, such as `confirmation.WaitForRecentTransactionConfirmation`. One `ws.Client` can serve any number of confirmations at the same time. `SendAndConfirmTransaction` is still there, but it only waits at the finalized commitment and does not know when the transaction expires.

### Durable nonce transactions

A transaction that uses a durable nonce starts with an `AdvanceNonceAccount` instruction, and its recent blockhash is the nonce. It stays valid until the nonce advances:

```go
sig, err := confirm.SendAndConfirmDurableNonceTransaction(
  ctx,
  rpcClient,
  wsClient,
  tx,
  rpc.CommitmentConfirmed,
  rpc.TransactionOpts{},
)
switch {
case errors.Is(err, confirmation.ErrInvalidNonce):
  // The nonce advanced without this transaction, so it can no longer land.
case errors.Is(err, confirmation.ErrNonceAccountNotFound):
  // The nonce account does not exist.
case errors.Is(err, confirm.ErrTransactionHistoryNotAvailable):
  // The nonce advanced, and this node cannot tell whether this transaction
  // did it. Check the signature on a node that keeps the transaction history.
}
```

A durable nonce transaction advances the nonce even when it fails, so before it reports an invalid nonce, `SendAndConfirmDurableNonceTransaction` checks whether the transaction itself landed. The recent status cache answers this when the helper saw the nonce still in the account shortly before it changed. Otherwise the transaction may have landed long ago, for example when it is sent again after its result was lost, so the helper searches the transaction history of the node too. A node that keeps none (Agave without `--enable-rpc-transaction-history`) cannot answer, and the helper returns `ErrTransactionHistoryNotAvailable` instead of guessing.

## Address Lookup Tables

Resolve lookups for a transaction:

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/davecgh/go-spew/spew"
	"github.com/gagliardetto/solana-go"
	lookup "github.com/gagliardetto/solana-go/programs/address-lookup-table"
	"github.com/gagliardetto/solana-go/rpc"
	"golang.org/x/time/rate"
)

func main() {
	cluster := rpc.MainNetBeta

	rpcClient := rpc.NewWithCustomRPCClient(rpc.NewWithLimiter(
		cluster.RPC,
		rate.Every(time.Second), // time frame
		5,                       // limit of requests per time frame
	))

	version := uint64(0)
	tx, err := rpcClient.GetTransaction(
		context.Background(),
		solana.MustSignatureFromBase58("24jRjMP3medE9iMqVSPRbkwfe9GdPmLfeftKPuwRHZdYTZJ6UyzNMGGKo4BHrTu2zVj4CgFF3CEuzS79QXUo2CMC"),
		&rpc.GetTransactionOpts{
			MaxSupportedTransactionVersion: &version,
			Encoding:                       solana.EncodingBase64,
		},
	)
	if err != nil {
		panic(err)
	}
	parsed, err := tx.Transaction.GetTransaction()
	if err != nil {
		panic(err)
	}
	processTransactionWithAddressLookups(parsed, rpcClient)
}

func processTransactionWithAddressLookups(txx *solana.Transaction, rpcClient *rpc.Client) {
	if !txx.Message.IsVersioned() {
		fmt.Println("tx is not versioned; only versioned transactions can contain lookups")
		return
	}
	tblKeys := txx.Message.GetAddressTableLookups().GetTableIDs()
	if len(tblKeys) == 0 {
		fmt.Println("no lookup tables in versioned transaction")
		return
	}
	numLookups := txx.Message.GetAddressTableLookups().NumLookups()
	if numLookups == 0 {
		fmt.Println("no lookups in versioned transaction")
		return
	}
	fmt.Println("num lookups:", numLookups)
	fmt.Println("num tbl keys:", len(tblKeys))
	resolutions := make(map[solana.PublicKey]solana.PublicKeySlice)
	for _, key := range tblKeys {
		fmt.Println("Getting table", key)

		info, err := rpcClient.GetAccountInfo(
			context.Background(),
			key,
		)
		if err != nil {
			panic(err)
		}
		fmt.Println("got table "+key.String())

		tableContent, err := lookup.DecodeAddressLookupTableState(info.GetBinary())
		if err != nil {
			panic(err)
		}

		fmt.Println("table content:", spew.Sdump(tableContent))
		fmt.Println("isActive", tableContent.IsActive())

		resolutions[key] = tableContent.Addresses
	}

	err := txx.Message.SetAddressTables(resolutions)
	if err != nil {
		panic(err)
	}

	err = txx.Message.ResolveLookups()
	if err != nil {
		panic(err)
	}
	fmt.Println(txx.String())
}
```


## V1 Transactions (SIMD-0385)

V1 is the transaction format introduced by [SIMD-0385](https://github.com/solana-foundation/solana-improvement-documents/pull/385)
(anza-xyz/solana-sdk [#538](https://github.com/anza-xyz/solana-sdk/pull/538)).
Compared to legacy/v0 transactions:

| | legacy / v0 | v1 |
| --- | --- | --- |
| max transaction size | 1232 bytes | 4096 bytes |
| compute budget | `ComputeBudget` program instructions | inline `TransactionConfig` in the message header |
| address lookup tables | v0 only | not supported |
| max signatures / addresses / instructions | bounded by the 1232-byte size (indices are u8) | 12 / 64 / 64 by default (cluster policy, see [V1 policy limits](#v1-policy-limits)); at most 255 addresses / instructions on the wire |
| wire layout | `sigs (compact-u16 len) \|\| message` | `0x81 \|\| message \|\| sigs (fixed, no len)` |

The Go API stays the same; you opt in with `solana.TransactionV1Config`
(or `solana.TransactionMessageVersion(solana.MessageVersionV1)`):

```go
package main

import (
	"context"
	"fmt"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/rpc"
)

func main() {
	ctx := context.Background()
	client := rpc.New(rpc.DevNet_RPC)

	sender, _ := solana.PrivateKeyFromSolanaKeygenFile("/path/to/id.json")
	recipient := solana.NewWallet().PublicKey()

	recent, err := client.GetLatestBlockhash(ctx, rpc.CommitmentFinalized)
	if err != nil {
		panic(err)
	}

	// The compute budget lives in the message header. Always set both limits: an
	// unset one is 0, and the transaction fails.
	config := solana.TransactionConfig{}.
		WithComputeUnitLimit(20_000).
		WithLoadedAccountsDataSizeLimit(64 << 10). // bytes
		WithPriorityFee(1_000)                     // TOTAL lamports, not micro-lamports/CU
	// Also available: WithHeapSize(bytes)
	// (a multiple of 1024 within [32 KiB, 256 KiB]).

	tx, err := solana.NewTransaction(
		[]solana.Instruction{
			system.NewTransferInstruction(solana.LAMPORTS_PER_SOL/1000, sender.PublicKey(), recipient).Build(),
		},
		recent.Value.Blockhash,
		solana.TransactionPayer(sender.PublicKey()),
		solana.TransactionV1Config(config), // <- selects the V1 format
	)
	if err != nil {
		panic(err)
	}

	// Signing, sending and confirming are unchanged.
	if _, err := tx.Sign(func(key solana.PublicKey) *solana.PrivateKey {
		if sender.PublicKey().Equals(key) {
			return &sender
		}
		return nil
	}); err != nil {
		panic(err)
	}
	sig, err := client.SendTransaction(ctx, tx)
	if err != nil {
		panic(err)
	}
	fmt.Println(sig)
}
```

Decoding is automatic (`TransactionFromBytes`, `TransactionFromBase64`,
`rpc` results, JSON): the version byte `0x81` selects the V1 decoder.

```go
tx, err := solana.TransactionFromBase64(b64)
if err != nil {
	panic(err)
}
if tx.Message.GetVersion() == solana.MessageVersionV1 {
	cfg := tx.Message.TransactionConfig // *uint64 / *uint32 fields, nil = not requested
	if cfg.ComputeUnitLimit != nil {
		fmt.Println("compute unit limit:", *cfg.ComputeUnitLimit)
	}
}
if err := tx.Sanitize(); err != nil { // structural limits; the 4096-byte cap is enforced by the cluster
	panic(err)
}
```

When fetching transactions/blocks from the RPC, ask for version 1
(`getTransaction`, `getBlock`, `blockSubscribe`, ... all take the same option):

```go
out, err := client.GetTransaction(ctx, sig, &rpc.GetTransactionOpts{
	MaxSupportedTransactionVersion: &rpc.MaxSupportedTransactionVersion1,
})
```

### V1 policy limits

The 12 / 64 / 64 limits are cluster policy, not wire-format rules, and the
cluster can change them behind a feature gate: SIMD-0596 proposes 96
addresses for v1. `Sanitize` and `NewTransaction` apply
`solana.DefaultV1Limits()`. Once the target cluster has activated different
limits, pass the same `solana.V1Limits` when building and when validating:

```go
limits := solana.DefaultV1Limits()
limits.MaxAddresses = 96 // only after the target cluster activated the feature

tx, err := solana.NewTransaction(instructions, recent.Value.Blockhash,
	solana.TransactionPayer(sender.PublicKey()),
	solana.TransactionV1Config(config),
	solana.TransactionV1Limits(limits), // NewTransaction checks against these
)
if err != nil {
	panic(err)
}

// The limits are not stored in the transaction: tx.Sanitize() keeps using
// the defaults, so validate a received transaction with the same limits.
received, err := solana.TransactionFromBase64(b64)
if err != nil {
	panic(err)
}
if err := received.SanitizeWithV1Limits(limits); err != nil {
	panic(err)
}
```

Whatever the limits are, a v1 message still has at most 255 addresses and 255
instructions (the wire format stores both counts in one byte), and every other
structural check still applies. A raised limit does not make a cluster accept
the transaction before that cluster has activated the feature.

Things to keep in mind:

- The cluster must have SIMD-0385 activated, otherwise V1 transactions are
  rejected during sanitization.
- `PriorityFee` is the total priority fee in lamports for the whole
  transaction (unlike `SetComputeUnitPrice`, which is micro-lamports per CU).
- An unset `ComputeUnitLimit` or `LoadedAccountsDataSizeLimit` means a limit of 0,
  and the transaction fails.
- `ComputeBudget` program instructions are no-ops in V1 transactions; `NewTransaction` rejects them for V1.
- V1 transactions cannot use address lookup tables; combining
  `TransactionV1Config` with `TransactionAddressTables` is an error.
- `solana.MaxTransactionSizeV1` (4096) is the size cap including signatures (checked by the cluster, not the SDK).

See [rpc/examples/sendTransactionV1](/rpc/examples/sendTransactionV1) and the
`ExampleNewTransaction_v1` godoc example for complete programs.


## V2 Transactions (SIMD-0759, experimental)

V2 is the V1 format with typed signatures ([SIMD-0759](https://github.com/solana-foundation/solana-improvement-documents/blob/main/proposals/0759-typed-transaction-signers.md)):
a signer can use Ed25519 or ML-DSA-44, a post-quantum signature scheme. The
format is not active on mainnet and can still change. It has nothing to do with
the `v2` branch of this SDK (see [About v2](#about-v2)).

```go
package main

import (
	"crypto/rand"
	"fmt"

	"github.com/gagliardetto/solana-go"
)

func main() {
	// The seed is the secret: store it to restore the key later.
	seed := make([]byte, 32)
	if _, err := rand.Read(seed); err != nil {
		panic(err)
	}
	payer, err := solana.NewMLDSA44PrivateKey(seed)
	if err != nil {
		panic(err)
	}
	cosigner := solana.NewWallet().PrivateKey // Ed25519

	tx, err := solana.NewTransaction(
		[]solana.Instruction{
			solana.NewInstruction(solana.MemoProgramID, solana.AccountMetaSlice{
				solana.Meta(cosigner.PublicKey()).SIGNER(),
			}, []byte("hello")),
		},
		solana.Hash{}, // use a blockhash from GetLatestBlockhash in real code
		solana.TransactionPayer(payer.Address()),
		solana.TransactionMessageVersion(solana.MessageVersionV2),
		// Set both limits: an unset one is 0, and the transaction fails.
		solana.TransactionV1Config(solana.TransactionConfig{}.
			WithComputeUnitLimit(50_000).
			WithLoadedAccountsDataSizeLimit(1<<20)),
	)
	if err != nil {
		panic(err)
	}

	message, err := tx.Message.MarshalBinary()
	if err != nil {
		panic(err)
	}
	signature, err := payer.Sign(message)
	if err != nil {
		panic(err)
	}
	// The fee payer is always signer 0.
	if err := tx.SetTypedSignature(0, signature); err != nil {
		panic(err)
	}
	if _, err := tx.PartialSign(func(key solana.PublicKey) *solana.PrivateKey {
		if cosigner.PublicKey().Equals(key) {
			return &cosigner
		}
		return nil
	}); err != nil {
		panic(err)
	}

	fmt.Println("signatures valid:", tx.VerifySignatures() == nil)
}
```

Things to keep in mind:

- `tx.Signatures` stays empty. Read signatures with `tx.TypedSignatures()` and
  set them with `tx.SetTypedSignature`.
- `tx.Sign` fails without an Ed25519 key for every signer. Use `tx.PartialSign`
  when a signer uses ML-DSA-44.
- Fetch V2 transactions with `solana.EncodingBase64` and
  `&rpc.MaxSupportedTransactionVersion2`. JSON is not supported.
- The limits of [V1](#v1-transactions-simd-0385) apply: no address lookup tables
  and no `ComputeBudget` instructions. Keep the `TransactionMessageVersion`
  option: `TransactionV1Config` alone selects V1.
- The 4096-byte cap of V1 applies too. An ML-DSA-44 signature takes 3734 bytes of
  it, so about 360 bytes are left for the message. SIMD-0742 (a draft) raises the
  cap to 8192 bytes. `tx.Sanitize` rejects only V2 transactions above 8192 bytes.
- The transaction ID is a hash of the message, not the first signature.
  `SendTransaction` returns it as a `solana.Signature`; nodes write it as
  `hex.EncodeToString(sig[:32])`. `tx.LookupSignature()` gives that signature
  before sending. The `confirmation` and `sendAndConfirmTransaction` packages
  work with it.


## Parse/decode an instruction from a transaction

```go
package main

import (
  "context"
  "encoding/base64"
  "os"
  "reflect"

  "github.com/davecgh/go-spew/spew"
  bin "github.com/gagliardetto/binary"
  "github.com/gagliardetto/solana-go"
  "github.com/gagliardetto/solana-go/programs/system"
  "github.com/gagliardetto/solana-go/rpc"
  "github.com/gagliardetto/solana-go/text"
)

func main() {
  exampleFromGetTransaction()
}

func exampleFromBase64() {
  encoded := "AfjEs3XhTc3hrxEvlnMPkm/cocvAUbFNbCl00qKnrFue6J53AhEqIFmcJJlJW3EDP5RmcMz+cNTTcZHW/WJYwAcBAAEDO8hh4VddzfcO5jbCt95jryl6y8ff65UcgukHNLWH+UQGgxCGGpgyfQVQV02EQYqm4QwzUt2qf9f1gVLM7rI4hwAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA6ANIF55zOZWROWRkeh+lExxZBnKFqbvIxZDLE7EijjoBAgIAAQwCAAAAOTAAAAAAAAA="

  data, err := base64.StdEncoding.DecodeString(encoded)
  if err != nil {
    panic(err)
  }

  // parse transaction:
  tx, err := solana.TransactionFromDecoder(bin.NewBinDecoder(data))
  if err != nil {
    panic(err)
  }

  decodeSystemTransfer(tx)
}

func exampleFromGetTransaction() {
  endpoint := rpc.TestNet_RPC
  client := rpc.New(endpoint)

  txSig := solana.MustSignatureFromBase58("3hZorctJtD3QLCRV3zF6JM6FDbFR5kAvsuKEG1RH9rWdz8YgnDzAvMWZFjdJgoL8KSNzZnx7aiExm1JEMC8KHfyy")
  {
    out, err := client.GetTransaction(
      context.TODO(),
      txSig,
      &rpc.GetTransactionOpts{
        Encoding: solana.EncodingBase64,
      },
    )
    if err != nil {
      panic(err)
    }

    tx, err := solana.TransactionFromDecoder(bin.NewBinDecoder(out.Transaction.GetBinary()))
    if err != nil {
      panic(err)
    }

    decodeSystemTransfer(tx)
  }
}

func decodeSystemTransfer(tx *solana.Transaction) {
  spew.Dump(tx)

  // Get (for example) the first instruction of this transaction
  // which we know is a `system` program instruction:
  i0 := tx.Message.Instructions[0]

  // Find the program address of this instruction:
  progKey, err := tx.ResolveProgramIDIndex(i0.ProgramIDIndex)
  if err != nil {
    panic(err)
  }

  // Find the accounts of this instruction:
  accounts, err := i0.ResolveInstructionAccounts(&tx.Message)
  if err != nil {
    panic(err)
  }

  // Feed the accounts and data to the system program parser
  // OR see below for alternative parsing when you DON'T know
  // what program the instruction is for / you don't have a parser.
  inst, err := system.DecodeInstruction(accounts, i0.Data)
  if err != nil {
    panic(err)
  }

  // inst.Impl contains the specific instruction type (in this case, `inst.Impl` is a `*system.Transfer`)
  spew.Dump(inst)
  if _, ok := inst.Impl.(*system.Transfer); !ok {
    panic("the instruction is not a *system.Transfer")
  }

  // OR
  {
    // There is a more general instruction decoder: `solana.DecodeInstruction`.
    // It looks up the decoder for `progKey` in a central registry, so it
    // works for any program ID regardless of what you know at compile time.
    //
    // Each `programs/<name>` package registers its decoder via init(),
    // which only runs when the package is imported. If you are not
    // already using the package's builders (e.g. `system.NewTransferInstruction`),
    // blank-import it so the decoder is available - same idiom as
    // database/sql drivers:
    //
    //     import (
    //         _ "github.com/gagliardetto/solana-go/programs/system"
    //         _ "github.com/gagliardetto/solana-go/programs/token"
    //         // ...add more as needed
    //     )
    //
    // For a program that solana-go does not ship (e.g. a custom Anchor
    // program), register its decoder yourself:
    //
    //     solana.MustRegisterInstructionDecoder(myProgramID, myDecoderFunc)
    decodedInstruction, err := solana.DecodeInstruction(
      progKey,
      accounts,
      i0.Data,
    )
    if err != nil {
      panic(err)
    }
    // The returned `decodedInstruction` is the decoded instruction.
    spew.Dump(decodedInstruction)

    // decodedInstruction == inst
    if !reflect.DeepEqual(inst, decodedInstruction) {
      panic("they are NOT equal (this would never happen)")
    }
  }

  {
    // pretty-print whole transaction:
    _, err := tx.EncodeTree(text.NewTreeEncoder(os.Stdout, text.Bold("TEST TRANSACTION")))
    if err != nil {
      panic(err)
    }
  }
}

```

## Inspect all instructions of a confirmed transaction

The `introspection` package resolves every instruction of a confirmed transaction, top-level and inner (CPI), to its program, accounts and data, in the order an explorer shows them. The accounts loaded from address lookup tables come from the transaction meta, so no lookup table has to be fetched. Legacy, v0, v1 and v2 transactions are supported, fetched with the json or base64 encoding (v2 only with base64; base58 only for legacy and v0, which is all the RPC serves it for; jsonParsed is not supported).

For example, find every Token `SyncNative`, whether top-level or emitted by a CPI:

```go
package main

import (
  "context"
  "fmt"

  "github.com/gagliardetto/solana-go"
  "github.com/gagliardetto/solana-go/introspection"
  "github.com/gagliardetto/solana-go/programs/token"
  "github.com/gagliardetto/solana-go/rpc"
)

func main() {
  client := rpc.New(rpc.MainNetBeta_RPC)
  sig := solana.MustSignatureFromBase58("3wMPKe86EK4zZEuD6GycPoi3CvWrPBvvwzdLcrLv6JW2FNSq89Re1jhPbSvnw9H54aAMkkeU5F72k21mgAjYwqgB")

  res, err := client.GetTransaction(context.TODO(), sig, &rpc.GetTransactionOpts{
    Encoding:                       solana.EncodingBase64,
    MaxSupportedTransactionVersion: &rpc.MaxSupportedTransactionVersion2,
  })
  if err != nil {
    panic(err)
  }

  ixs, err := introspection.WalkGetTransactionResult(res)
  if err != nil {
    panic(err)
  }
  for _, ix := range ixs {
    if !ix.ProgID.Equals(token.ProgramID) {
      continue
    }
    inst, err := token.DecodeInstruction(ix.AccountValues, ix.DataBytes)
    if err != nil {
      panic(err)
    }
    if _, ok := inst.Impl.(*token.SyncNative); ok {
      fmt.Println("SyncNative at", ix.Trace) // SyncNative at outer[1]
    }
  }
}
```

Each result is an `*introspection.Instruction`: a `solana.Instruction` (`ProgID`, `AccountValues`, `DataBytes`) with a `Trace` that gives its position, `outer[i]` or `inner[i/j]` with the CPI stack height. `ix.Decode()` decodes it with the decoder registered for its program.

- `introspection.WalkTransactionWithMeta` walks the transactions of `getBlock` and `blockSubscribe`, and `introspection.WalkTransactionForAddress` those of `getTransactionsForAddress`.
- `introspection.Walk(&tx.Message, meta)` walks an already decoded transaction. `AccountMetas`, `OuterInstructions` and `InnerInstructions` are the steps it is made of.

## Borsh encoding/decoding

You can use the `github.com/gagliardetto/binary` package for encoding/decoding borsh-encoded data:

Decoder:

```go
  resp, err := client.GetAccountInfo(
    context.TODO(),
    pubKey,
  )
  if err != nil {
    panic(err)
  }

  borshDec := bin.NewBorshDecoder(resp.GetBinary())
  var meta token_metadata.Metadata
  err = borshDec.Decode(&meta)
  if err != nil {
    panic(err)
  }
```

Encoder:

```go
buf := new(bytes.Buffer)
borshEncoder := bin.NewBorshEncoder(buf)
err := borshEncoder.Encode(meta)
if err != nil {
  panic(err)
}
// fmt.Print(buf.Bytes())
```

## ZSTD account data encoding

You can request account data to be encoded with base64+zstd in the `Encoding` parameter:

```go
resp, err := client.GetAccountInfoWithOpts(
  context.TODO(),
  pubKey,
  &rpc.GetAccountInfoOpts{
    Encoding:   solana.EncodingBase64Zstd,
    Commitment: rpc.CommitmentFinalized,
  },
)
if err != nil {
  panic(err)
}
spew.Dump(resp)

var mint token.Mint
err = bin.NewDecoder(resp.GetBinary()).Decode(&mint)
if err != nil {
  panic(err)
}
spew.Dump(mint)
```

## Working with rate-limited RPC providers

```go
package main

import (
  "context"

  "golang.org/x/time/rate"
  "github.com/davecgh/go-spew/spew"
  "github.com/gagliardetto/solana-go/rpc"
)

func main() {
  cluster := rpc.MainNetBeta
  client := rpc.NewWithCustomRPCClient(rpc.NewWithLimiter(
		cluster.RPC,
		rate.Every(time.Second), // time frame
		5,                       // limit of requests per time frame
	))

  out, err := client.GetVersion(
    context.TODO(),
  )
  if err != nil {
    panic(err)
  }
  spew.Dump(out)
}
```

## Custom Headers for authenticating with RPC providers

```go
package main

import (
  "context"

  "golang.org/x/time/rate"
  "github.com/davecgh/go-spew/spew"
  "github.com/gagliardetto/solana-go/rpc"
)

func main() {
  cluster := rpc.MainNetBeta
  client := rpc.NewWithHeaders(
    cluster.RPC,
    map[string]string{
      "x-api-key": "...",
    },
  )

  out, err := client.GetVersion(
    context.TODO(),
  )
  if err != nil {
    panic(err)
  }
  spew.Dump(out)
}
```

The data will **AUTOMATICALLY get decoded** and returned (**the right decoder will be used**) when you call the `resp.GetBinary()` method.

## Timeouts and Custom HTTP Clients

You can use a timeout context:

```go
ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
defer cancel()
acc, err := rpcClient.GetAccountInfoWithOpts(
  ctx,
  accountID,
  &rpc.GetAccountInfoOpts{
    Commitment: rpc.CommitmentProcessed,
  },
)
```

Or you can initialize the RPC client using a custom HTTP client using `rpc.NewWithCustomRPCClient`:

```go
import (
  "net"
  "net/http"
  "time"

  "github.com/gagliardetto/solana-go/rpc"
  "github.com/gagliardetto/solana-go/rpc/jsonrpc"
)

func NewHTTPTransport(
  timeout time.Duration,
  maxIdleConnsPerHost int,
  keepAlive time.Duration,
) *http.Transport {
  return &http.Transport{
    IdleConnTimeout:     timeout,
    MaxIdleConnsPerHost: maxIdleConnsPerHost,
    Proxy:               http.ProxyFromEnvironment,
    Dial: (&net.Dialer{
      Timeout:   timeout,
      KeepAlive: keepAlive,
    }).Dial,
  }
}

// NewHTTP returns a new Client from the provided config.
func NewHTTP(
  timeout time.Duration,
  maxIdleConnsPerHost int,
  keepAlive time.Duration,
) *http.Client {
  tr := NewHTTPTransport(
    timeout,
    maxIdleConnsPerHost,
    keepAlive,
  )

  return &http.Client{
    Timeout:   timeout,
    Transport: tr,
  }
}

// NewRPC creates a new Solana JSON RPC client.
func NewRPC(rpcEndpoint string) *rpc.Client {
  var (
    defaultMaxIdleConnsPerHost = 10
    defaultTimeout             = 25 * time.Second
    defaultKeepAlive           = 180 * time.Second
  )
  opts := &jsonrpc.RPCClientOpts{
    HTTPClient: NewHTTP(
      defaultTimeout,
      defaultMaxIdleConnsPerHost,
      defaultKeepAlive,
    ),
  }
  rpcClient := jsonrpc.NewClientWithOpts(rpcEndpoint, opts)
  return rpc.NewWithCustomRPCClient(rpcClient)
}
```

## Examples

### Create account (wallet)

```go
package main

import (
  "context"
  "fmt"

  "github.com/gagliardetto/solana-go"
  "github.com/gagliardetto/solana-go/rpc"
)

func main() {
  // Create a new account:
  account := solana.NewWallet()
  fmt.Println("account private key:", account.PrivateKey)
  fmt.Println("account public key:", account.PublicKey())

  // Create a new RPC client:
  client := rpc.New(rpc.TestNet_RPC)

  // Airdrop 1 SOL to the new account:
  out, err := client.RequestAirdrop(
    context.TODO(),
    account.PublicKey(),
    solana.LAMPORTS_PER_SOL*1,
    rpc.CommitmentFinalized,
  )
  if err != nil {
    panic(err)
  }
  fmt.Println("airdrop transaction signature:", out)
}
```

### Load/parse private and public keys

```go
{
  // Load private key from a json file generated with
  // $ solana-keygen new --outfile=standard.solana-keygen.json
  privateKey, err := solana.PrivateKeyFromSolanaKeygenFile("/path/to/standard.solana-keygen.json")
  if err != nil {
    panic(err)
  }
  fmt.Println("private key:", privateKey.String())
  // To get the public key, you need to call the `PublicKey()` method:
  publicKey := privateKey.PublicKey()
  // To get the base58 string of a public key, you can call the `String()` method:
  fmt.Println("public key:", publicKey.String())
}

{
  // Load private key from base58:
  {
    privateKey, err := solana.PrivateKeyFromBase58("66cDvko73yAf8LYvFMM3r8vF5vJtkk7JKMgEKwkmBC86oHdq41C7i1a2vS3zE1yCcdLLk6VUatUb32ZzVjSBXtRs")
    if err != nil {
      panic(err)
    }
    fmt.Println("private key:", privateKey.String())
    fmt.Println("public key:", privateKey.PublicKey().String())
  }
  // OR:
  {
    privateKey := solana.MustPrivateKeyFromBase58("66cDvko73yAf8LYvFMM3r8vF5vJtkk7JKMgEKwkmBC86oHdq41C7i1a2vS3zE1yCcdLLk6VUatUb32ZzVjSBXtRs")
    _ = privateKey
  }
}

{
  // Generate a new key pair:
  {
    privateKey, err := solana.NewRandomPrivateKey()
    if err != nil {
      panic(err)
    }
    _ = privateKey
  }
  {
    { // Generate a new private key (a Wallet struct is just a wrapper around a private key)
      account := solana.NewWallet()
      _ = account
    }
  }
}

{
  // Parse a public key from a base58 string:
  {
    publicKey, err := solana.PublicKeyFromBase58("F8UvVsKnzWyp2nF8aDcqvQ2GVcRpqT91WDsAtvBKCMt9")
    if err != nil {
      panic(err)
    }
    _ = publicKey
  }
  // OR:
  {
    publicKey := solana.MustPublicKeyFromBase58("F8UvVsKnzWyp2nF8aDcqvQ2GVcRpqT91WDsAtvBKCMt9")
    _ = publicKey
  }
}
```

### Transfer Sol from one wallet to another wallet

```go
package main

import (
  "context"
  "fmt"
  "os"

  "github.com/davecgh/go-spew/spew"
  "github.com/gagliardetto/solana-go"
  "github.com/gagliardetto/solana-go/programs/system"
  "github.com/gagliardetto/solana-go/rpc"
  confirm "github.com/gagliardetto/solana-go/rpc/sendAndConfirmTransaction"
  "github.com/gagliardetto/solana-go/rpc/ws"
  "github.com/gagliardetto/solana-go/text"
)

func main() {
  // Create a new RPC client:
  rpcClient := rpc.New(rpc.DevNet_RPC)

  // Create a new WS client (used for confirming transactions)
  wsClient, err := ws.Connect(context.Background(), rpc.DevNet_WS)
  if err != nil {
    panic(err)
  }

  // Load the account that you will send funds FROM:
  accountFrom, err := solana.PrivateKeyFromSolanaKeygenFile("/path/to/.config/solana/id.json")
  if err != nil {
    panic(err)
  }
  fmt.Println("accountFrom private key:", accountFrom)
  fmt.Println("accountFrom public key:", accountFrom.PublicKey())

  // The public key of the account that you will send sol TO:
  accountTo := solana.MustPublicKeyFromBase58("TODO")
  // The amount to send (in lamports);
  // 1 sol = 1000000000 lamports
  amount := uint64(3333)

  if true {
    // Airdrop 1 sol to the account so it will have something to transfer,
    // and wait until the airdrop is confirmed:
    out, err := confirm.RequestAndConfirmAirdrop(
      context.TODO(),
      rpcClient,
      wsClient,
      accountFrom.PublicKey(),
      solana.LAMPORTS_PER_SOL*1,
      rpc.CommitmentConfirmed,
    )
    if err != nil {
      panic(err)
    }
    fmt.Println("airdrop transaction signature:", out)
  }
  //---------------

  recent, err := rpcClient.GetLatestBlockhash(context.TODO(), rpc.CommitmentConfirmed)
  if err != nil {
    panic(err)
  }

  tx, err := solana.NewTransaction(
    []solana.Instruction{
      system.NewTransferInstruction(
        amount,
        accountFrom.PublicKey(),
        accountTo,
      ).Build(),
    },
    recent.Value.Blockhash,
    solana.TransactionPayer(accountFrom.PublicKey()),
  )
  if err != nil {
    panic(err)
  }

  _, err = tx.Sign(
    func(key solana.PublicKey) *solana.PrivateKey {
      if accountFrom.PublicKey().Equals(key) {
        return &accountFrom
      }
      return nil
    },
  )
  if err != nil {
    panic(fmt.Errorf("unable to sign transaction: %w", err))
  }
  spew.Dump(tx)
  // Pretty print the transaction:
  tx.EncodeTree(text.NewTreeEncoder(os.Stdout, "Transfer SOL"))

  // Send the transaction, and wait until it is confirmed or its blockhash
  // expires:
  sig, err := confirm.SendAndConfirmTransactionWithBlockhashLifetime(
    context.TODO(),
    rpcClient,
    wsClient,
    tx,
    recent.Value.LastValidBlockHeight,
    rpc.CommitmentConfirmed,
    rpc.TransactionOpts{},
  )
  if err != nil {
    panic(err)
  }
  spew.Dump(sig)

  // Or just send the transaction WITHOUT waiting for confirmation:
  // sig, err := rpcClient.SendTransactionWithOpts(
  //   context.TODO(),
  //   tx,
  //   rpc.TransactionOpts{PreflightCommitment: rpc.CommitmentConfirmed},
  // )
  // if err != nil {
  //   panic(err)
  // }
  // spew.Dump(sig)
}

```

## RPC Methods

All RPC methods from the [Solana JSON RPC API](https://solana.com/docs/rpc) are supported.
Each method has a testable example in [`rpc/example_test.go`](rpc/example_test.go) that is rendered on
[pkg.go.dev](https://pkg.go.dev/github.com/gagliardetto/solana-go/rpc#pkg-examples).


## WebSocket Subscriptions

All WebSocket subscriptions from the [Solana WebSocket API](https://solana.com/docs/rpc/websocket) are supported.
Each subscription has a testable example in [`rpc/ws/example_test.go`](rpc/ws/example_test.go) that is rendered on
[pkg.go.dev](https://pkg.go.dev/github.com/gagliardetto/solana-go/rpc/ws#pkg-examples).


## About v2

A `v2` branch exists in parallel with `main`. It contains everything on `main` plus three breaking changes that couldn't ship on v1 without disrupting existing users:

1. **Module path** — `github.com/solana-foundation/solana-go/v2`
2. **Loader program packages** (`programs/loader-v2` / `-v3` / `-v4`) realigned to on-chain program specs ([#410](https://github.com/solana-foundation/solana-go/pull/410))
3. **WebSocket subscription API** aligned to the JSON-RPC spec ([#407](https://github.com/solana-foundation/solana-go/pull/407))

**v1 remains the recommended default.** Choose v2 only if you specifically need one of the above.

To use v2 (currently `v2.0.0-rc`, a release candidate):

```
$ go get github.com/solana-foundation/solana-go/v2@v2.0.0-rc
```

Full v2 details, release notes, and migration guide:
- [v2 branch README](https://github.com/solana-foundation/solana-go/blob/v2/README.md)
- [v2.0.0-rc release notes](https://github.com/solana-foundation/solana-go/releases/tag/v2.0.0-rc)

## Contributing

We encourage everyone to contribute, submit issues, PRs, discuss. Every kind of help is welcome.

Please read [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines on commit messages, semver policy, linting, and CI checks.

Before opening a PR, run:

```bash
go test ./... -count=1
golangci-lint run
```

Both must pass in CI.

## License

[Apache 2.0](LICENSE)

## Credits

- Gopher logo was originally created by Takuya Ueda (https://twitter.com/tenntenn). Licensed under the Creative Commons 3.0 Attributions license.
