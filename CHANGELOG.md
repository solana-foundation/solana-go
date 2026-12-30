# Changelog

## [1.28.0](https://github.com/solana-foundation/solana-go/compare/v1.27.0...v1.28.0) (2026-12-30)


### Features

* **rpc:** add mainnet cluster endpoints ([#546](https://github.com/solana-foundation/solana-go/issues/546)) ([c79a23a](https://github.com/solana-foundation/solana-go/commit/c79a23a41f22d7546efe9d6ad51c0952806fa209))
* **token-2022:** add permissioned burns and send the authority on initialize ([#554](https://github.com/solana-foundation/solana-go/issues/554)) ([45a24ae](https://github.com/solana-foundation/solana-go/commit/45a24ae8882f53a02a1604318951b8b2467001ed))


### Bug Fixes

* **deps:** bump klauspost/compress to v1.20.2 (GO-2026-6865) ([#538](https://github.com/solana-foundation/solana-go/issues/538)) ([577fe29](https://github.com/solana-foundation/solana-go/commit/577fe29b6b233c289957e0ae2f27f66f80a4115b))
* **message:** reset lookup state when decoding into a reused message ([#549](https://github.com/solana-foundation/solana-go/issues/549)) ([fa7be6a](https://github.com/solana-foundation/solana-go/commit/fa7be6a530f8bb7bc509c75d9003360f622b4d46))
* **rpc:** avoid the public mainnet 403 on Go 1.26+ TLS defaults ([#545](https://github.com/solana-foundation/solana-go/issues/545)) ([0534432](https://github.com/solana-foundation/solana-go/commit/053443252b4ae702508a41adcfa806db37c24f6c))
* **rpc:** decode parsed inner instructions in simulateTransaction ([#553](https://github.com/solana-foundation/solana-go/issues/553)) ([b21fae4](https://github.com/solana-foundation/solana-go/commit/b21fae4be43a3fcf2ebb3d9c33b39a3ff57c1fbf))
* **rpc:** preserve parsed block transaction versions ([#551](https://github.com/solana-foundation/solana-go/issues/551)) ([a59ec5c](https://github.com/solana-foundation/solana-go/commit/a59ec5c310fb3fc366471ff7e99b066046c704be))
* **transaction:** stop NewTransaction from changing the caller's account metas ([#548](https://github.com/solana-foundation/solana-go/issues/548)) ([c87379a](https://github.com/solana-foundation/solana-go/commit/c87379a7599c7c6ccb246b587df2b2e888dcc3b4))
* verify signatures with the same rules as the Rust SDK ([#560](https://github.com/solana-foundation/solana-go/issues/560)) ([e3b1cf3](https://github.com/solana-foundation/solana-go/commit/e3b1cf31180e1e62c04a1ba4059a786358336ff8))
* **vote:** encode the commission kind as u32 ([#550](https://github.com/solana-foundation/solana-go/issues/550)) ([1b8b385](https://github.com/solana-foundation/solana-go/commit/1b8b3852b2a15bf085912f1707a880840a649489))
* **vote:** start compact lockout offsets from slot 0 when there is no root ([#555](https://github.com/solana-foundation/solana-go/issues/555)) ([a289c7b](https://github.com/solana-foundation/solana-go/commit/a289c7b6c6ab0c9a88a9dc521f620b9af4f1d3f4))
* **ws:** keep the err message on dead slot updates ([#547](https://github.com/solana-foundation/solana-go/issues/547)) ([9336b70](https://github.com/solana-foundation/solana-go/commit/9336b705362448975b3b69e572676dac572b82ac))


### Performance Improvements

* **base58:** optimize decoding of variable-length input with 64-bit limbs ([#540](https://github.com/solana-foundation/solana-go/issues/540)) ([4f34c4d](https://github.com/solana-foundation/solana-go/commit/4f34c4daa22a71a1a7976431342e0d5b1f2706b1))

## [1.27.0](https://github.com/solana-foundation/solana-go/compare/v1.26.0...v1.27.0) (2026-12-03)


### Features

* add CLAUDE.md and agent skills for AI-assisted development ([#528](https://github.com/solana-foundation/solana-go/issues/528)) ([d31a56b](https://github.com/solana-foundation/solana-go/commit/d31a56b7dc82658bfa66157c112e906f9de990a3))
* **confirmation:** add lifetime-aware transaction confirmation ([#526](https://github.com/solana-foundation/solana-go/issues/526)) ([3739688](https://github.com/solana-foundation/solana-go/commit/3739688ead0b7d46fc55ff528c0d6dd443b9b0d5))
* **introspection:** add transaction introspection package ([#523](https://github.com/solana-foundation/solana-go/issues/523)) ([0987418](https://github.com/solana-foundation/solana-go/commit/098741868128ef93ad973cfc0d5b2e14fc5c675b))
* **rpc:** add GetAccountInfoMaybe for optional account lookups ([#473](https://github.com/solana-foundation/solana-go/issues/473)) ([73d47f7](https://github.com/solana-foundation/solana-go/commit/73d47f743ddbe43e0f2350227946d6a7fa93975c))
* **rpc:** add GetVatActiveSetRankMap ([#536](https://github.com/solana-foundation/solana-go/issues/536)) ([4eb976a](https://github.com/solana-foundation/solana-go/commit/4eb976ac0ab83c92dc3931003c3c2a068c7fbf07))
* **rpc:** export jsonrpc.UseFixedID ([#527](https://github.com/solana-foundation/solana-go/issues/527)) ([11d49eb](https://github.com/solana-foundation/solana-go/commit/11d49eb88a140dc1c802d9f1f0e76ed449ab0493))
* **rpc:** expose separate block rewards for stakers ([#534](https://github.com/solana-foundation/solana-go/issues/534)) ([42ef597](https://github.com/solana-foundation/solana-go/commit/42ef59701c6776d02b5b8c5b2bb8c288f53ce9ea))
* **token:** add p-token (SIMD-0266) and missing SPL Token instructions ([#366](https://github.com/solana-foundation/solana-go/issues/366)) ([205ec59](https://github.com/solana-foundation/solana-go/commit/205ec59d924c2690d9c44c4e87e2dff9494c960d))
* **transaction:** allow caller-supplied v1 sanitize limits (SIMD-0596) ([#517](https://github.com/solana-foundation/solana-go/issues/517)) ([a004d99](https://github.com/solana-foundation/solana-go/commit/a004d9960e36ab794ed545ead4625607ea47bae3))
* **ws:** add WaitSubscribed and fix subscriptions that share a server id ([#525](https://github.com/solana-foundation/solana-go/issues/525)) ([046446c](https://github.com/solana-foundation/solana-go/commit/046446cd7eaaf0e6a832bd8e3703175b0a875e6c))


### Bug Fixes

* **jsonrpc:** match integer ids by value in RPCResponses.GetByID ([#532](https://github.com/solana-foundation/solana-go/issues/532)) ([e111e96](https://github.com/solana-foundation/solana-go/commit/e111e96509fe4fb5c8e8a676a9ff5544d48f2169))
* **message:** honor resolved lookups in checkPreconditions ([#522](https://github.com/solana-foundation/solana-go/issues/522)) ([5fac633](https://github.com/solana-foundation/solana-go/commit/5fac63395336192351c1b32da05923d302901ac6))
* **token-2022:** send num_token_accounts in WithdrawWithheldTokensFromAccounts ([#518](https://github.com/solana-foundation/solana-go/issues/518)) ([a68eab8](https://github.com/solana-foundation/solana-go/commit/a68eab811312482beb29446a3ecc757decbe78bd))
* **transaction:** keep read-only signers after merged writable signers ([#519](https://github.com/solana-foundation/solana-go/issues/519)) ([043fe6b](https://github.com/solana-foundation/solana-go/commit/043fe6b569a78f48188173862cdbf87f755cb116))
* **vote:** bound decoded counts against remaining data ([#529](https://github.com/solana-foundation/solana-go/issues/529)) ([a2ac93d](https://github.com/solana-foundation/solana-go/commit/a2ac93d4a69e252fd81c9283fc8741645e508f40))
* **ws:** return ErrNullResult for notifications without a result ([#531](https://github.com/solana-foundation/solana-go/issues/531)) ([5754d6e](https://github.com/solana-foundation/solana-go/commit/5754d6e9611d6cc62a8950636aab38bb4a3a3ee4))

## [1.26.0](https://github.com/solana-foundation/solana-go/compare/v1.25.0...v1.26.0) (2026-10-28)


### Features

* **token-2022:** add ConfidentialMintBurn and ConfidentialTransferFee client API ([#511](https://github.com/solana-foundation/solana-go/issues/511)) ([4ab4b22](https://github.com/solana-foundation/solana-go/commit/4ab4b22e9aa1ac67da59a5c1d03a3b2efff80693))


### Bug Fixes

* reject oversized element counts in ExtendLookupTable and VoteStateUpdate instruction decoding ([#513](https://github.com/solana-foundation/solana-go/issues/513)) ([b44dbce](https://github.com/solana-foundation/solana-go/commit/b44dbce00a3f330e9b1efde39b95c99943dcde76))
* restrict workflow token permissions and bump x/net, x/crypto ([#516](https://github.com/solana-foundation/solana-go/issues/516)) ([6a5fcd3](https://github.com/solana-foundation/solana-go/commit/6a5fcd33fbaa2636d50887b8e8993f4e2ef8e1a8))
* **rpc:** preserve numeric precision in jsonParsed instruction info ([#488](https://github.com/solana-foundation/solana-go/issues/488)) ([36f0813](https://github.com/solana-foundation/solana-go/commit/36f0813fd794539e1d696f384dc8c0915d647350))

## [1.25.0](https://github.com/solana-foundation/solana-go/compare/v1.24.1...v1.25.0) (2026-10-06)


### Features

* **confidential extensions:** add instruction builders for ConfidentialTransferFeeExtension and ConfidentialMintBurnExtension ([#504](https://github.com/solana-foundation/solana-go/issues/504)) ([d2b813e](https://github.com/solana-foundation/solana-go/commit/d2b813e5f52a141a6c5a32dd6933821c74d883de))


### Bug Fixes

* **token-2022:** encode optional extension addresses as the program does ([#507](https://github.com/solana-foundation/solana-go/issues/507)) ([5c06b5d](https://github.com/solana-foundation/solana-go/commit/5c06b5df671722ea1bc9275aa2fc0dd1c3326399))

## [1.24.1](https://github.com/solana-foundation/solana-go/compare/v1.24.0...v1.24.1) (2026-09-25)


### Bug Fixes

* remove duplicate confidential AccountInfo helpers to break import cycle ([#500](https://github.com/solana-foundation/solana-go/issues/500)) ([7c26c06](https://github.com/solana-foundation/solana-go/commit/7c26c0682eaed0cdce1137a2f63013ef39213bd0))
* return errors instead of panicking on malformed instruction data ([#501](https://github.com/solana-foundation/solana-go/issues/501)) ([5cf5b46](https://github.com/solana-foundation/solana-go/commit/5cf5b4610ab89443c9e6c4fc013da80d410822a1))

## [1.23.0](https://github.com/solana-foundation/solana-go/compare/v1.22.0...v1.23.0) (2026-08-26)


### Features

* account state ([#465](https://github.com/solana-foundation/solana-go/issues/465)) ([e02ee68](https://github.com/solana-foundation/solana-go/commit/e02ee68cf554846587b17dbad4c0ff92915db258))
* make slot time dependent on feature sets ([#483](https://github.com/solana-foundation/solana-go/issues/483)) ([b153d5a](https://github.com/solana-foundation/solana-go/commit/b153d5af4983e3961dc7b67b94b9e17d2224faef))
* serde token-2022 extensions ([#472](https://github.com/solana-foundation/solana-go/issues/472)) ([e52badb](https://github.com/solana-foundation/solana-go/commit/e52badbfe95a3e1cb8497819c30e1538dde45121))
* **transaction:** add V1 transaction format SIMD-0385 ([#481](https://github.com/solana-foundation/solana-go/issues/481)) ([9b95d84](https://github.com/solana-foundation/solana-go/commit/9b95d84971be1461933b4cea70beefd4ebaa8e09))


### Bug Fixes

* **deps:** Replace deleted go-bip39 dependency with a local copy ([#464](https://github.com/solana-foundation/solana-go/issues/464)) ([580f4c2](https://github.com/solana-foundation/solana-go/commit/580f4c2d520cca5bc9d755ebb952a7b11d9f526c))
* **keys:** reject PDA-marker owner in CreateWithSeed ([#470](https://github.com/solana-foundation/solana-go/issues/470)) ([64c3d11](https://github.com/solana-foundation/solana-go/commit/64c3d1172a72485ce70a4ce40dab406c288ec21a))
* **stake:** correct DelegateStake account flags ([#453](https://github.com/solana-foundation/solana-go/issues/453)) ([5571a12](https://github.com/solana-foundation/solana-go/commit/5571a12f86c88ce3472afb0850f720b3b0c51f43))
* **text:** honour DisableColors in YellowBG ([#468](https://github.com/solana-foundation/solana-go/issues/468)) ([24a553a](https://github.com/solana-foundation/solana-go/commit/24a553a3ab7d658e1d1e14b5421711f96af6f84a))
* **token:** mark InitializeMultisig member accounts as read-only ([#461](https://github.com/solana-foundation/solana-go/issues/461)) ([e119412](https://github.com/solana-foundation/solana-go/commit/e11941274b6eac46afc24f49b257a8bc6f9c930a))
* **transaction:** correct NumWriteableAccounts for resolved v0 messages ([#475](https://github.com/solana-foundation/solana-go/issues/475)) ([f8449ac](https://github.com/solana-foundation/solana-go/commit/f8449ac662941c0333a5e0e423e03786ca21997d))
* **vault:** reject ciphertext shorter than the salt and nonce prefix ([#467](https://github.com/solana-foundation/solana-go/issues/467)) ([2716b50](https://github.com/solana-foundation/solana-go/commit/2716b505cd4bdbdb8a6ba6aeef814adacc90fc17))
* **ws:** send jsonParsed encoding in ParsedBlockSubscribe with nil options ([#466](https://github.com/solana-foundation/solana-go/issues/466)) ([f20c907](https://github.com/solana-foundation/solana-go/commit/f20c907f5a31824a8d2f117c6fdb047a00292575))


### Performance Improvements

* **base58:** add AVX2 ([#479](https://github.com/solana-foundation/solana-go/issues/479)) ([f839fd7](https://github.com/solana-foundation/solana-go/commit/f839fd705dce460fded8ad92e16c2315bd71eb5e))

## [1.22.0](https://github.com/solana-foundation/solana-go/compare/v1.21.0...v1.22.0) (2026-06-30)


### Features

* add nonce account support ([#456](https://github.com/solana-foundation/solana-go/issues/456)) ([336881c](https://github.com/solana-foundation/solana-go/commit/336881cfbe66902ee0ec07b25dc1912186508a72))
* add sysvars ([#457](https://github.com/solana-foundation/solana-go/issues/457)) ([f777896](https://github.com/solana-foundation/solana-go/commit/f7778964b61f6ac2622a194fb034dd92da59c67f))
* **address-lookup-table:** one-call resolve for message lookups (closes [#262](https://github.com/solana-foundation/solana-go/issues/262)) ([#445](https://github.com/solana-foundation/solana-go/issues/445)) ([34beab1](https://github.com/solana-foundation/solana-go/commit/34beab1e231b6e85b7232361997d70bdd79825ef))
* **rpc:** add getTransactionsForAddress client method (closes [#343](https://github.com/solana-foundation/solana-go/issues/343)) ([#450](https://github.com/solana-foundation/solana-go/issues/450)) ([9e538c8](https://github.com/solana-foundation/solana-go/commit/9e538c84246ef1a3abfbcc96cac7a3196889b479))
* **rpc:** forward minContextSlot in 4 remaining JSON-RPC endpoints ([#448](https://github.com/solana-foundation/solana-go/issues/448)) ([c176402](https://github.com/solana-foundation/solana-go/commit/c176402c339e25c704f4eba9be540d56f770feb0))
* **rpc:** forward MinContextSlot in getBalance/getLatestBlockhash/getSlot/getTokenAccountBalance ([#442](https://github.com/solana-foundation/solana-go/issues/442)) ([b8e70e8](https://github.com/solana-foundation/solana-go/commit/b8e70e8c5cdd1229c6126f00090527664aa8496c))
* **zk:** add ElGamal & AES key derivation ([#413](https://github.com/solana-foundation/solana-go/issues/413)) ([9fcbf0c](https://github.com/solana-foundation/solana-go/commit/9fcbf0ced8af5b5ad975e45999478b5c36c3e65a))


### Bug Fixes

* **message:** surface typed `ErrAddressTablesNotSet` from AccountMetaList (closes [#280](https://github.com/solana-foundation/solana-go/issues/280)) ([#441](https://github.com/solana-foundation/solana-go/issues/441)) ([a87922d](https://github.com/solana-foundation/solana-go/commit/a87922db64914ec510f0bd3994fa97f9e8cb41cc))
* **rpc:** default simulateTransaction Accounts.Encoding to base64 (closes [#446](https://github.com/solana-foundation/solana-go/issues/446)) ([#447](https://github.com/solana-foundation/solana-go/issues/447)) ([2697614](https://github.com/solana-foundation/solana-go/commit/26976146120a5030f35cd108d6a1257554c51cfa))
* **token,token-2022:** Build() sets Impl to *T, matching DecodeInstruction (closes [#222](https://github.com/solana-foundation/solana-go/issues/222)) ([#440](https://github.com/solana-foundation/solana-go/issues/440)) ([38c57db](https://github.com/solana-foundation/solana-go/commit/38c57dbfbc5f1b18fffa9bbc029f867f8a9116c5))
* **token,token-2022:** per-instruction ProgramID override (closes [#254](https://github.com/solana-foundation/solana-go/issues/254)) ([#439](https://github.com/solana-foundation/solana-go/issues/439)) ([f489aac](https://github.com/solana-foundation/solana-go/commit/f489aaced7390fc7bd0fb2ceed2773f2414992d7))
* **ws:** surface subscription request errors to Recv (closes [#175](https://github.com/solana-foundation/solana-go/issues/175)) ([#449](https://github.com/solana-foundation/solana-go/issues/449)) ([725147a](https://github.com/solana-foundation/solana-go/commit/725147a6691fa580d392ec7ccf844da41d4ddafe))

## [1.21.0](https://github.com/solana-foundation/solana-go/compare/v1.20.0...v1.21.0) (2026-05-25)


### Features

* **rpc:** add NewWithCommitment / NewWithTimeout / NewWithTimeoutAndCommitment ([#436](https://github.com/solana-foundation/solana-go/issues/436)) ([e93ff5e](https://github.com/solana-foundation/solana-go/commit/e93ff5e937733daca5fed01c362961c4c8aead25)), closes [#414](https://github.com/solana-foundation/solana-go/issues/414)
* **rpc:** forward MinContextSlot in getProgramAccounts and getTokenAccounts ([#431](https://github.com/solana-foundation/solana-go/issues/431)) ([17984a5](https://github.com/solana-foundation/solana-go/commit/17984a55c17ab0fc9f308872a43b737601d6a8da))
* **rpc:** support EncodingJSON in GetTransaction ([#420](https://github.com/solana-foundation/solana-go/issues/420)) ([b906b70](https://github.com/solana-foundation/solana-go/commit/b906b70527a5dfed358090e27dd7f4a7f12749c3))
* **wallet:** derive PrivateKey/Wallet from BIP-39 mnemonic ([#429](https://github.com/solana-foundation/solana-go/issues/429)) ([89ef706](https://github.com/solana-foundation/solana-go/commit/89ef706472ad49a9622a058497852711f7bd3771))
* **ws:** support dataSlice in AccountSubscribe ([#433](https://github.com/solana-foundation/solana-go/issues/433)) ([fb31fb1](https://github.com/solana-foundation/solana-go/commit/fb31fb13b42141bb6067c7447b8618e7e848b97b))
* **ws:** support dataSlice in ProgramSubscribe ([#434](https://github.com/solana-foundation/solana-go/issues/434)) ([950b110](https://github.com/solana-foundation/solana-go/commit/950b110b8f369de33143705cfba0b8da7d240d6f))
* **ws:** support enableReceivedNotification in SignatureSubscribe ([#432](https://github.com/solana-foundation/solana-go/issues/432)) ([810f171](https://github.com/solana-foundation/solana-go/commit/810f171ff933c1508e9526a2a536a287cac7c386))


### Bug Fixes

* **rpc:** support EncodingJSON in GetBlockWithOpts ([#419](https://github.com/solana-foundation/solana-go/issues/419)) ([eee363a](https://github.com/solana-foundation/solana-go/commit/eee363a738642efc6006cdce863689d49afc712c))
* **ws:** reject EncodingJSONParsed in BlockSubscribe ([#426](https://github.com/solana-foundation/solana-go/issues/426)) ([bf130a2](https://github.com/solana-foundation/solana-go/commit/bf130a2a69b0a3f0462f8119c6b03dd1e9282cf8))
* **ws:** use spec "showRewards" key in blockSubscribe params ([#430](https://github.com/solana-foundation/solana-go/issues/430)) ([6969f12](https://github.com/solana-foundation/solana-go/commit/6969f121e5700803befeb089e9dc4bbecfdb5f89))
* **ws:** use uint64 for params.Subscription in incoming notifications ([#427](https://github.com/solana-foundation/solana-go/issues/427)) ([427de1a](https://github.com/solana-foundation/solana-go/commit/427de1a9f438b658dd649ba6f13ba81558192ee1))

## [1.20.0](https://github.com/solana-foundation/solana-go/compare/v1.19.0...v1.20.0) (2026-05-08)


### Features

* **jsonrpc:** add CustomHeader http.Header for multi-value headers ([20b37ba](https://github.com/solana-foundation/solana-go/commit/20b37ba403c438ebe914b43ff7081f9598832d0c))


### Performance Improvements

* migrate to curve25519-voi for ed25519 operations ([20713fb](https://github.com/solana-foundation/solana-go/commit/20713fbbe52d4d20cab792a702771790346f19c7))

## [1.19.0](https://github.com/solana-foundation/solana-go/compare/v1.18.0...v1.19.0) (2026-04-23)


### Features

* is token mint classifier ([4f72982](https://github.com/solana-foundation/solana-go/commit/4f72982442c9b3c166b72dbb2de730f58b575539))


### Bug Fixes

* enhance getUint64 function to handle string inputs ([5309095](https://github.com/solana-foundation/solana-go/commit/53090952ffc598c1870617b1727179135994ec65))
* keep websocket request IDs within JSON-safe range ([8ed3105](https://github.com/solana-foundation/solana-go/commit/8ed31050f7af62f26b5615f40546bb498cab9219))
* **message:** json version detection ([1fd2201](https://github.com/solana-foundation/solana-go/commit/1fd2201431de71d9164d281eef2c62f858fb5016))
* **message:** use gojson ([8d211d5](https://github.com/solana-foundation/solana-go/commit/8d211d5dc9e610b54fb84f662d83e2f55668e9d4))
* reject malformed ed25519 private keys in PrivateKeyFromBase58 ([edcedcc](https://github.com/solana-foundation/solana-go/commit/edcedcc2ba5ebd01c65baf64b8a22bf879cb0d55))
* **rpc:** match ParsedTransactionMeta to TransactionMeta ([a0f95c2](https://github.com/solana-foundation/solana-go/commit/a0f95c23eac6031c0f44e3095b763da531b8b2b7))

### Performance Improvements

* **json:** swap encoding/json and jsoniter for goccy/go-json ([c445f76](https://github.com/solana-foundation/solana-go/commit/c445f76c249d944731983fd720c2a9e6a874dc62))
* **transaction:** add cap hints and use pk instead of str ([91e8cec](https://github.com/solana-foundation/solana-go/commit/91e8cec9785fccd2663f28e61c8cc5353f38c419))


## [1.18.0](https://github.com/solana-foundation/solana-go/compare/v1.17.0...v1.18.0) (2026-04-16)


### Features

* add getters to txn with meta
* add token-2022 extensions 
* stake state types & ext tests 
* vote program complete 

### Bug Fixes

* allign rpc client with agave 
* memo program parity 

### Performance Improvements

* **message:** eliminate complex scans, struct copies, and redundant allocs
