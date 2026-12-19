# Contract Redeploy: V4 Only, Audit Fixes, Safe + Timelock, Deterministic Addresses

| | |
|---|---|
| **Version** | 1.24 |
| **Status** | Deployed to Arbitrum Sepolia (2026-12-18, proxy redeployed 2026-12-19) |
| **Date Created** | 2026-12-15 |
| **Last Updated** | 2026-12-19 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-15 | Initial draft |
| 1.1 | 2026-12-15 | Owner decisions applied. §2 DoD: fee-model, distribution and gate items added; comment item narrowed to SPDX only. §3.3: exact-output row now supports exact-output with correct fees instead of reverting; init-gate row adds a `beforeAddLiquidity` gate; `lp-fee-untracked` row replaced (pool LP fee is 0, so no LP fee accrues in the position). New §3.9 Fee model and distribution: trade fee 0.2% + LP fee 0.3%, both IDRX, taken by the hook on every venue; trade fee 30/70 split equally; LP fee 20/80 split by activity points; carry-over when no points. §5.1 storage: fee and activity fields. §5.2 renames: `swapFeeBps` → `tradeFeeBasisPoints`, `accumulatedFees` → `accumulatedTradeFees`. §5.3: `_bookLiquidityFees` deleted; `callerDelta = principal + fees` verified in `v4-core/src/PoolManager.sol:171`, UNVERIFIED mark removed. §5.4: vote functions add points; `distributeFees` rewritten. §5.5 hook: two fees, four swap cases, two gates, `withdrawFees`. §6: swap fee breakdown and custodian fee view. §8: tests for four swap cases, venue parity and distribution. §9: D1 decided (keep SPDX only, remove `@custom:oz-upgrades` and banners); D3 narrowed to emergency-withdraw tokens; decided items listed. §3.3 `active-custodian-mark-asymmetry` row: `_markActiveCustodian` → `_recordActivity`. |
| 1.2 | 2026-12-16 | Burning removed from mint. §5.3 `executeMint`: `_burnUnused` line and the burn paragraph deleted; unused stock is refunded to the executing custodian like unused IDRX; `_refund` now takes the token. §5.3 internal-function table: `_burnUnused` row deleted, `_refund` signature updated. §5.8 call flow: "refund / burn unused" → "refund unused IDRX and stock". §8: refund test renamed and `test_executeMint_burnsNothing` added. §9: D6 moved from Open to Decided ("executeMint only mints, never burns"). |
| 1.3 | 2026-12-16 | Two governance speeds and the wallets. §2 DoD: guardian role and treasury Safe. §3.5 rewritten: wallet table (admin Safe and treasury Safe owners, custodians, agent wallet without multisig, deployer), 48-hour timelock only for major moves, direct `GUARDIAN_ROLE` path for unpause, agent pause, agent revoke and custodian revoke, agent key-leak steps, roles table with a guardian column. §3.4 revoked-custodian row: revoke is now direct. §4: Storage, Protocol, Ops and AgentTaskManager entries updated. §5.1: `GUARDIAN_ROLE`. §5.3: `initialize` takes `guardian_`; `unpause`/`unpauseHook` move to `GUARDIAN_ROLE`; new `revokeCustodian` stub (size UNVERIFIED). §5.4: new `revokeCustodian`. §5.6: constructor takes guardian and agent (Before checked at `src/AgentTaskManager.sol:162`); `Pausable`, `pause`, `unpause`, `revokeAgent`. §5.8: two Safes, guardian in `initialize` and the `AgentTaskManager` constructor, protective call flow. §8: tests for two speeds, agent kill switch, proxy size. §9: D3, D4, D8, D7a decided; D7b (Safe salt nonces), D9 (custodian set) and D10 (fee changes stay on the timelock) open. |
| 1.4 | 2026-12-16 | §3.5: env names for the Safe owners, custodians and agent wallet listed; `DEMO_CUSTODIAN_1..3` address vars added to `.env` and checked against their keys. |
| 1.5 | 2026-12-16 | D9 decided: custodians are `CUSTODIAN_1..5` only, 3 of 5; `DEMO_CUSTODIAN_1..3` get no role. §3.5 wallet table updated. §9: D9 moved from Open to Decided. |
| 1.6 | 2026-12-16 | Timelock delay 48 → 24 hours everywhere outside the changelog (§2, §3.5, §3.9, §5.8 `86_400`, §9). §3.5: fee increases on the timelock, fee decreases direct via `GUARDIAN_ROLE`; note that `updateDelay` can raise the delay later. §5.3 `unpause` Before line trimmed. §5.4: fee setters with `_requireFeeChangeAllowed` (Before checked at `src/PulsarProtocolOps.sol:400-410`). §8: fee-direction and 24-hour tests. §9: D2, D10, D11 decided. |
| 1.7 | 2026-12-16 | §9: D5 (drop the `V4` prefix) and D7b (Safe salt nonces from fixed labels) decided. D12 and D13 listed as open (they were inline questions in §4 and §5.4). |
| 1.8 | 2026-12-16 | §9: D13 decided (fold the AgentTaskManager deploy into `Deploy.s.sol`, delete the old script). |
| 1.9 | 2026-12-16 | §9: D12 decided (trade-pot custodian part goes to treasury when no custodian holds the role); §5.4 note updated. No open decisions remain. |
| 1.10 | 2026-12-16 | §8 Re-audit row: stays 3 passes, and starts only after the owner confirms. |
| 1.11 | 2026-12-16 | Owner approved the plan. Smart-contract implementation findings recorded. Deviations: (1) `PulsarSwapHook` inherits `BaseHook`, not `BaseHookFee`, and implements `_afterSwap` itself, because `BaseHookFee._getHookFee` is `view` and cannot book the two counters; (2) events, errors, `CallbackAction` and `CallbackData` live in `PulsarProtocolStorage`, so the proxy ABI also carries everything Ops emits and reverts with (zero bytecode cost); (3) `grantTradePermission(taskId, TradePermissionTerms terms, deadline, ownerSignature)` takes the terms as one struct to avoid stack-too-deep; the EIP-712 type is unchanged; (4) new `src/PulsarProxy.sol`: OZ 5.6 `ERC1967Proxy` reverts `ERC1967ProxyUninitialized` on empty init data, and putting `initialize` in the init code would make the proxy address chain-specific; `PulsarProxy` allows empty data and CreateX `deployCreate2AndInit` initializes it in the same call; (5) Safes use the SafeL2 1.4.1 singleton `0x29fcB43b46531BcA003ddC8FCB67FFE91900C762` (code checked on 421614 and 11155111), because the Safe app and transaction service index L2 Safes from SafeL2 events; (6) `foundry.toml` pins `solc_version = "0.8.26"`, because CREATE2 addresses depend on bytecode and the auto-detected compiler was 0.8.37; (7) `initialize` sets redeem 50, trade 20 and LP 30 bps (redeem 50 and trade 20 read from the old proxy), so fees apply from block one instead of 24 hours later; (8) carried LP fees join only the custodian pot of the next period, so the treasury does not take its 20% twice; (9) hook `registerPool` is proxy-only (admin path removed); (10) new env `POOL_MANAGER` (`0xFB3e0C6F74eB1a21CC1Da29aeC80D2Dfe6C9a317` on 421614); (11) old fork tests (`test/v4/*`, `AgentTaskManagerFork.t.sol`) replaced by local tests on a fresh `PoolManager` plus `test/utils/PulsarFixture.sol`; the second chain for `test_deploy_sameAddressesOnTwoForks` is Ethereum Sepolia; (12) snapshot JSON is `{"tickers":[{ticker, stockName, idxTicker, totalSupply, priceIdr}]}`; (13) comments also removed from `src/mocks/`. Resolved UNVERIFIED: exact-output delta sign (four cases pass on both token orders), CreateX byte-20 `0x00` guard (`keccak256(deployer ‖ salt)`, read from the verified CreateX source on 421614), `_beforeInitialize` signature, `PulsarStock` constructor order, proxy size (`PulsarProtocol` 24,159 B, margin 417 B). Result: 86 Foundry tests pass (39 protocol, 22 hook, 15 agent, 2 invariant, 3 two-fork deploy, 5 stock). Slither and the pashov re-audit wait for the owner. |
| 1.12 | 2026-12-16 | Backend implementation recorded (§4 backend, §5.9). Deviations: (1) `timelock_operations` has a composite key `(operation_id, call_index)` instead of `id`, because `scheduleBatch` emits several `CallScheduled` logs with one id; the API `id` is `<operation_id>-<call_index>`; (2) the indexer is a `Start(ctx)`/`Stop()` pair (go-style) instead of `Run(ctx)`, and reads `TIMELOCK_INDEXER_START_BLOCK` (the timelock deploy block) instead of a lookback so no early operation is missed; (3) new `service/public/governance_service.go` (`ListPendingOperations`) because a handler calls one service, never a repository; (4) repository method names `CreateIfMissing`, `MarkCallExecuted`, `MarkOperationCancelled`, `FindScheduled` replace `Upsert`, `MarkStatus`, `ListPending`; (5) new `src/contracts/trade_permission.go` (the signed terms passed through `AgentContractClient.GrantTradePermission`) and `src/app/core/app_error.go` (one global `AppError`, used by the arm validation); (6) arm request gains `side`, `ticker`, `owner_signature`, `signature_deadline`; (7) `task_service.go` split by stage into `task_arm_service.go`, `task_execution_service.go`, `task_sub_task_retry_service.go`; (8) `task_lifecycle_service.go`, `custodian/execution_service.go`, `custodian/redeem_service.go` and `handlers/custodian/mint.go` needed no change: their contract names are unchanged. UNVERIFIED resolved: `TransferIndexerCheckpointRepository` takes the id as a parameter, so row id `2` works without change. |
| 1.13 | 2026-12-16 | Agent permission redesigned for the fund-manager goal (D14). New §3.10: buys of any listed ticker against an IDRX budget, sells of any stock the owner holds bounded by a per-token allowance the owner grants when the agent asks, latency measured before the redesign is judged. §3.3 `budget-unit-mismatch` row: mitigation changed from locking side and ticker to an IDRX-only budget. §5.6: `TradePermission`, `TradePermissionTerms`, EIP-712 type and `executeTrade` checks rewritten; `SideMismatch` and `TickerMismatch` deleted. §4: impacted files for the change. §8: budget-unit rows replaced, latency row added. §9: D14 decided; D15 and D16 open. Status back to In Review until the owner approves v1.13. |
| 1.14 | 2026-12-16 | Scope narrowed by the owner: this plan now changes the smart contract only (audit fixes plus the §3.10 permission). §4 `v1.13 agent permission change`: backend and frontend items moved out to separate plans, written later after the owner reviews the backend. The backend and frontend edits already in the working tree (v1.12 row, frontend fork) stay uncommitted and untouched for that review. §3.10 sell flow and latency are kept as the target behaviour; their backend and frontend work belongs to the separate plans. |
| 1.15 | 2026-12-16 | v1.13 and v1.14 content removed on the owner's instruction: the fund-manager permission is dropped, not deferred. §3.10 deleted. §3.3 `budget-unit-mismatch` row, §5.6, §4 and §8 budget-unit row restored to v1.12 (side and ticker locked; budget in IDRX for a buy and in stock tokens for a sell). §9 D14 removed and Open back to none. Status back to Approved, in implementation. Scope: smart-contract audit fixes and adjustments. |
| 1.16 | 2026-12-17 | Re-audit of the v1.11 code (pashov pass 1 of 3, 12/12 agents, scan `20261216-195945`, commit `2e36c82` plus working tree; Slither 65 results) failed: 9 findings at or above 75. Loop stopped after pass 1 because the code must change; a fresh 3-pass audit runs after the fixes. New §3.10 with the owner's decisions R1–R10 (2026-12-17). §3.9: `distributeFees` is guardian-only and `requestMint` gives no activity point; the "Known limit" line replaced. §3.4: revoked-custodian votes row removed (now fixed by R9); spot redeem fee and partial-fill rows reworded (accepted, R4 and R8). §4, §5.11, §8 and §9 (D14–D21) extended for R1–R10. Wiring dry run recorded: `forge test` 86 pass on the Arbitrum Sepolia fork, including the three deploy-wiring tests. Status In Review until the owner approves v1.16. |
| 1.17 | 2026-12-17 | Owner decisions after v1.16 review. New R11 in §3.10: activity points are given only when a mint proposal or redeem request closes at the threshold, and only to current custodians on the winning side; votes give no point on their own (closes the two-custodian collusion left in v1.16). §3.9 activity-point bullet and Known limit rewritten. §5.11: `_countActiveVotes` and `_recordActivity` replaced by `_tallyAndReward`; size paragraph: the owner allows moving functions out of `PulsarProtocol` into Ops through the existing `delegatecall` stubs when it does not fit (D23), reported in the result. New R12: a test checks that every `_delegateToOps` stub selector exists in `PulsarProtocolOps`. §4 `PulsarProtocol.sol` item, §8 rows (R11, R12) and §9 (D22–D24) updated. |
| 1.18 | 2026-12-17 | §8 Re-audit row: 1 pass (12 agents) plus Slither on the fixed code, with the memory ledger handed to the agents, instead of 3 passes; a further single pass runs only if that pass raises a new finding at 75 or above (owner, 2026-12-17: 3 passes cost too much quota). §9: D25 added. |
| 1.19 | 2026-12-17 | Owner: the frontend and backend follow-up of the re-audit fixes goes in this plan, not a separate one; plan approved. §3.10 R6: the Execute warning moves into this plan. New §3.11 (app follow-up): Distribute button removed from the custodian fee panel (R2), expired mint proposals get a "Close expired" action that reuses the existing execute-reject record endpoint (R7), the Execute Mint warning (R6), readable messages for `ProposalExpired`, `ProposalNotExpired` and a locked pool (R5), ABIs regenerated. §4 v1.19 items, §5.12 code shape, §6 lo-fi, §8 rows and §9 D26 added. R10 stays deferred (D21). |
| 1.20 | 2026-12-17 | v1.16–v1.19 implemented. Contract: R1–R12 as in §5.11. Sizes: `PulsarProtocol` 24,573 B (margin 3 B), so no function moved under D23; `PulsarProtocolOps` 12,954 B; `PulsarSwapHook` 6,887 B. `forge test`: 110 pass, 0 fail (86 before + 24 new rows of §8; `test_distributeFees_liquidityFeesSplitByPoints` rewritten for points at close). Resolved UNVERIFIED: `_beforeDonate` as `pure` override compiles; the locked-pool and donate reverts are exactly `WrappedError(hook, hookSelector, PoolLocked/DonationsDisabled, HookCallFailed)`; viem 2.50.4 keeps undecoded revert data in `ContractFunctionRevertedError.raw` (read in `viem/errors/contract.ts:258`, decoder checked once on those bytes with a scratch script outside the repo). Deviations: (1) `foundry.toml` `fs_permissions` gains read access to `src/PulsarProtocol.sol` and `out/PulsarProtocolOps.sol/PulsarProtocolOps.json` for the R12 test; (2) all new tests live in `test/PulsarProtocol.t.sol`, the hook tests need the proxy fixture; (3) `RequestQueue` reads the clock once at mount (`useState(() => Date.now())`) because the React purity lint rejects `Date.now()` in render; (4) the swap error ABI also lists the hook's `EnforcedPause`, so a paused hook now hits the existing "Trading is paused." message. App: ABIs regenerated (frontend JSON/TS, backend `abigen`); `go build ./...` and `go vet ./src/abi/` pass; `npm run build` passes; `npm run lint` reports 3 errors in files this change does not touch (`ArmPanel.tsx:133`, `QuasarPanel.tsx:46`, `SiweAuthContext.tsx:157`, setState in effect). Manual anvil check and the re-audit wait for the owner. |
| 1.21 | 2026-12-18 | Re-audit (1 pass + Slither, 2026-12-18) raised one new finding at 75: `pulsarprotocolops\|executereject\|redeem-no-exit`. Owner: fix it, run one last audit pass, then deploy whatever it finds (D27). New §3.12 (R13: redeem requests expire after 7 days, `closeExpiredRedeem` refunds the user, callable by anyone; `requestRedeem` moves into Ops under D23 to make room), §4 v1.21 items, §5.13 code shape, §6 queue line, §8 rows, §9 D27. Other findings of that pass stay as decided (R4, R6, R10). |
| 1.22 | 2026-12-18 | v1.21 implemented: R13 as in §5.13 (`requestRedeem` moved to Ops, `_quoteStockToIdrx` moved to storage). Sizes: `PulsarProtocol` 24,150 B (margin 426 B), `PulsarProtocolOps` 14,631 B. `forge test`: 115 pass, 0 fail. ABIs regenerated; `go build ./...`, `go vet ./src/abi/`, `tsc --noEmit`, eslint on the changed files and `npm run build` pass. Last audit: started, 1 of 12 agents finished (no new finding: it re-raised known R4 `spot-price-fee-manipulation` and known leads), 11 stopped on the API rate limit; owner stopped the audit and ordered the deploy (D27). Deployed on Arbitrum Sepolia (421614) by `0x5617…CAE4`, 8 transactions from block 338632448: adminSafe `0x8Ce857C4F0a645A14075Fc9983d5E66773a3Ed6F`, treasurySafe `0xaFA1642844103C79864C50823C691d998b7218AF`, timelock `0xb77dE6633C51CeC1B70349BE1D0cF218b32D4432`, implementation `0xB259e1e0d416d2A9869eeFfCF1160208e3A1148A`, operations `0x24A689bf6316316D4F579244ec125922Ac7fdf52`, proxy `0xf5633871aB5b3e10F28D485c0a859824e2A52E34`, hook `0xE9E9d44ec8de186A15867827219E0959554e68Ec`, agentTaskManager `0x5Ad9BbeB4Bb4eeE611875F68467cF19189F70558`. On-chain check: ops, hook, PoolManager, IDRX, treasury wired; timelock holds admin, deployer does not; admin Safe holds guardian; 5 custodians; delay 86400 s; both Safes 2-of-3; fees 50/20/30 bps. `POOL_MANAGER` set in `smart-contract/.env` from §3.10 (code checked on chain). Frontend `.env.local` and backend `.env` updated with the new addresses and `TIMELOCK_INDEXER_START_BLOCK=338632448`. Not done (separate approval): IDRX mint, re-mint, DB `stocks.contract_address`, commit. |
| 1.23 | 2026-12-18 | Re-mint done (§3.7). Snapshot: 8 tickers from DB `stocks`, old `totalSupply` from old proxy `0x2044…8f5A`, Yahoo IDX `regularMarketPrice` at about 04:30 UTC (BUMI 132, ENRG 585, BBRI 2940, BRPT 610, PTRO 2150, BMRI 3880, BBCA 5850, BDMN 4660). Owner chose to mint IDRX instead of moving it between custodians: deployer minted 1,000,000,000,000 raw IDRX (Rp10 bn) to custodian 1 (tx `0x92dd…67bc`). `Remint.s.sol` broadcast 40 transactions, all status 1; pool prices read back equal the Yahoo prices; IDRX used 406,094,208,000 raw. New stock contracts: BUMIP `0x47c3c8985B4C8212591f3ba1997650cfe111ADf3`, ENRGP `0x65977F7De6b97dA14946deDF735e851BcE0Dfb48`, BBRIP `0x0012Ba0e461C52b8505BF76A2f4ca7C51BfeDCA6`, BRPTP `0x098969aE72F8F3c0D7A488de88151D74Be372Ba3`, PTROP `0x8D218bd670743C204B740ebbd4217552427B942b`, BMRIP `0xc9F4aB5f80159D57c1Ad34642d8D91FE1B7649FE`, BBCAP `0x95D4D8cb464685414D38eBedFc37213905Fc05D6`, BDMNP `0x55cde094AF34cc1d0505993E0A4283dd789BDDC7`. DB `stocks.contract_address` updated for the 8 rows. `smart-contract/.env`: `PULSAR_PROTOCOL_PROXY` now the new proxy, old kept as `OLD_PULSAR_PROTOCOL_PROXY`. Not done: Fly secrets and redeploy of `pulsarfi-api`, frontend hosting env and rebuild, commit. |
| 1.24 | 2026-12-19 | Re-mint price fix (§3.7). The 1.23 re-mint priced 1 token at one share (`Remint.s.sol` `tokenAmount * priceIdr * 100 / 1e18`), but the app treats 1 token = 1 lot = 100 shares, so every pool was 100x too cheap. A pool key is set once per ticker and `emergencyWithdraw` locks the pool, so the pools could not be repriced on that proxy. Fix: `Remint.s.sol` multiplies by `LOT_SIZE = 100`; `Deploy.s.sol` proxy salt label `pulsar.proxy` -> `pulsar.proxy.v2`. Redeploy at block 338918188 reused the Safes, timelock, implementation and ops (idempotent CREATE2) and deployed a new proxy `0x09F1233144849445d48B6bCAcCC93964535f339a`, hook `0x9d040851332e30C46Af6d3B17A6Ccc67dc7d68EC` and AgentTaskManager `0xeAE79D8a61781B4B6fffe9bfE5E6fd5577266915`. Deployer minted 50,000,000,000,000 raw IDRX to custodian 1; re-mint used 40,609,420,800,000 raw IDRX (40 transactions, all status 1). Read-back: 1 BRPTP = 61,000 IDRX, supplies unchanged. DB `stocks.contract_address` updated for 8 rows. Old proxy `0xf563...2E34` and its stock tokens are abandoned. |

## 1. Problem Statement

The contracts on Arbitrum Sepolia (proxy `0x204488318C0E75978B3c851382Aa83f3065a8f5A`) carry four problems.

1. **Dead V2 code and dead storage.** The Uniswap V2 router, `migrateV2ToV4`, `fundMintLiquidity`, `setRouter`, `src/helpers/`, `src/interfaces/` and the V2 scripts are still in the build. The proxy has been upgraded several times, so its storage still holds `router`, `__deprecatedDestination`, `mintLiquidityFunding` and `isV4Migrated`. Nothing reads them.
2. **Security findings.** A 3-pass pashov `solidity-auditor` scan and a Slither 0.11.3 run were made on commit `2e36c82`. The pashov scan reported 23 findings and 45 leads (`smart-contract/.solidity-auditor/runs/20261214-210049/full-report.md`). Slither reported 83 results, and only one of them is real: `arbitrary-send-erc20` in `AgentTaskManager.executeTrade` (`smart-contract/.solidity-auditor/runs/20261214-slither/`). The most severe findings:
   - exact-output sells pay no protocol fee;
   - any address can initialize a stock pool first and block `executeMint` for that ticker;
   - liquidity is added at whatever the spot price is;
   - one custodian can veto, or vote both approve and reject;
   - the agent key can open a task with a budget for any owner, without the owner agreeing.
3. **One EOA holds the admin key.** `DEFAULT_ADMIN_ROLE` on the proxy, the hook and `AgentTaskManager` belongs to the deployer EOA. That one key can upgrade the proxy with no delay and no second signer.
4. **Addresses differ on every chain.** All contracts are deployed with plain CREATE. A deploy for a hackathon on another chain gives new addresses, and the backend, the frontend and the docs all have to change.

The source also carries long comments, and many variable names are abbreviated (`d`, `d0`, `req`, `idrxBal`, `feeBps`, `sqrtP`). Both go against `~/coding-style-skill` (`comments`, `naming`).

## 2. Definition of Done

- [ ] No V2 symbol, file, remapping or script is left in `smart-contract/`. `forge build` passes.
- [ ] `src/v4/` is renamed to `src/hooks/`.
- [ ] The new storage base has no `router`, `__deprecatedDestination`, `mintLiquidityFunding` or `isV4Migrated`.
- [ ] Every pashov finding is fixed, removed with V2, or listed under "Accepted" in §3.4 with a reason. Each fixed finding has a Foundry test that fails on the old code and passes on the new code.
- [ ] Slither is re-run on the new code and has no result above Informational that is not triaged in this plan.
- [ ] `src/` has no comment except the `// SPDX-License-Identifier` line (decision D1). No abbreviated identifier is left (see the rename table in §5.2).
- [ ] Every pool is created with LP fee 0. The hook takes a trade fee (0.2%) and an LP fee (0.3%), both in IDRX, on buys and sells, for exact-input and exact-output. A swap sent straight to Uniswap V4 pays exactly what a swap through PulsarFi pays.
- [ ] Only the proxy can initialize a pool with this hook and add liquidity to it.
- [ ] `distributeFees` pays the trade fee 30% treasury / 70% split equally among custodians who still hold the role, and the LP fee 20% treasury / 80% split by activity points of the period. With zero points, the custodian part of the LP fee is carried to the next period.
- [ ] `DEFAULT_ADMIN_ROLE` on the proxy, the hook and `AgentTaskManager` is held by an OZ `TimelockController` with a 24-hour minimum delay. Its only proposer and executor is the admin Safe 2-of-3. The admin Safe also holds `GUARDIAN_ROLE` on the proxy and `AgentTaskManager` for the direct protective actions in §3.5. `treasury` is the treasury Safe 2-of-3. The deployer EOA holds no role when the deploy ends.
- [ ] Two independent deploys of the same deploy script give the same addresses on both chains for: the Safe, the timelock, the implementation, the ops contract, the proxy, `AgentTaskManager` and every `PulsarStock`. One deploy runs on an Arbitrum Sepolia fork and the other on a second chain's fork. Only the hook address differs.
- [ ] Every ticker of the old proxy exists on the new proxy. Its full old `totalSupply` sits in the protocol's V4 position, priced at the Yahoo IDX price read at re-mint time, paired with existing mock IDRX `0x03b53A71C5517907006EAb512A31C1eD5a56Ae64`.
- [ ] The backend watches the timelock for `CallScheduled`, `CallExecuted` and `Cancelled`. It serves the pending operations at a public endpoint.
- [ ] The frontend shows a banner on every page while at least one operation is pending. The banner names the action and counts down to the time it can run.
- [ ] Backend and frontend ABIs, env examples and the `stocks.contract_address` rows point at the new contracts.

## 3. Feature Description

### 3.1 Contract layout after the change

Measured with `forge build --sizes` on `2e36c82`, with via-IR and 200 optimizer runs:

| Contract | Runtime size | Margin to 24,576 B |
|---|---|---|
| `PulsarProtocol` | 24,178 B | 398 B |
| `PulsarProtocolOps` | 13,025 B | 11,551 B |
| `PulsarSwapHook` | 7,008 B | 17,568 B |
| `AgentTaskManager` | 10,096 B | 14,480 B |

With `optimizer_runs = 1`, `PulsarProtocol` is 23,548 B and `PulsarProtocolOps` is 12,971 B. Merged into one contract, the two come to about 36 KB. Removing V2 takes out `migrateV2ToV4`, `fundMintLiquidity`, `setRouter`, `setIDRX` and their stubs, but the audit fixes add code. **One contract does not fit under EIP-170.** The owner's condition for a single contract ("if it fits") is not met. The plan therefore keeps the existing pattern that `solidity-style` names for this case: a UUPS proxy plus one delegatecall target that shares the same storage base. The split is the same as today, without the V2 code.

| File | Responsibility |
|---|---|
| `src/PulsarProtocolStorage.sol` | Constants, structs, state variables and the context overrides. Nothing else. |
| `src/PulsarProtocol.sol` | Entry point: `initialize`, mint, redeem, swap, V4 callback, pause, views, delegate stubs. |
| `src/PulsarProtocolOps.sol` | Delegatecall target: votes, execute-redeem and reject paths, add and withdraw liquidity, fee distribution, KYC, admin setters. |
| `src/hooks/PulsarSwapHook.sol` | Protocol swap fee in IDRX. Gates pool initialization. |
| `src/PulsarStock.sol` | ERC-20 per stock. Deployed with CREATE2, salt = ticker. |
| `src/AgentTaskManager.sol` | Agent trade guardrails. Redeployed with fixes. |

Which function lands in which contract is decided by the measured size after the change. The split above is the starting point (UNVERIFIED until `forge build --sizes` runs on the new code).

### 3.2 V2 removal

Deleted:
- `router`, `setRouter`, `RouterUpdated`;
- `migrateV2ToV4`, `V2ToV4Migrated`;
- `fundMintLiquidity`, `mintLiquidityFunding`;
- `isV4Migrated`, `__deprecatedDestination`;
- `src/interfaces/`, `src/helpers/`;
- the scripts `OfficialUniswapV2.s.sol`, `TopUpPairAndSync.s.sol`, `V4Cutover.s.sol`, `Upgrade.s.sol` and `Mint200kTokensLive.s.sol`, plus `script/artifacts/`;
- the V2 remappings and the `fs_permissions` entry for `script/artifacts` in `foundry.toml`.

`setIDRX` is also deleted. IDRX is set once, in `initialize`. This closes three leads: `setidrx|idrx-swap-breaks-escrow`, `executetrade|cached-idrx-address` and `collectv4fees|hook-idrx-mismatch`. The `lib/v2-core`, `lib/v2-periphery` and `lib/solidity-lib` submodules are left on disk, because AGENTS.md forbids editing `lib/`. Only their remappings go.

Three findings disappear with V2, because the code they point at no longer exists: `migratev2tov4|*` (balance sweep, pre-init DoS, single-custodian sandwich, pause guard), `topuppairandsyncscript|run|unsynced-donation-skim` and `v4cutoverscript|*`.

### 3.3 Audit fixes

| Finding (key) | Conf | Fix |
|---|---|---|
| `pulsarswaphook\|-gethookfee\|fee-bypass-exact-output`, `pulsarswaphook\|-beforeswap\|fee-bypass-exact-output` | 95 | Exact-output swaps are supported and pay the same fees as exact-input. Rejecting them would make swaps from the Uniswap interface fail whenever the user types the amount to receive. The hook charges the fee on the IDRX leg in all four cases (§3.9, §5.5). |
| `pulsarswaphook\|gethookpermissions\|pool-init-frontrun`, `pulsarprotocol\|-createv4pool\|pool-init-frontrun`, `pulsarprotocol\|executemint\|v4-pool-preinit-dos` | 92 | The hook turns on `beforeInitialize` and `beforeAddLiquidity`. Both revert `UnauthorizedPoolInitializer(sender)` / `UnauthorizedLiquidityProvider(sender)` unless `sender == address(feeConfig)`. The hook address changes, because the flag bits change. |
| `pulsarprotocol\|-v4addliquidity\|missing-liquidity-slippage`, `pulsarprotocol\|executemint\|liquidity-add-no-price-bound`, `pulsarprotocolops\|addv4liquidity\|unbounded-liquidity-add-price`, `pulsarprotocolops\|emergencywithdrawv4\|empty-pool-price-reset` | 75 | Every liquidity add takes `sqrtPriceLowerX96` and `sqrtPriceUpperX96`. `_addLiquidity` reverts `PoolPriceOutOfBounds` when `getSlot0` is outside them. For a mint, the bounds are stored in the proposal, so the voters approve them. |
| `pulsarprotocol\|executemint\|mint-liquidity-leftover`, `pulsarprotocolops\|addv4liquidity\|mint-liquidity-leftover`, `pulsarprotocol\|-v4addliquidity\|mint-liquidity-leftover`, `pulsarprotocol\|executemint\|mint-funding-excess-stranded` | lead | `_addLiquidity` returns the settled amounts. The caller refunds the unused IDRX and stock to the payer. |
| `pulsarprotocol\|executemint\|unvoted-initial-price`, `pulsarprotocol\|-provideminttov4\|unchecked-downcast`, `pulsarprotocol\|executemint\|unchecked-downcast` | lead | The initial pool price moves into `requestMint` and is voted with the proposal. It is checked against `TickMath.MIN_SQRT_PRICE` and `MAX_SQRT_PRICE` with `SafeCast`. `executeMint(proposalId)` takes no price. |
| `pulsarprotocol\|-v4addliquidity\|lp-fee-untracked` | 75 | Pools are created with LP fee 0, and only the proxy can add liquidity, so the position never accrues a fee. The LP fee is taken by the hook in IDRX instead (§3.9). |
| `pulsarprotocol\|requestredeem\|spot-price-fee-manipulation` | 75 | `requestRedeem(ticker, tokenAmount, maximumFeeIdrx)` reverts `RedeemFeeTooHigh` when the fee is larger. The frontend passes the quoted fee plus a slippage margin. A TWAP is not added, because it costs storage writes on every swap. |
| `pulsarprotocolops\|rejectredeem\|approve-reject-not-exclusive`, `pulsarprotocolops\|rejectmint\|…`, `pulsarprotocolops\|approvemint\|…`, `pulsarprotocolops\|approveredeem\|…` | 75 | Each vote function reverts `AlreadyVoted` when the caller has voted on the other side. |
| `pulsarprotocolops\|executeredeem\|single-custodian-initiator-veto`, `pulsarprotocolops\|executerejectmint\|…` | 75 | Any custodian can execute once the threshold is met. `approveInitiator`, `rejectInitiator` and the `requester`-only check on `executeMint` are removed. |
| `pulsarprotocolops\|distributefees\|revoked-custodian-fee-share` | 75 | The loop skips addresses without `CUSTODIAN_ROLE`. |
| `pulsarprotocolops\|distributefees\|fee-stranded-zero-treasury` | lead | `initialize` and `setTreasury` revert `InvalidAddress` on zero. |
| `pulsarprotocolops\|approveredeem\|active-custodian-mark-asymmetry` | lead | Redeem votes also call `_recordActivity`, so they count for the roster and for activity points (§3.9). |
| `pulsarprotocolops\|emergencywithdrawv4\|emergency-withdraw-pause-revert` | 75 | `emergencyWithdrawV4` calls `pause()` only when the hook reports `paused() == false`. |
| `pulsarprotocolops\|emergencywithdrawv4\|withdraw-no-reseed-path` | lead | Recovered tokens go to `treasury` in the same call (decision D3). They never mix with escrow. A reseed goes through `addV4Liquidity` with price bounds. |
| `pulsarprotocol\|requestmint\|ignored-proposal-metadata` | lead | For an existing ticker, `requestMint` reverts `StockMetadataMismatch` when `stockName` or `idxTicker` differs from the stored values. |
| `pulsarprotocol\|swapv4\|migrated-flag-unchecked` | lead | The flag is deleted. |
| `agenttaskmanager\|executetrade\|budget-unit-mismatch` (+ Slither `arbitrary-send-erc20`) | 75 | `TradePermission` stores `side` and `tickerHash`. `executeTrade` drops its `token` argument and derives the token from `side` and `ticker`, so the budget unit is fixed by `side`. |
| `agenttaskmanager\|createtask\|missing-owner-consent` | 75 | `grantTradePermission` takes an EIP-712 signature from the owner over the permission (decision D2). |
| `agenttaskmanager\|executetrade\|zero-min-output` | lead | `executeTrade` reverts `ZeroMinimumOutput` when `minimumOutputAmount == 0`. |
| `agenttaskmanager\|executetrade\|unchecked-decide-row-status` | lead | `executeTrade` requires the cited sub task to have the status `Done`. |
| `agenttaskmanager\|recordsubtasks\|unchecked-subtask-taskid` | lead | `recordSubTasks` reverts `SubTaskTaskMismatch` when `record.taskId != taskId`. |
| `agenttaskmanager\|granttradepermission\|unchecked-downcast` | lead | `SafeCast.toUint64` on the expiry. |
| `pulsarswaphook\|setfeerecipient\|fee-recipient-no-checkpoint` | lead | `setFeeRecipient` is deleted. The fee recipient is `feeConfig` (the proxy), set in the constructor. |
| `pulsarswaphook\|constructor\|zero-pauser-address` | lead | The constructor reverts on a zero pauser. |
| `deployscript\|run\|deploy-missing-ops-wiring` | lead | The new deploy passes the ops address to `initialize`. There is no wiring step after deploy. |
| `mint200ktokenslivescript\|run\|zero-initial-price` | lead | The script is deleted. Re-mint uses the new flow (§3.6). |

### 3.4 Accepted, not fixed

| Item | Reason |
|---|---|
| `fee-rounds-to-zero` (hook buy side, hook sell side, redeem) | Dust below 3.34 IDRX per trade. Every agent found that gas costs more than the fee saved. |
| `pulsarswaphook\|-beforeswap\|fee-on-unfilled-input`, `pulsarprotocol\|swapv4\|partial-fill-input-retained`, `pulsarprotocol\|swap\|swap-partial-fill-stranded`, `agenttaskmanager\|executetrade\|partial-fill-input-stranded` | Needs a swap that reaches the edge of the full-range position. No realistic size was found. The only practical case, an emptied pool, is closed by R5 (the pool is locked to swaps). Decision R8. |
| `pulsarprotocol\|requestredeem\|spot-price-fee-manipulation` (spot price part) | The redeem fee stays a percentage of the spot value. With R5, moving the price costs the hook fee (about 1% round trip), so the attack pays only on very large redeems. Decision R4. |
| `pulsarprotocolops\|emergencywithdrawv4\|single-custodian-liquidity-control`, `pulsarprotocol\|pause\|pause-asymmetric-swap-access` | One custodian can stop trading by design, so an incident can be stopped quickly. Theft needs the admin, which is now the timelock. |
| `pulsarprotocolops\|distributefees\|fee-share-no-checkpoint`, `…\|custodian-transfer-revert-blocks` | Mock IDRX has no blocklist. Fee shares follow the active list at distribution time. |
| `pulsarprotocol\|requestredeem\|zero-amount-redeem`, `…\|redeem-requires-v4-pool` | Every ticker has a pool after the re-mint. A zero redeem only burns the caller's gas. Answer UNVERIFIED: whether to add `InvalidAmount` for zero anyway is a one-line change. |
| `agenttaskmanager\|canceltask\|cancel-keeps-allowance` | A contract cannot revoke an ERC-20 allowance. The frontend already shows the allowance. |
| `agenttaskmanager\|isactive\|view-write-divergence` | `isActive` stays a coarse view. The backend relies on `executeTrade` simulation (AGENTS.md §4). |

### 3.5 Governance: two Safes, a 24-hour timelock for major moves, a direct path for protective moves

**Wallets**

| Role | Kind | Address or owners |
|---|---|---|
| Admin Safe | Safe v1.4.1, 2-of-3 | Owners `0x5617007a51331f4e7241DE852cDc4Bbbe723CAE4`, `0xb31F6f059a400aB1FFf6Cd87a790577C2107fBb7`, `0x42Ce542e2D64A9156C22d6bb1981ccaBc4d66b59` |
| Treasury Safe | Safe v1.4.1, 2-of-3 | Owners `0xD3ABe6Cb5EAe7B9f57C543151F825AD9149Af2D9`, `0x99D7fEBF1EdfC003c29e0B9d99d563078c7330Ba`, `0xb56b64fe42886850fc88f898105a6c42cCe2020C` |
| Timelock | OZ `TimelockController` | Proposer and executor: admin Safe |
| Custodians | EOAs, unchanged | `CUSTODIAN_1..5` from env, threshold 3 of 5 (D9). `DEMO_CUSTODIAN_1..3` get no role. |
| Agent wallet | EOA, unchanged | `0x4580AFAc7A8BB73976d6261f29E62796886D4B11` (backend `AGENT_WALLET`). No multisig: it signs automatically. |
| Deployer | EOA | `0x5617007a51331f4e7241DE852cDc4Bbbe723CAE4`. Holds no role when the deploy ends. |

- **Env names** in `smart-contract/.env`: `SAFE_ADMIN_OWNER_1..3`, `SAFE_TREASURY_OWNER_1..3`, `CUSTODIAN_1..5`, `DEMO_CUSTODIAN_1..3` (address vars added 2026-12-16, each checked against its private key) and `AGENT_WALLET`. The deploy script reads the owners from these.
- **Safe v1.4.1** is canonical on 421614: singleton `0x41675C099F32341bf84BFc5382aF534df5C7461a` and factory `0x4e1DCf7AD4e460CfD30791CCC4F9c8a4f820ec67`, both checked to have code. The two Safes have different owners, so they get different addresses even from the same factory.
- **Treasury.** `treasury` is the treasury Safe, not an EOA. It receives the treasury share of trade and LP fees and the tokens recovered by `emergencyWithdraw` (D3). It holds no role on any contract.
- **OZ `TimelockController`**: `minDelay = 86_400`, `proposers = [adminSafe]`, `executors = [adminSafe]`, `admin = address(0)`. Under OZ v5.6.1 a proposer also receives `CANCELLER_ROLE`.

**Two speeds (D8)**

The 24-hour delay is for major moves, which could take funds or change the rules for users. Protective moves, which can only stop or remove something, go straight from the admin Safe through a new `GUARDIAN_ROLE` with no delay.

| Speed | Signer | Actions |
|---|---|---|
| 24 hours | Admin Safe → timelock | `upgradeToAndCall` (proxy), `setOpsContract`, raising `tradeFeeBasisPoints`, `liquidityFeeBasisPoints` or `redeemFeeBasisPoints`, `setTreasury`, every `grantRole` (including a new custodian or agent), hook admin changes, `updateDelay` on the timelock |
| Direct | Admin Safe (`GUARDIAN_ROLE`) | `unpause` and `unpauseHook` on the proxy; `pause`, `unpause` and `revokeAgent` on `AgentTaskManager`; `revokeCustodian` on the proxy; lowering any of the three fee rates |
| Direct | Any one custodian | `pause` and `pauseHook` on the proxy, as today |

- The delay is 24 hours (D11). It can be raised later, for example for mainnet, with `updateDelay`, which itself goes through the timelock.
- `GUARDIAN_ROLE` cannot grant any role, move any token or raise any rate. The worst a stolen guardian can do is stop trading, remove a custodian or the agent, or lower a fee; the timelock can undo each of these 24 hours later.
- `revokeAgent(address)` and `revokeCustodian(address)` are dedicated functions that call `_revokeRole`. Making `GUARDIAN_ROLE` the role admin instead would also let it grant, so it is not used.
- **Agent key leak.** The admin Safe pauses `AgentTaskManager` within minutes, then calls `revokeAgent`. A new agent wallet is added through the timelock (24 hours). While paused, `executeTrade`, `grantTradePermission` and `createTask` revert, and `cancelTask` still works so users can close their tasks.

**Roles after deploy**

| Contract | `DEFAULT_ADMIN_ROLE` | `GUARDIAN_ROLE` | Other roles |
|---|---|---|---|
| Proxy | timelock | admin Safe | `CUSTODIAN_ROLE`: custodians from env |
| `PulsarSwapHook` | timelock, proxy | none | `PAUSER_ROLE`: proxy |
| `AgentTaskManager` | timelock | admin Safe | `AGENT_ROLE`: agent wallet |

The hook needs no guardian: the proxy holds its admin role, and the guardian reaches it through `PulsarProtocol.unpauseHook`.

### 3.6 Deterministic addresses with CREATE2

| Contract | Deployer | Salt | Same on every chain because |
|---|---|---|---|
| Safe | `SafeProxyFactory.createProxyWithNonce` | `saltNonce` from env | Same singleton, same factory, same initializer (owners, threshold, canonical fallback handler) |
| Timelock | CreateX `deployCreate2` | `deployer ‖ 0x00 ‖ "pulsar.timelock"` | Constructor args hold only the Safe address and constants |
| Implementation | CreateX `deployCreate2` | `deployer ‖ 0x00 ‖ "pulsar.implementation"` | No constructor args |
| Ops | CreateX `deployCreate2` | `deployer ‖ 0x00 ‖ "pulsar.ops"` | No constructor args |
| Proxy | CreateX `deployCreate2AndInit` | `deployer ‖ 0x00 ‖ "pulsar.proxy"` | Init code is `ERC1967Proxy(implementation, "")`. Chain-specific values (IDRX, PoolManager, hook) go in the `initialize` call that runs in the same transaction. |
| `PulsarStock` | Proxy, `new PulsarStock{salt: keccak256(bytes(ticker))}` | ticker | Same proxy and same constructor args |
| `AgentTaskManager` | CreateX `deployCreate2` | `deployer ‖ 0x00 ‖ "pulsar.agent-task-manager"` | Args are proxy, timelock and agent wallet, the same on every chain |
| `PulsarSwapHook` | Arachnid deterministic deployer `0x4e59b44847b379578588920cA78FbF26c0B4956C` | mined with `HookMiner` | **Differs per chain.** The constructor takes that chain's PoolManager. |

- CreateX `0xba5Ed099633D3B313e4D5F7bdc1305d3c28ba5Ed` and Arachnid `0x4e59…956C` both have code on Arbitrum Sepolia (checked). For any other target chain, presence is UNVERIFIED and is checked by the deploy script before broadcast.
- The salt starts with the deployer address. With CreateX permissioned salts, only that deployer can use the salt, so nobody can take the address on a new chain first. Byte 20 = `0x00` turns off the chain-id mix, so the address is the same on every chain (UNVERIFIED against CreateX source, see §8).
- The proxy address must be known before the hook is deployed, because the hook constructor takes `feeConfig = proxy`. The deploy script computes it with `CreateX.computeCreate2Address` and deploys the hook first.
- Mock IDRX on a new chain is out of scope. Arbitrum Sepolia keeps `0x03b5…Ae64`. Another chain passes its own IDRX to `initialize`, and the proxy address does not change.

### 3.7 Re-mint

1. The owner exports a snapshot per ticker from the old proxy and the backend: `ticker`, `stockName` (from `PulsarStock.name()`), `idxTicker` (backend `stocks.idx_ticker`), `totalSupply` (old `PulsarStock.totalSupply()`), and `priceIdr` from the existing endpoint `GET /prices/:ticker?source=idx`, which calls `GetYahooIDX`. It is written to `smart-contract/script/remint-snapshot.json` (git-ignored).
2. `script/Remint.s.sol` reads the snapshot with `vm.readFile`. Per ticker it computes `idrxAmount = totalSupply × priceIdr / 1e18 × 100` (IDRX has 2 decimals), the canonical `sqrtPriceX96`, and bounds of ±1%. It then broadcasts `requestMint` with custodian 1's key, `approveMint` with custodians 2 and 3, and `executeMint` with custodian 1. Custodian 1 holds the IDRX and approves the proxy.
3. The IDRX for pairing is minted by the mock IDRX owner before the script runs. The amount is the sum of `idrxAmount` across tickers, which the script prints in a dry run. This is a transaction on a shared token, so it runs only after the owner agrees.
4. Old holders keep tokens of the old stock contracts. Those contracts are not used anymore.

### 3.8 Timelock notice

- **Backend.** A new `TimelockIndexerService` follows the existing `TransferIndexerService` pattern: poll, confirmations, batch size, checkpoint. It decodes `CallScheduled(id, index, target, value, data, predecessor, delay)`, `CallExecuted(id, …)` and `Cancelled(id)` from the timelock. Rows go to a new `timelock_operations` table. `GET /public/governance/pending` returns the operations that are not yet executed or cancelled, with `readyAt = blockTime + delay` and a decoded action label. The label is decoded from the selector against the proxy, hook and `AgentTaskManager` ABIs, for example `upgradeToAndCall`, `setSwapFeeBasisPoints`, `grantRole`.
- **Frontend.** `GovernanceBanner` sits in `Layout.tsx` above `NavBar`. It polls the endpoint every 60 s. It shows one line per pending operation: action, target contract and a countdown to `readyAt`. When `readyAt` has passed but the operation is not executed, the line says "Ready to execute". The banner is hidden when the list is empty.

### 3.9 Fee model and distribution

**Goal.** PulsarFi is a convenient front door, not a gate. A trader who swaps straight on Uniswap V4 pays the same fees, in the same token, and the same parties get paid.

**Fees on every swap, on every venue:**

| Fee | Rate | Token | Taken by |
|---|---|---|---|
| Trade fee | `tradeFeeBasisPoints` = 20 (0.2%) | IDRX | Hook |
| LP fee | `liquidityFeeBasisPoints` = 30 (0.3%) | IDRX | Hook |
| Uniswap pool LP fee | 0 | — | — |

- The native Uniswap LP fee is always charged in the input token, so a sell would pay it in stock. It cannot be switched to IDRX. The pool therefore uses LP fee 0 (valid: `LPFeeLibrary.isValid` accepts any value `<= MAX_LP_FEE = 1_000_000`, checked in `v4-core`), and the hook takes the LP fee in IDRX.
- **Both fees are a percentage of the IDRX leg of the swap.** The four cases:

| Case | IDRX leg | Where the hook takes the fee |
|---|---|---|
| Buy, exact input (IDRX in is specified) | IDRX in | `beforeSwap`, from the specified input |
| Buy, exact output (stock out is specified) | IDRX in (unspecified) | `afterSwap`, from the unspecified input |
| Sell, exact input (stock in is specified) | IDRX out (unspecified) | `afterSwap`, from the unspecified output |
| Sell, exact output (IDRX out is specified) | IDRX out | `beforeSwap`, on top of the specified output |

The exact sign handling of the `beforeSwap` delta for an exact-output sell is UNVERIFIED against `v4-core` `Hooks.beforeSwap`. It is resolved by `test_swap_feeParityAcrossFourCases`.
- Since the hook runs inside `PoolManager.swap`, a swap through the PulsarFi `swap` function, the Uniswap interface, the Universal Router, an aggregator or a bot pays the same amount. PulsarFi's `swap` adds nothing on top.
- The hook counts each fee separately (`accruedTradeFees`, `accruedLiquidityFees`), so a later rate change cannot mix the two.
- A rate goes up only through the Safe + 24-hour timelock, so the banner shows the new rate before it applies. A rate goes down directly from the admin Safe (`GUARDIAN_ROLE`), because it cannot hurt a trader (D10). The combined cap stays at 1,000 bps.

**Distribution (`distributeFees`, callable only by `GUARDIAN_ROLE`, the admin Safe, once the total reaches `minimumDistributionThreshold`; decision R2):**

| Pot | Treasury | Custodians | How the custodian part is split |
|---|---|---|---|
| Trade fees | 30% | 70% | Equally, among roster addresses that still hold `CUSTODIAN_ROLE` |
| LP fees | 20% | 80% | By activity points of the current period |

- **Activity points.** A point is given only when a mint proposal or a redeem request closes at the threshold (executed, or rejected by three rejects). Each current custodian whose vote is on the winning side gets one point. A vote alone gives no point, `requestMint` gives no point, and an expired proposal gives no point (decisions R1, R11). Every vote and `requestMint` still add the custodian to the roster. Points are stored per period: `activityPoints[period][custodian]` and `totalActivityPoints[period]`.
- **Period.** A period ends each time `distributeFees` runs, and `activityPeriod` then goes up by one. No per-custodian reset loop is needed. Only the admin Safe decides when a period ends, so no custodian can end a period and then act alone in the next one (R2).
- **No points in a period.** The 80% custodian part of the LP fee is not paid. It is added to `carriedLiquidityFees` and paid with the next period that has points.
- **Revoked custodians** get nothing from either pot, even when they hold points.
- **Known limit.** Farming points now needs three of five custodians to close junk items together. Three custodians already control every threshold decision, so this adds no new power.

**Uniswap-side items to check before mainnet** (not blockers for this testnet redeploy):
- Uniswap governance can turn on its own V4 protocol fee per pool through `protocolFeeController`, up to 1,000 pips (0.1%) per direction (`ProtocolFeeLibrary.MAX_PROTOCOL_FEE`). It is taken in the input token and does not depend on our LP fee choice. Whether it is on for V4 mainnet is UNVERIFIED.
- Whether the Uniswap interface routes trades to pools with a custom hook is UNVERIFIED. If it does not, direct trading still works through the router or contracts.
- Third-party interfaces will show the pool fee as 0%. Amounts are correct, because quoters simulate the hook.

### 3.10 Re-audit fixes (v1.16)

Source: `smart-contract/.solidity-auditor/runs/20261216-195945/full-report.md` (pass 1 of 3). Every row was decided by the owner on 2026-12-17.

| # | Finding (key) | Conf | Decision |
|---|---|---|---|
| R1 | `pulsarprotocol\|requestmint\|activity-point-farming` | 95 | `requestMint` no longer calls `_recordActivity`. It calls a new `_addToRoster(msg.sender)` so the requester is still on the roster (needed by R9 and the trade-fee split) but earns no point. |
| R11 | (same class, two-custodian collusion) | — | Points move from the vote to the close. `executeMint`, `executeRejectMint`, `executeRedeem` and `executeReject` give one point to each current custodian on the winning side, in the same loop that counts the votes for R9. Below the threshold the call reverts and the points are undone. `closeExpiredMint` gives no point. |
| R12 | (Slither `controlled-delegatecall`, review question) | — | No contract change. A test reads every function in `PulsarProtocol` whose body is `_delegateToOps()` and checks that `PulsarProtocolOps` has the same selector, so a typo on either side fails `forge test` instead of failing at call time on chain. |
| R2 | `pulsarprotocolops\|distributefees\|fee-period-reset` | 95 | `distributeFees` gets `onlyRole(GUARDIAN_ROLE)`. Only the admin Safe ends a period. |
| R3 | `pulsarprotocol\|addliquidity\|donated-fees-in-caller-delta` | 85 | The hook turns on `beforeDonate`. `_beforeDonate` always reverts `DonationsDisabled()`. No donation can reach the proxy position, so `callerDelta` is always the principal and `_addLiquidity` stays unchanged. The hook address changes (new flag bit); `Deploy.s.sol` `HOOK_FLAGS` adds `BEFORE_DONATE_FLAG`. |
| R4 | `pulsarprotocol\|requestredeem\|spot-price-fee-manipulation` | 80 | Accepted, no change (§3.4). Relies on R5. |
| R5 | `pulsarprotocolops\|emergencywithdraw\|empty-pool-price-push` (+ lead on `addLiquidity`) | 80 | The hook gets a per-pool lock. `emergencyWithdraw` calls `hook.lockPool(key)` after it removes the liquidity. `_beforeSwap` reverts `PoolLocked(poolId)` while the pool is locked. `_beforeAddLiquidity` clears the lock (its sender is always the proxy), so the refill through `addLiquidity` unlocks the pool. Other pools trade again once the guardian unpauses the hook. |
| R6 | `pulsarprotocol\|executemint\|mint-liquidity-leftover` | 75 | By design (D6): the executing custodian provides both the real shares and the IDRX, so the unused IDRX and stock go back to that custodian. Burning would take value from that custodian. New event `MintLeftoverReturned(proposalId, executor, idrxAmount, stockAmount)`, emitted when either amount is above zero. A warning in the custodian UI before Execute is part of this plan (§3.11, v1.19). |
| R7 | `pulsarprotocol\|requestmint\|pending-request-squat` | 75 | A mint proposal expires 7 days after `requestMint` (`MINT_PROPOSAL_LIFETIME = 7 days`, stored as `createdAt`). After expiry, `approveMint`, `rejectMint` and `executeMint` revert `ProposalExpired`, and any custodian can call `closeExpiredMint(proposalId)`, which marks it rejected and clears `hasPendingRequest`. |
| R8 | `pulsarprotocol\|swap\|swap-partial-fill-stranded` | 75 | Accepted, no code (§3.4). Closed in practice by R5. |
| R9 | `pulsarprotocolops\|approvemint\|revoked-custodian-vote-counts` (+ redeem) | 75 | The four execute functions (`executeMint`, `executeRejectMint`, `executeRedeem`, `executeReject`) count only votes from roster addresses that still hold `CUSTODIAN_ROLE`, through one helper `_tallyAndReward` (which also gives the points, R11). `approvalCount` and `rejectCount` stay as raw counts for events and the UI. |
| R10 | `agenttaskmanager\|executetrade\|zero-min-output` | 70 | Deferred to the separate backend plan: a signed slippage field changes the EIP-712 type, so backend and frontend change with it. |

**Leads from this audit, not changed in v1.16** (the next audit pass re-checks them): `pulsarprotocol\|executemint\|mint-rounding-underflow` and `pulsarprotocol\|addliquidity\|liquidity-roundup-underflow` (no input found), `agenttaskmanager\|executetrade\|subtask-reuse`, `pulsarswaphook\|takefee\|fee-rounds-to-zero`, `pulsarprotocolops\|emergencywithdraw\|single-custodian-emergency-withdraw`, `pulsarprotocol\|executemint\|unvoted-initial-price`, `pulsarprotocolops\|distributefees\|custodian-transfer-revert-blocks`, `agenttaskmanager\|canceltask\|cancel-keeps-allowance`.

**Slither (65 results) triage:** `arbitrary-from-in-transferfrom` on `AgentTaskManager.executeTrade` is intended (the owner signed the permission); `controlled-delegatecall` on `PulsarProtocol._delegateToOps` is the Ops design (target is the stored `opsContract`); the rest are style or informational (`could-be-constant`, `assembly`, `low-level-calls`, `timestamp`, `costly-loop`, `dead-code`). No new finding beyond R1–R10.

**Deploy wiring (dry run, no broadcast):** `forge test` on the Arbitrum Sepolia fork: 86 pass, including `test_deploy_rolesAndWallets`, `test_deploy_sameAddressesOnTwoForks` and `test_timelock_upgradeNeedsDelay`. The real deploy still needs `POOL_MANAGER`, `SAFE_ADMIN_OWNER_1..3`, `SAFE_TREASURY_OWNER_1..3` and `CUSTODIAN_1..5` in `smart-contract/.env` (D7a and D9 give the owners; the owner fills the file).

### 3.11 App follow-up of the re-audit fixes (v1.19)

The contract changes in §3.10 break or change four things in the app. They ship with the contract.

| From | What the app does today | After |
|---|---|---|
| R2 | `FeePanel.tsx:55` shows "Distribute fees" to every custodian; `contractHooks.ts:528` calls `collectFees` then `distributeFees` from the custodian wallet. After R2 the second call reverts for a custodian. | The button and `useDistributeFees` are removed. The panel shows "Distributed by the admin Safe" instead. The admin Safe calls `collectFees` and `distributeFees` from the Safe app. The rest of the panel (pots, points, share) is unchanged. |
| R7 | `RequestQueue.tsx` shows Approve, Reject or Execute on a mint proposal of any age. After 7 days these revert `ProposalExpired`. | A mint proposal whose `created_at` is more than 7 days old shows one button, "Close expired", which calls `closeExpiredMint`. On success the frontend records it through the existing `POST /custodian/mint-proposals/execute-reject` (`recordMintRejectExecution`), which marks the row rejected. No new endpoint. The on-chain check decides; the age in the UI only picks the button, and the simulation catches a clock difference. |
| R6 | Execute Mint has no warning about leftovers. | One line under the Execute Mint button: "Unused IDRX or stock returns to your wallet." |
| R5 | A swap on a locked pool reverts with an error the swap UI does not name. | The swap error formatter names it: "This pool is closed after an emergency withdraw. Trading resumes after liquidity is added again." Custodian messages are added for `ProposalExpired` and `ProposalNotExpired`. |

**Backend.** No logic change. `mint.go` only logs and records by `on_chain_id`, and the reject-execution handler already marks a proposal rejected, so it serves `closeExpiredMint` as is. Only the generated ABI bindings change.

**ABIs.** `PulsarProtocol` gains `closeExpiredMint`, `MintExpired`, `MintLeftoverReturned`, `ProposalExpired`, `ProposalNotExpired`; the `proposals(id)` getter gains `createdAt` at the end of the tuple, so the frontend's existing indexes (`proposal[0]` ticker, `proposal[4]` IDRX amount, `contractHooks.ts:314-315`) stay valid.

### 3.12 Redeem expiry (v1.21, R13)

The re-audit of 2026-12-18 found that a redeem request can stay open forever. A redeem needs 3 tallied votes to execute and 3 to reject, each vote is final, and the request has no expiry. Example: custodians A and B approve, C and D reject, then E is revoked. Neither side can reach 3, and the user's stock and fee stay in the proxy until the admin adds a custodian through the timelock.

| Item | Change |
|---|---|
| R13 | `RedeemRequest` gains `uint64 createdAt` (last field), set by `requestRedeem`. New constant `REDEEM_REQUEST_LIFETIME = 7 days`. New `closeExpiredRedeem(requestId)`: reverts `RedeemRequestNotExpired` while `block.timestamp <= createdAt + REDEEM_REQUEST_LIFETIME`; otherwise marks the request processed and returns `tokenAmount` stock and `feeIdrx` to `request.user`, and emits `RedeemExpired(requestId, closer)`. Anyone can call it, because the refund always goes to `request.user`; the user can close their own request without a custodian. Votes and executes stay allowed after expiry, so custodians can still finish a late request; whichever call comes first sets `processed`. |
| Size (D23) | `PulsarProtocol` has 3 B left, so the new stub does not fit. `requestRedeem` moves into `PulsarProtocolOps` behind a stub; `_quoteStockToIdrx` moves into `PulsarProtocolStorage` so both contracts use one copy (`quoteStockToIdrx` view stays in `PulsarProtocol`). The R12 test now expects 22 stubs. |
| App | `RequestQueue.tsx`: a redeem request whose `created_at` is more than 7 days old shows one button, "Close expired", which calls `closeExpiredRedeem` and records it through the existing `POST /custodian/redeem-proposals/execute-reject` (`recordRedeemRejectionExecution`), the same path as a rejected redeem, because the user gets the stock and fee back. `formatProtocolError` names `RedeemRequestNotExpired`. No new endpoint, no backend logic change; ABIs regenerated. |

## 4. Impacted Files

### smart-contract
- `[MODIFY]` `src/PulsarProtocolStorage.sol`: new layout (§5.1), including `GUARDIAN_ROLE`. Comments removed.
- `[MODIFY]` `src/PulsarProtocol.sol`: new `initialize` with a guardian; `unpause` and `unpauseHook` on `GUARDIAN_ROLE`; `revokeCustodian` stub; mint with a voted price and bounds; `requestRedeem` with a maximum fee; CREATE2 stock; liquidity refund; LP fee accounting; renames; comments removed.
- `[MODIFY]` `src/PulsarProtocolOps.sol`: exclusive votes, threshold-based execute, revoked-custodian skip, emergency pause guard, recovered tokens to treasury, `revokeCustodian`; V2 and `setIDRX` deleted.
- `[MOVE+MODIFY]` `src/v4/PulsarSwapHook.sol` → `src/hooks/PulsarSwapHook.sol`: `beforeInitialize` gate, exact-output revert, no `setFeeRecipient`, pauser zero check.
- `[MODIFY]` `src/AgentTaskManager.sol`: permission with side and ticker, owner signature, derived token, minimum output and sub-task checks, `SafeCast`; OZ `Pausable`, `GUARDIAN_ROLE`, `revokeAgent`, constructor grants the guardian and the agent. Reuse check for the pause: OZ `Pausable` from `lib/` is used as is, the same base the hook already uses.
- `[MODIFY]` `src/PulsarStock.sol`: comments removed only.
- `[DELETE]` `src/interfaces/`, `src/helpers/`, `script/OfficialUniswapV2.s.sol`, `script/TopUpPairAndSync.s.sol`, `script/V4Cutover.s.sol`, `script/Upgrade.s.sol`, `script/Mint200kTokensLive.s.sol`, `script/artifacts/`.
- `[MODIFY]` `script/Deploy.s.sol`: full deterministic deploy (§5.6).
- `[MODIFY]` `script/DeployAgentTaskManager.s.sol`: folded into `Deploy.s.sol`, then the file is deleted. Decision D13.
- `[NEW]` `script/Remint.s.sol`. Reuse check: `Mint200kTokensLive.s.sol` was read. It mints a fixed 200k amount with a zero price and one key, so it cannot drive a three-custodian vote from a snapshot.
- `[NEW]` `script/DeterministicDeployer.sol` (an abstract script helper: CreateX salts, address prediction, presence checks). Reuse check: `V4Cutover.s.sol` was read. It mines the hook salt inline for one chain and has no CreateX code.
- `[MODIFY]` `foundry.toml`: V2 remappings and `fs_permissions` for artifacts removed; read permission for `script/remint-snapshot.json` added.
- `[MODIFY]` `test/PulsarProtocol.t.sol`, `test/invariant/*`, `test/v4/*` → `test/hooks/*`, `test/AgentTaskManagerFork.t.sol`: rewritten for the new API. V2 cases removed.
- `[DELETE]` `test/Mint200kFork.t.sol`.
- `[NEW]` `test/DeterministicDeploy.t.sol`. Reuse check: no existing test deploys through CreateX or compares addresses across forks.
- `[MODIFY]` `.gitignore`: add `script/remint-snapshot.json`.

**v1.16 re-audit fixes (§3.10):**
- `[MODIFY]` `src/PulsarProtocolStorage.sol`: `MintProposal.createdAt` (`uint64`, packs with the counts); `MINT_PROPOSAL_LIFETIME`; errors `ProposalExpired`, `ProposalNotExpired`; events `MintExpired`, `MintLeftoverReturned`; shared internal helpers `_addToRoster`, `_tallyAndReward`.
- `[MODIFY]` `src/PulsarProtocol.sol`: `requestMint` (R1, R7), `executeMint` (R6, R7, R9), new delegating stub `closeExpiredMint`, `IPulsarSwapHookControl.lockPool`, `_recordActivity` deleted (R11).
- `[MODIFY]` `src/PulsarProtocolOps.sol`: `distributeFees` (R2), `emergencyWithdraw` (R5), `approveMint` / `rejectMint` (R7), the three other execute functions (R9), new `closeExpiredMint` (R7).
- `[MODIFY]` `src/hooks/PulsarSwapHook.sol`: `beforeDonate` (R3), `poolLocked`, `lockPool`, `_beforeSwap` and `_beforeAddLiquidity` (R5).
- `[MODIFY]` `script/Deploy.s.sol`: `HOOK_FLAGS` adds `BEFORE_DONATE_FLAG` (R3).
- `[MODIFY]` `test/PulsarProtocol.t.sol`, `test/hooks/*`, `test/utils/PulsarFixture.sol`: tests in §8 (v1.16 rows).
- Reuse check: no `[NEW]` file. The roster loop reuses `_activeCustodians`, which the fee split already walks; the lock reuses the hook's existing proxy-only pattern (`registerPool`, `withdrawFees`).

### backend
- `[MODIFY]` `src/abi/*.go`: regenerated from the new ABIs (abigen), plus `pulsar_protocol_abi.go` and `timelock_controller_abi.go` if missing (UNVERIFIED which files exist besides `agent_task_manager_abi.go`).
- `[MODIFY]` `src/service/agent/task/task_service.go`, `src/service/agent/orchestrator/task_lifecycle_service.go`: pass the owner signature to `grantTradePermission`; drop the `token` argument of `executeTrade`.
- `[MODIFY]` `src/http/handlers/agent/tasks.go` and its request type: accept the signature from the arm call.
- `[NEW]` `src/service/indexer/timelock_indexer_service.go`. Reuse check: `transfer_indexer_service.go` was read. Its loop and checkpoint are reused as a pattern, but it filters `Transfer` on stock addresses only, so a second service with its own topics is cleaner than adding branches to it.
- `[NEW]` `src/model/timelock_operation.go`, `src/repository/timelock_operation_repository.go`, `migrations/027_create_timelock_operations.sql`. Reuse check: `transfer_indexer_checkpoint.go` holds only a block cursor, and no existing table holds governance operations. The checkpoint table is reused with a new row id for the cursor.
- `[NEW]` `src/http/handlers/public/governance.go` and a route in `src/http/routes/public/router.go`. Reuse check: no public handler serves governance data.
- `[MODIFY]` `src/config/onchain.go`, `.env.example`: new addresses; `TIMELOCK_ADDRESS`; `TIMELOCK_INDEXER_*`.
- `[MODIFY]` `src/service/custodian/execution_service.go`, `redeem_service.go`, `src/service/external/chain_verify_service.go`: follow the renamed functions and arguments (UNVERIFIED which call sites change until the ABI diff is generated).

### frontend
- `[MODIFY]` `lib/abi/*`: new ABIs.
- `[MODIFY]` `http/market/redeemHooks.ts`: `requestRedeem` passes `maximumFeeIdrx`.
- `[MODIFY]` `http/custodian/contractHooks.ts`, `http/custodian/pipelineHooks.ts`, `components/custodian/*`: `requestMint` takes the initial price and bounds; `executeMint(proposalId)`; any custodian sees the Execute button once the threshold is met.
- `[MODIFY]` `components/agent/ArmPanel.tsx`: `signTypedData` for the trade permission before arming.
- `[MODIFY]` `http/market/swapHooks.ts`, `components/swap/*`, `components/ui/SwapModal.tsx`: read `tradeFeeBasisPoints` and `liquidityFeeBasisPoints`; show both fee lines.
- `[MODIFY]` `components/custodian/*`, `http/custodian/contractHooks.ts`: fee panel with both pots, the caller's activity points and share, carried LP fees, and the Distribute button (exact component UNVERIFIED until the custodian page is read during implementation).
- `[NEW]` `components/layout/GovernanceBanner.tsx`, `http/public/governanceHooks.ts`. Reuse check: `PriceTicker.tsx` was read as the closest layout strip. It renders market data and has no countdown, so the banner is a new sibling, styled with the same Tailwind tokens.
- `[MODIFY]` `components/layout/Layout.tsx`: mount the banner.
- `[MODIFY]` `.env.example`: new addresses.

### v1.19 app follow-up (§3.11)
- `[MODIFY]` `frontend/lib/abi/pulsar_protocol_abi.json`, `pulsar_protocol_abi.ts`: regenerated with `forge inspect PulsarProtocol abi --json`, same file shape as today.
- `[MODIFY]` `backend/src/abi/pulsar_protocol_abi.go`: regenerated with `abigen` from the same JSON.
- `[MODIFY]` `frontend/components/custodian/FeePanel.tsx`: Distribute button and threshold line removed; "Distributed by the admin Safe" line (R2).
- `[MODIFY]` `frontend/http/custodian/contractHooks.ts`: `useDistributeFees` deleted; new `useCloseExpiredMint`; `formatProtocolError` names `ProposalExpired` and `ProposalNotExpired`.
- `[MODIFY]` `frontend/components/custodian/RequestQueue.tsx`: expired mint → "Close expired" (R7); leftover line under Execute Mint (R6).
- `[MODIFY]` `frontend/http/market/swapHooks.ts`: the swap error formatter unwraps V4 `WrappedError` and names `PoolLocked` (R5).
- Reuse check: no `[NEW]` file. `useCloseExpiredMint` follows `useExecuteRejectMint` (same simulate → write → record pattern); the record call reuses `recordMintRejectExecution`.

### v1.21 redeem expiry (§3.12)

- [MODIFY] `smart-contract/src/PulsarProtocolStorage.sol`: `RedeemRequest.createdAt`, `REDEEM_REQUEST_LIFETIME`, `RedeemExpired`, `RedeemRequestNotExpired`, `_quoteStockToIdrx` moved here.
- [MODIFY] `smart-contract/src/PulsarProtocol.sol`: `requestRedeem` and `closeExpiredRedeem` become stubs; `_quoteStockToIdrx` removed (now in storage).
- [MODIFY] `smart-contract/src/PulsarProtocolOps.sol`: `requestRedeem` (moved, sets `createdAt`), new `closeExpiredRedeem`.
- [MODIFY] `smart-contract/test/PulsarProtocol.t.sol`: R13 tests, stub count 22, `redeemRequests` tuple slot.
- [MODIFY] `frontend/http/custodian/contractHooks.ts`, `frontend/components/custodian/RequestQueue.tsx`: close-expired redeem action.
- [MODIFY] ABIs: `frontend/lib/abi/pulsar_protocol_abi.{json,ts}`, `backend/src/abi/pulsar_protocol_abi.go` (regenerated).

Reuse check: `closeExpiredMint` (Ops) and `executeReject` (refund path) were read; `closeExpiredRedeem` follows their shape. The existing redeem execute-reject endpoint records the outcome, so no endpoint is added.

### docs
- `[MODIFY]` `AGENTS.md` §6.1: the hooks folder, governance and deterministic deploy.
- `[MODIFY]` `smart-contract/README.md`: deploy runbook and governance (the place that `comments` names for documentation).

## 5. Code Shape

### 5.1 Storage

Before: see `src/PulsarProtocolStorage.sol` at `2e36c82`.

After:

```solidity
abstract contract PulsarProtocolStorage is Initializable, UUPSUpgradeable, AccessControl, PausableUpgradeable {
    bytes32 public constant CUSTODIAN_ROLE = keccak256("CUSTODIAN_ROLE");
    bytes32 public constant GUARDIAN_ROLE = keccak256("GUARDIAN_ROLE");
    uint8 public constant THRESHOLD = 3;
    int24 internal constant MINT_TICK_SPACING = 60;
    uint24 internal constant POOL_LIQUIDITY_FEE = 0;
    uint256 internal constant BASIS_POINTS = 10_000;
    uint256 internal constant MAXIMUM_TOTAL_FEE_BASIS_POINTS = 1_000;
    uint256 internal constant TRADE_FEE_TREASURY_SHARE_BASIS_POINTS = 3_000;
    uint256 internal constant LIQUIDITY_FEE_TREASURY_SHARE_BASIS_POINTS = 2_000;

    struct MintProposal {
        string ticker;
        string stockName;
        string idxTicker;
        uint256 tokenAmount;
        uint256 idrxAmount;
        bytes32 attestationHash;
        uint160 initialSqrtPriceX96;
        uint160 sqrtPriceLowerX96;
        uint160 sqrtPriceUpperX96;
        address requester;
        uint8 approvalCount;
        uint8 rejectCount;
        bool executed;
        bool rejected;
    }

    struct RedeemRequest {
        string ticker;
        address user;
        uint256 tokenAmount;
        uint256 feeIdrx;
        uint8 approvalCount;
        uint8 rejectCount;
        bool processed;
        bool approved;
    }

    address public idrx;
    address public treasury;
    uint256 public redeemFeeBasisPoints;
    uint256 public tradeFeeBasisPoints;
    uint256 public liquidityFeeBasisPoints;
    uint256 public minimumDistributionThreshold;
    uint256 public accumulatedTradeFees;
    uint256 public accumulatedLiquidityFees;
    uint256 public carriedLiquidityFees;
    uint256 public activityPeriod;
    uint256 public proposalCount;
    uint256 public redeemRequestCount;
    IPoolManager public poolManager;
    address public swapHook;
    address public opsContract;
    string[] internal _tickers;
    address[] internal _activeCustodians;

    mapping(string ticker => address stock) public stocks;
    mapping(string ticker => PoolKey key) public poolKeys;
    mapping(address wallet => bool approved) public kycApproved;
    mapping(address custodian => bool active) public isActiveCustodian;
    mapping(string ticker => bool pending) public hasPendingRequest;
    mapping(uint256 proposalId => MintProposal proposal) public proposals;
    mapping(uint256 proposalId => mapping(address custodian => bool voted)) public hasApprovedMint;
    mapping(uint256 proposalId => mapping(address custodian => bool voted)) public hasRejectedMint;
    mapping(uint256 requestId => RedeemRequest request) public redeemRequests;
    mapping(uint256 requestId => mapping(address custodian => bool voted)) public hasApprovedRedeem;
    mapping(uint256 requestId => mapping(address custodian => bool voted)) public hasRejectedRedeem;
    mapping(uint256 period => mapping(address custodian => uint256 points)) public activityPoints;
    mapping(uint256 period => uint256 points) public totalActivityPoints;

    // _msgSender / _msgData / _contextSuffixLength overrides unchanged
}
```

Deleted: `router`, `__deprecatedDestination`, `mintLiquidityFunding`, `isV4Migrated`, `approveInitiator`, `rejectInitiator`, `V2ToV4Migrated`. `hasApproved` is renamed to `hasApprovedMint`.

### 5.2 Rename table (abbreviations and V2-era names)

| Before | After |
|---|---|
| `redeemFeeBps`, `setRedeemFeeBps` | `redeemFeeBasisPoints`, `setRedeemFeeBasisPoints` |
| `swapFeeBps`, `setSwapFeeBps` | `tradeFeeBasisPoints`, `setTradeFeeBasisPoints`, plus new `liquidityFeeBasisPoints`, `setLiquidityFeeBasisPoints` |
| `IPulsarFeeConfig.swapFeeBps()` | `tradeFeeBasisPoints()`, `liquidityFeeBasisPoints()` |
| `accumulatedFees` | `accumulatedTradeFees`, plus new `accumulatedLiquidityFees` |
| `MINT_LP_FEE` (3000) | `POOL_LIQUIDITY_FEE` (0) |
| `V4CallbackData d`, `d.amountA`, `d.amountB` | `CallbackData callbackData`, `callbackData.idrxAmount`, `callbackData.stockAmount` (swap: `amountIn`, `minimumAmountOut`) |
| `V4Action`, `ADD_LIQUIDITY`, `REMOVE_ALL_LIQUIDITY` | `CallbackAction`, `AddLiquidity`, `RemoveAllLiquidity`, `Swap`, `CollectFees` |
| `_v4AddLiquidity`, `_v4Swap`, `_v4RemoveAllLiquidity`, `_v4CollectFees`, `_createV4Pool`, `_provideMintToV4`, `_provideV4Liquidity`, `_requireV4Pool`, `_requireV4PoolMem`, `_quoteStockToIdrxV4` | `_addLiquidity`, `_swap`, `_removeAllLiquidity`, `_collectFees`, `_createPool`, `_provideMintLiquidity`, `_provideLiquidity`, `_requirePool`, `_requirePoolKey`, `_quoteStockToIdrx` |
| `addV4Liquidity`, `emergencyWithdrawV4`, `collectV4Fees`, `swapV4`, `configureV4` | `addLiquidity`, `emergencyWithdraw`, `collectFees`, `swap`, deleted (set in `initialize`) |
| `sqrtP`, `d0`, `d1`, `c0`, `c1`, `idrxIs0`, `req`, `idrxBal`, `stockBal`, `feeBps`, `i` | `sqrtPriceX96`, `amount0Delta`, `amount1Delta`, `currency0`, `currency1`, `idrxIsCurrency0`, `request`, `idrxBalance`, `stockBalance`, `feeBasisPoints`, `index` |
| events `V4LiquidityAdded`, `V4Swapped`, `V4EmergencyWithdrawn`, `V4FeesCollected`, `V4PoolCreated` | `LiquidityAdded`, `Swapped`, `EmergencyWithdrawn`, `FeesCollected`, `PoolCreated` |
| errors `V4PoolExists`, `V4PoolNotFound`, `V4NotConfigured` | `PoolExists`, `PoolNotFound`, deleted |

Dropping the `V4` prefix is decision D5. Every renamed external symbol changes the ABI that the backend and frontend read.

### 5.3 PulsarProtocol

**`initialize`**

Before:
```solidity
function initialize(address admin, address router_, address idrx_, address[] calldata custodians, address treasury_)
    external initializer
```

After:
```solidity
function initialize(
    address admin_,
    address guardian_,
    address idrx_,
    address treasury_,
    IPoolManager poolManager_,
    address swapHook_,
    address opsContract_,
    address[] calldata custodians_
) external initializer {
    if (admin_ == address(0) || guardian_ == address(0) || idrx_ == address(0) || treasury_ == address(0)) {
        revert InvalidAddress();
    }
    if (address(poolManager_) == address(0) || swapHook_ == address(0) || opsContract_ == address(0)) {
        revert InvalidAddress();
    }

    __Pausable_init();
    _grantRole(DEFAULT_ADMIN_ROLE, admin_);
    _grantRole(GUARDIAN_ROLE, guardian_);

    for (uint256 index = 0; index < custodians_.length; index++) {
        _grantRole(CUSTODIAN_ROLE, custodians_[index]);
    }

    idrx = idrx_;
    treasury = treasury_;
    poolManager = poolManager_;
    swapHook = swapHook_;
    opsContract = opsContract_;
}
```

**`requestMint`**

Before: `requestMint(ticker, stockName, idxTicker, tokenAmount, idrxAmount, attestationHash)`.

After:
```solidity
function requestMint(
    string calldata ticker,
    string calldata stockName,
    string calldata idxTicker,
    uint256 tokenAmount,
    uint256 idrxAmount,
    bytes32 attestationHash,
    uint160 initialSqrtPriceX96,
    uint160 sqrtPriceLowerX96,
    uint160 sqrtPriceUpperX96
) external onlyRole(CUSTODIAN_ROLE) returns (uint256 proposalId) {
    if (hasPendingRequest[ticker]) revert MintRequestPending(ticker);

    _requireMatchingMetadata(ticker, stockName, idxTicker);
    _requireValidSqrtPrice(initialSqrtPriceX96);
    // ... stores the proposal, approvalCount = 1, hasApprovedMint[proposalId][msg.sender] = true
}
```

**`executeMint`**

Before: `executeMint(uint256 proposalId, uint160 sqrtPriceX96)`, requester only.

After:
```solidity
function executeMint(uint256 proposalId) external onlyRole(CUSTODIAN_ROLE) whenNotPaused {
    MintProposal storage proposal = _requireOpenProposal(proposalId);

    if (proposal.approvalCount < THRESHOLD) {
        revert ThresholdNotMet(proposalId, proposal.approvalCount, THRESHOLD);
    }

    proposal.executed = true;
    hasPendingRequest[proposal.ticker] = false;

    address stockAddress = _ensureStock(proposal.ticker, proposal.stockName, proposal.idxTicker);
    _mint(stockAddress, proposal.ticker, address(this), proposal.tokenAmount, proposal.attestationHash);
    IERC20(idrx).safeTransferFrom(msg.sender, address(this), proposal.idrxAmount);

    (uint256 idrxUsed, uint256 stockUsed) = _provideMintLiquidity(proposal);

    _refund(idrx, msg.sender, proposal.idrxAmount - idrxUsed);
    _refund(stockAddress, msg.sender, proposal.tokenAmount - stockUsed);

    emit MintExecuted(proposalId);
}
```

`executeMint` only mints. Nothing is burned. Whatever the pool does not take goes back to the executing custodian.

**`requestRedeem`**

Before: `requestRedeem(string calldata ticker, uint256 tokenAmount)`.

After:
```solidity
function requestRedeem(string calldata ticker, uint256 tokenAmount, uint256 maximumFeeIdrx) external {
    // ... KYC and stock checks unchanged
    uint256 feeIdrx = _redeemFee(ticker, tokenAmount);

    if (feeIdrx > maximumFeeIdrx) revert RedeemFeeTooHigh(feeIdrx, maximumFeeIdrx);
    // ... escrow transfers and request write unchanged
}
```

**`_ensureStock`**

Before: `new PulsarStock(...)`.

After:
```solidity
PulsarStock stock = new PulsarStock{salt: keccak256(bytes(ticker))}(stockName, ticker, address(this));
```

The constructor args are UNVERIFIED against the current `PulsarStock` constructor order.

**`_addLiquidity`**

Before: returns nothing. No price bound.

After:
```solidity
function _addLiquidity(PoolKey memory key, CallbackData memory callbackData)
    internal
    returns (uint256 idrxUsed, uint256 stockUsed)
{
    (uint160 sqrtPriceX96,,,) = poolManager.getSlot0(key.toId());

    if (sqrtPriceX96 < callbackData.sqrtPriceLowerX96 || sqrtPriceX96 > callbackData.sqrtPriceUpperX96) {
        revert PoolPriceOutOfBounds(sqrtPriceX96, callbackData.sqrtPriceLowerX96, callbackData.sqrtPriceUpperX96);
    }

    // ... liquidity from amounts, full range, unchanged
    (BalanceDelta callerDelta,) = poolManager.modifyLiquidity(key, parameters, "");
    _settleDelta(key, callerDelta.amount0(), callerDelta.amount1(), address(this));
    (idrxUsed, stockUsed) = _usedAmounts(key, callerDelta);
}
```

`v4-core/src/PoolManager.sol:171` sets `callerDelta = principalDelta + feesAccrued` (verified). The pool LP fee is 0 and only the proxy can add liquidity, so `feesAccrued` is always zero and `callerDelta` is the principal. `test_addLiquidity_accruesNoFeeAfterSwaps` asserts this.

**New internal functions**

| Signature | Responsibility |
|---|---|
| `_requireMatchingMetadata(string calldata ticker, string calldata stockName, string calldata idxTicker) internal view` | Reverts `StockMetadataMismatch` when an existing ticker gets different metadata. |
| `_requireValidSqrtPrice(uint160 sqrtPriceX96) internal pure` | Reverts `InvalidSqrtPrice` outside `TickMath` bounds. |
| `_requireOpenProposal(uint256 proposalId) internal view returns (MintProposal storage)` | Not-found, executed and rejected checks. |
| `_provideMintLiquidity(MintProposal storage proposal) internal returns (uint256 idrxUsed, uint256 stockUsed)` | Creates the pool on the first mint, then adds liquidity inside the voted bounds. |
| `_usedAmounts(PoolKey memory key, BalanceDelta principalDelta) internal view returns (uint256 idrxUsed, uint256 stockUsed)` | Maps currency0/1 deltas to IDRX and stock. |
| `_refund(address token, address to, uint256 amount) internal` | Transfers `amount` of `token` back when `amount > 0`. |
| `_redeemFee(string calldata ticker, uint256 tokenAmount) internal view returns (uint256)` | Spot-quoted redeem fee. |

**`unpause` / `unpauseHook`**

Before: `onlyRole(DEFAULT_ADMIN_ROLE)`.

After: `onlyRole(GUARDIAN_ROLE)`, so the admin Safe calls them directly. The bodies do not change. `pause` and `pauseHook` stay `onlyRole(CUSTODIAN_ROLE)`.

**`revokeCustodian`** (new delegate stub to Ops)

```solidity
function revokeCustodian(address custodian) external onlyRole(GUARDIAN_ROLE)
```

The stub delegates to `PulsarProtocolOps.revokeCustodian`, like the other Ops stubs. The proxy has 398 bytes of margin at `2e36c82`. The V2 removal frees more, so the stub fits (UNVERIFIED until `forge build --sizes` on the new tree).

### 5.4 PulsarProtocolOps

**`revokeCustodian`** (new)

```solidity
function revokeCustodian(address custodian) external onlyRole(GUARDIAN_ROLE) {
    if (!hasRole(CUSTODIAN_ROLE, custodian)) revert NotCustodian(custodian);
    _revokeRole(CUSTODIAN_ROLE, custodian);
}
```

It removes the role only. It cannot grant, so adding a custodian back stays on the timelock. A revoked custodian already gets no fee share and casts no vote (§3.3).

**`setTradeFeeBasisPoints` / `setLiquidityFeeBasisPoints` / `setRedeemFeeBasisPoints`**

Before (`src/PulsarProtocolOps.sol:400-410`):
```solidity
function setSwapFeeBps(uint256 feeBps) external onlyRole(DEFAULT_ADMIN_ROLE) {
    require(feeBps <= 1_000, "max 10%");
    swapFeeBps = feeBps;
    emit SwapFeeBpsUpdated(feeBps);
}
```

After (trade shown; the other two have the same shape):
```solidity
function setTradeFeeBasisPoints(uint256 newFeeBasisPoints) external {
    _requireFeeChangeAllowed(tradeFeeBasisPoints, newFeeBasisPoints);
    if (newFeeBasisPoints + liquidityFeeBasisPoints > MAXIMUM_TOTAL_FEE_BASIS_POINTS) {
        revert FeeAboveMaximum(newFeeBasisPoints + liquidityFeeBasisPoints);
    }
    tradeFeeBasisPoints = newFeeBasisPoints;
    emit TradeFeeBasisPointsUpdated(newFeeBasisPoints);
}
```

| New internal function | Responsibility |
|---|---|
| `_requireFeeChangeAllowed(uint256 currentFeeBasisPoints, uint256 newFeeBasisPoints) internal view` | Passes for `DEFAULT_ADMIN_ROLE` (the timelock) in either direction. Passes for `GUARDIAN_ROLE` only when `newFeeBasisPoints < currentFeeBasisPoints`. Reverts `FeeChangeNotAllowed(msg.sender)` otherwise. |

The stubs in `PulsarProtocol` keep no modifier and delegate, as `setSwapFeeBps` does today (`src/PulsarProtocol.sol:680`).

**`approveMint` / `rejectMint` / `approveRedeem` / `rejectRedeem`**

Before (`rejectRedeem`):
```solidity
if (hasRejectedRedeem[requestId][msg.sender]) revert RedeemAlreadyRejected(requestId, msg.sender);
if (req.rejectInitiator == address(0)) req.rejectInitiator = msg.sender;
```

After (same shape in all four):
```solidity
if (hasApprovedRedeem[requestId][msg.sender] || hasRejectedRedeem[requestId][msg.sender]) {
    revert AlreadyVoted(requestId, msg.sender);
}

hasRejectedRedeem[requestId][msg.sender] = true;
request.rejectCount++;
_recordActivity(msg.sender);
```

`_recordActivity(address custodian) internal` adds the custodian to the roster on its first vote (was `_markActiveCustodian`). It also adds one point to `activityPoints[activityPeriod][custodian]` and `totalActivityPoints[activityPeriod]`. `requestMint` calls it too. Superseded in v1.17 by `_addToRoster` and `_tallyAndReward` (§5.11).

**`executeRedeem` / `executeReject` / `executeRejectMint`**

Before:
```solidity
if (req.approveInitiator != msg.sender) revert NotRedeemInitiator(requestId, msg.sender);
```

After:
```solidity
if (request.approvalCount < THRESHOLD) {
    revert RedeemThresholdNotMet(requestId, request.approvalCount, THRESHOLD);
}
```

**`addLiquidity`** (was `addV4Liquidity`)

Before: `addV4Liquidity(string calldata ticker, uint256 idrxAmount, uint256 stockAmount)`.

After: `addLiquidity(string calldata ticker, uint256 idrxAmount, uint256 stockAmount, uint160 sqrtPriceLowerX96, uint160 sqrtPriceUpperX96)`. It refunds the unused amounts to `msg.sender`.

**`emergencyWithdraw`** (was `emergencyWithdrawV4`)

Before: `IPulsarSwapHookControl(swapHook).pause();` and the recovered tokens stay in the proxy.

After:
```solidity
if (!Pausable(swapHook).paused()) {
    IPulsarSwapHookControl(swapHook).pause();
}

(uint256 idrxRecovered, uint256 stockRecovered) = _removeAllLiquidity(ticker);
_transferRecovered(ticker, idrxRecovered, stockRecovered);
```

`_transferRecovered` sends both to `treasury`.

**`distributeFees`**

Before:
```solidity
for (uint256 i = 0; i < count; i++) { IERC20(idrx).safeTransfer(_activeCustodians[i], perCustodian); }
```

After:
```solidity
function distributeFees() external {
    uint256 tradeFees = accumulatedTradeFees;
    uint256 liquidityFees = accumulatedLiquidityFees + carriedLiquidityFees;

    if (tradeFees + liquidityFees < minimumDistributionThreshold) {
        revert BelowDistributionThreshold(tradeFees + liquidityFees, minimumDistributionThreshold);
    }

    accumulatedTradeFees = 0;
    accumulatedLiquidityFees = 0;
    carriedLiquidityFees = 0;

    uint256 period = activityPeriod;
    activityPeriod = period + 1;

    uint256 tradeTreasuryShare = tradeFees * TRADE_FEE_TREASURY_SHARE_BASIS_POINTS / BASIS_POINTS;
    uint256 liquidityTreasuryShare = liquidityFees * LIQUIDITY_FEE_TREASURY_SHARE_BASIS_POINTS / BASIS_POINTS;

    uint256 tradeRemainder = _payTradeFeesEqually(tradeFees - tradeTreasuryShare);
    uint256 liquidityRemainder = _payLiquidityFeesByActivity(liquidityFees - liquidityTreasuryShare, period);

    carriedLiquidityFees = liquidityRemainder;
    IERC20(idrx).safeTransfer(treasury, tradeTreasuryShare + liquidityTreasuryShare + tradeRemainder);

    emit FeesDistributed(period, tradeFees, liquidityFees, liquidityRemainder);
}
```

| New internal function | Responsibility |
|---|---|
| `_payTradeFeesEqually(uint256 amount) internal returns (uint256 remainder)` | Pays `amount` equally to roster addresses that hold `CUSTODIAN_ROLE`. Returns the rounding dust, or the whole amount when nobody holds the role. That remainder goes to treasury. |
| `_payLiquidityFeesByActivity(uint256 amount, uint256 period) internal returns (uint256 remainder)` | Pays each role-holding custodian `amount × points ÷ eligiblePoints`, where `eligiblePoints` excludes revoked custodians. Returns the whole amount when `eligiblePoints == 0` (carry-over), otherwise the rounding dust. |

Rounding dust from the LP pot is carried as well, so no IDRX is lost. Sending the trade-pot remainder to treasury when no custodian holds the role keeps the rule "trade fee is paid, not carried" (D12, decided).

**Deleted:** `fundMintLiquidity`, `migrateV2ToV4`, `setRouter`, `setIDRX`, `configureV4` and their stubs in `PulsarProtocol`; `NotRequester`, `NotMintRejectInitiator`, `NotRedeemInitiator`, `RouterUpdated`, `IDRXUpdated`.

### 5.5 PulsarSwapHook

**Constructor**

Before: `constructor(IPoolManager poolManager_, address feeConfig_, address idrx_, address admin, address pauser)` with `feeRecipient = admin`.

After:
```solidity
constructor(IPoolManager poolManager_, address feeConfig_, address idrx_, address admin_, address pauser_)
    BaseHook(poolManager_)
{
    if (feeConfig_ == address(0) || idrx_ == address(0) || admin_ == address(0) || pauser_ == address(0)) {
        revert ZeroAddress();
    }

    feeConfig = IPulsarFeeConfig(feeConfig_);
    idrx = Currency.wrap(idrx_);
    feeRecipient = feeConfig_;
    _grantRole(DEFAULT_ADMIN_ROLE, admin_);
    _grantRole(DEFAULT_ADMIN_ROLE, feeConfig_);
    _grantRole(PAUSER_ROLE, pauser_);
}
```

**New**

```solidity
function _beforeInitialize(address sender, PoolKey calldata, uint160) internal view override returns (bytes4) {
    if (sender != address(feeConfig)) revert UnauthorizedPoolInitializer(sender);

    return this.beforeInitialize.selector;
}
```

The `_beforeInitialize` override signature is UNVERIFIED against `lib/uniswap-hooks/src/base/BaseHook.sol`.

```solidity
function _beforeAddLiquidity(address sender, PoolKey calldata, ModifyLiquidityParams calldata, bytes calldata)
    internal view override returns (bytes4)
{
    if (sender != address(feeConfig)) revert UnauthorizedLiquidityProvider(sender);

    return this.beforeAddLiquidity.selector;
}
```

**Fees**

Before: one rate (`feeConfig.swapFeeBps()`). `_beforeSwap` returns `ZERO_DELTA` when `amountSpecified >= 0`. `_getHookFee` returns 0 unless IDRX is the unspecified currency.

After:
```solidity
function _beforeSwap(address, PoolKey calldata key, SwapParams calldata parameters, bytes calldata)
    internal override whenNotPaused returns (bytes4, BeforeSwapDelta, uint24)
{
    if (!_idrxIsSpecified(key, parameters)) {
        return (this.beforeSwap.selector, BeforeSwapDeltaLibrary.ZERO_DELTA, 0);
    }

    uint256 idrxAmount = _absolute(parameters.amountSpecified);
    (uint256 tradeFee, uint256 liquidityFee) = _feesOn(idrxAmount);

    _accrue(key, tradeFee, liquidityFee);
    return (this.beforeSwap.selector, _specifiedFeeDelta(parameters, tradeFee + liquidityFee), 0);
}

function _getHookFee(address, PoolKey calldata key, SwapParams calldata parameters, BalanceDelta delta, bytes calldata)
    internal override returns (uint24)
{
    if (_idrxIsSpecified(key, parameters)) return 0;

    return uint24((feeConfig.tradeFeeBasisPoints() + feeConfig.liquidityFeeBasisPoints()) * 100);
}
```

| New function | Responsibility |
|---|---|
| `_idrxIsSpecified(PoolKey calldata key, SwapParams calldata parameters) internal view returns (bool)` | True when the specified currency (input for exact input, output for exact output) is IDRX. |
| `_feesOn(uint256 idrxAmount) internal view returns (uint256 tradeFee, uint256 liquidityFee)` | Applies both rates to the IDRX leg. |
| `_accrue(PoolKey calldata key, uint256 tradeFee, uint256 liquidityFee) internal` | Adds to `accruedTradeFees` / `accruedLiquidityFees` and emits `FeesAccrued(poolId, tradeFee, liquidityFee)`. |
| `_specifiedFeeDelta(SwapParams calldata parameters, uint256 fee) internal pure returns (BeforeSwapDelta)` | Builds the specified-side delta for exact-input buys and exact-output sells (UNVERIFIED sign for the exact-output case). |
| `withdrawFees() external returns (uint256 tradeFees, uint256 liquidityFees)` | Only `feeConfig`. Moves the IDRX claims to the proxy and returns both counters, then zeroes them. Replaces the public `handleHookFees` path. |

`_afterSwap` (from `BaseHookFee`) also calls `_accrue`, splitting the fee it took by the two rates. How to hook into `BaseHookFee._afterSwap` for that split, either by overriding `_afterSwap` or by overriding `handleHookFees` accounting, is UNVERIFIED against `lib/uniswap-hooks/src/fee/BaseHookFee.sol`.

Proxy side: `collectFees()` calls `withdrawFees()`, redeems the claims through `unlock`, then adds `tradeFees` to `accumulatedTradeFees` and `liquidityFees` to `accumulatedLiquidityFees`.

**`getHookPermissions`**: `beforeInitialize: true`, `beforeAddLiquidity: true`, plus the existing `beforeSwap`, `afterSwap`, `beforeSwapReturnDelta` and `afterSwapReturnDelta`.

**Deleted:** `setFeeRecipient`, `FeeRecipientUpdated`, `BuySideFeeTaken` (replaced by `FeesAccrued`).

### 5.6 AgentTaskManager

**`TradePermission`**

Before: `{ totalBudget, usedBudget, expiresAt, maxAmountPerTrade, cooldownInterval, lastExecutedAt }`.

After: `{ TradeSide side, bytes32 tickerHash, uint256 totalBudget, uint256 usedBudget, uint64 expiresAt, uint256 maxAmountPerTrade, uint256 cooldownInterval, uint256 lastExecutedAt }`.

**`grantTradePermission`**

Before: two overloads, agent only, no owner consent.

After (one function):
```solidity
function grantTradePermission(
    uint256 taskId,
    TradeSide side,
    string calldata ticker,
    uint256 totalBudget,
    uint256 duration,
    uint256 maxAmountPerTrade,
    uint256 cooldownInterval,
    uint256 deadline,
    bytes calldata ownerSignature
) external onlyRole(AGENT_ROLE)
```

It verifies an EIP-712 `TradePermission(uint256 taskId,uint8 side,bytes32 tickerHash,uint256 totalBudget,uint256 duration,uint256 maxAmountPerTrade,uint256 cooldownInterval,uint256 nonce,uint256 deadline)` signed by `tasks[taskId].owner`, using OZ `EIP712` and `SignatureChecker` so smart wallets also work. The nonce is per owner.

**`executeTrade`**

Before: `executeTrade(taskId, subTaskId, address token, ticker, side, amount, minimumOutputAmount, summary, reasoningHash)`.

After: `executeTrade(taskId, subTaskId, ticker, side, amount, minimumOutputAmount, summary, reasoningHash)`. It checks `side == permission.side`, `keccak256(bytes(ticker)) == permission.tickerHash`, `minimumOutputAmount > 0` and `subTasks[subTaskId].status == SubTaskStatus.Done`. It derives `token = side == Buy ? idrx : protocol.stocks(ticker)`.

**`recordSubTasks`**: reverts `SubTaskTaskMismatch(record.taskId, taskId)` per row.

**Constructor**

Before: `constructor(address protocol_, address admin_)`; the agent gets its role in a separate call.

After: `constructor(address protocol_, address admin_, address guardian_, address agent_)`. It grants `DEFAULT_ADMIN_ROLE` to `admin_`, `GUARDIAN_ROLE` to `guardian_` and `AGENT_ROLE` to `agent_`, so no role grant is needed after deploy. It reverts on any zero address.

**Pause and agent revoke** (new)

The contract now also inherits OZ `Pausable` (`lib/openzeppelin-contracts/contracts/utils/Pausable.sol`).

```solidity
bytes32 public constant GUARDIAN_ROLE = keccak256("GUARDIAN_ROLE");

function pause() external onlyRole(GUARDIAN_ROLE)
function unpause() external onlyRole(GUARDIAN_ROLE)
function revokeAgent(address agent) external onlyRole(GUARDIAN_ROLE)
```

| Function | Responsibility |
|---|---|
| `pause` / `unpause` | Stop or restart the agent. `createTask`, `grantTradePermission`, `recordSubTasks` and `executeTrade` get `whenNotPaused`. `cancelTask` does not, so users can always close a task. |
| `revokeAgent` | Reverts `NotAgent(agent)` when the address has no `AGENT_ROLE`, otherwise calls `_revokeRole(AGENT_ROLE, agent)`. Granting a new agent stays on the timelock. |

The `Before` constructor was checked at `src/AgentTaskManager.sol:162`. `NotAgent(address)` here and `NotCustodian(address)` in Ops are new errors; neither exists today.

### 5.7 Deploy script

```solidity
abstract contract DeterministicDeployer is Script {
    function _salt(address deployer, string memory label) internal pure returns (bytes32);
    function _requireCode(address target, string memory name) internal view;
    function _predictCreate2(bytes32 salt, bytes32 initCodeHash) internal view returns (address);
}

contract DeployScript is DeterministicDeployer {
    function run() external;
}
```

| Function | Responsibility |
|---|---|
| `_salt` | `bytes32(abi.encodePacked(deployer, bytes1(0x00), bytes11(keccak256(bytes(label)))))` |
| `_requireCode` | Reverts before broadcast when CreateX, the Safe factory, the singleton, Arachnid or the PoolManager has no code. |
| `_predictCreate2` | Wraps `CreateX.computeCreate2Address(_guardedSalt(salt), initCodeHash)`. |
| `run` | The call flow in §5.8. |

### 5.8 Call flow

```
DeployScript.run (deployer EOA, one broadcast)
├── _requireCode(CreateX, SafeProxyFactory, SafeSingleton, Arachnid, PoolManager)
├── SafeProxyFactory.createProxyWithNonce(singleton, setup(adminOwners, 2, ...), adminSaltNonce)       -> adminSafe
├── SafeProxyFactory.createProxyWithNonce(singleton, setup(treasuryOwners, 2, ...), treasurySaltNonce) -> treasury
├── CreateX.deployCreate2(salt("pulsar.timelock"), TimelockController(86400, [adminSafe], [adminSafe], 0)) -> timelock
├── CreateX.deployCreate2(salt("pulsar.implementation"), PulsarProtocol)                 -> implementation
├── CreateX.deployCreate2(salt("pulsar.ops"), PulsarProtocolOps)                         -> ops
├── proxy = _predictCreate2(salt("pulsar.proxy"), ERC1967Proxy(implementation, ""))
├── Arachnid.deploy(minedSalt, PulsarSwapHook(poolManager, proxy, idrx, timelock, proxy)) -> hook
├── CreateX.deployCreate2AndInit(salt("pulsar.proxy"), ERC1967Proxy(implementation, ""),
│       initialize(timelock, adminSafe, idrx, treasury, poolManager, hook, ops, custodians)) -> proxy (== predicted)
└── CreateX.deployCreate2(salt("pulsar.agent-task-manager"), AgentTaskManager(proxy, timelock, adminSafe, agent)) -> manager

Remint.run (custodian keys)
└── per ticker in snapshot:
    requestMint (custodian 1) -> approveMint (custodians 2, 3) -> executeMint (custodian 1)
        └── _ensureStock (CREATE2) -> _mint -> _provideMintLiquidity
            └── _createPool -> PoolManager.initialize -> hook._beforeInitialize(sender == proxy)
            └── PoolManager.unlock -> unlockCallback -> _addLiquidity (bounds) -> refund unused IDRX and stock

Governance change
Safe (2 of 3) -> timelock.schedule(target, 0, data, 0, salt, 86400)
    -> backend TimelockIndexerService stores CallScheduled -> frontend GovernanceBanner shows countdown
    -> after 24 h: Safe -> timelock.execute(...) -> CallExecuted -> banner line removed

Protective change (no delay)
Safe (2 of 3, GUARDIAN_ROLE) -> AgentTaskManager.pause() -> AgentTaskManager.revokeAgent(oldAgent)
Safe (2 of 3, GUARDIAN_ROLE) -> PulsarProtocol.unpause() / unpauseHook() / revokeCustodian(custodian)
```

### 5.9 Backend shapes

```go
type TimelockOperation struct {
    ID              string    `gorm:"column:id;primaryKey"`
    Target          string    `gorm:"column:target"`
    Selector        string    `gorm:"column:selector"`
    ActionLabel     string    `gorm:"column:action_label"`
    Calldata        string    `gorm:"column:calldata"`
    ScheduledBlock  int64     `gorm:"column:scheduled_block"`
    ReadyAt         time.Time `gorm:"column:ready_at"`
    Status          string    `gorm:"column:status"`
    TransactionHash string    `gorm:"column:transaction_hash"`
}

type TimelockIndexerService struct {
    Operations  *repository.TimelockOperationRepository
    Checkpoints *repository.TransferIndexerCheckpointRepository
    Config      TimelockIndexerConfig
    client      *ethclient.Client
}

func (service *TimelockIndexerService) Run(ctx context.Context)
func (service *TimelockIndexerService) IndexOnce(ctx context.Context) error
func (repository *TimelockOperationRepository) Upsert(ctx context.Context, operation model.TimelockOperation) error
func (repository *TimelockOperationRepository) MarkStatus(ctx context.Context, id string, status string, transactionHash string) error
func (repository *TimelockOperationRepository) ListPending(ctx context.Context) ([]model.TimelockOperation, error)
func GetPendingGovernanceHandler(c *gin.Context)
```

`Status` is one of `scheduled`, `executed` or `cancelled`. The checkpoint row id for the timelock cursor is `2`. Reusing `TransferIndexerCheckpointRepository` with a second id is UNVERIFIED against its current queries, which may hard-code id `1`.

### 5.10 Frontend shapes

```ts
type PendingGovernanceOperation = {
  id: string;
  target: string;
  actionLabel: string;
  readyAt: string;
};

export function usePendingGovernance(): UseQueryResult<PendingGovernanceOperation[]>;
export function GovernanceBanner(): JSX.Element | null;
```

### 5.11 v1.16 re-audit fixes

**Storage (`PulsarProtocolStorage`), new deploy so the layout can change:**

```solidity
uint256 internal constant MINT_PROPOSAL_LIFETIME = 7 days;

struct MintProposal {
    // ...unchanged fields...
    address requester;
    uint8 approvalCount;
    uint8 rejectCount;
    bool executed;
    bool rejected;
    uint64 createdAt;                       // NEW (R7)
}

error ProposalExpired(uint256 proposalId);
error ProposalNotExpired(uint256 proposalId);
event MintExpired(uint256 indexed proposalId, address indexed closer);
event MintLeftoverReturned(uint256 indexed proposalId, address indexed executor, uint256 idrxAmount, uint256 stockAmount);

// Adds a custodian to the roster once; no point.
function _addToRoster(address custodian) internal {
    if (!isActiveCustodian[custodian]) {
        isActiveCustodian[custodian] = true;
        _activeCustodians.push(custodian);
    }
}

// Counts votes on `id` from roster addresses that still hold CUSTODIAN_ROLE (R9),
// and gives each of them one activity point (R11). The caller reverts when the
// count is below THRESHOLD, which also undoes the points.
function _tallyAndReward(mapping(uint256 => mapping(address => bool)) storage votes, uint256 id)
    internal returns (uint8 count)
{
    uint256 period = activityPeriod;
    uint256 length = _activeCustodians.length;
    for (uint256 index = 0; index < length; index++) {
        address custodian = _activeCustodians[index];
        if (votes[id][custodian] && hasRole(CUSTODIAN_ROLE, custodian)) {
            count++;
            activityPoints[period][custodian]++;
        }
    }
    totalActivityPoints[period] += count;
}
```
**Deleted:** `_recordActivity` in both `PulsarProtocol` and `PulsarProtocolOps`. `approveMint`, `rejectMint`, `approveRedeem` and `rejectRedeem` call `_addToRoster(msg.sender)` instead, so a vote gives no point until the item closes (R11). `_addToRoster` and `_tallyAndReward` live in `PulsarProtocolStorage`, so one copy serves both contracts.

**`PulsarProtocol.requestMint` (R1, R7):**

```solidity
// Before
proposal.approvalCount = 1;
hasApprovedMint[proposalId][msg.sender] = true;
_recordActivity(msg.sender);
// After
proposal.approvalCount = 1;
proposal.createdAt = uint64(block.timestamp);
hasApprovedMint[proposalId][msg.sender] = true;
_addToRoster(msg.sender);
```

**`PulsarProtocol.executeMint` (R6, R7, R9):**

```solidity
// Before
if (proposal.approvalCount < THRESHOLD) revert ThresholdNotMet(proposalId, proposal.approvalCount, THRESHOLD);
...
_refund(idrx, msg.sender, proposal.idrxAmount - idrxUsed);
_refund(stockAddress, msg.sender, proposal.tokenAmount - stockUsed);
// After
if (block.timestamp > proposal.createdAt + MINT_PROPOSAL_LIFETIME) revert ProposalExpired(proposalId);
uint8 approvals = _tallyAndReward(hasApprovedMint, proposalId);
if (approvals < THRESHOLD) revert ThresholdNotMet(proposalId, approvals, THRESHOLD);
...
uint256 idrxLeftover = proposal.idrxAmount - idrxUsed;
uint256 stockLeftover = proposal.tokenAmount - stockUsed;
_refund(idrx, msg.sender, idrxLeftover);
_refund(stockAddress, msg.sender, stockLeftover);
if (idrxLeftover + stockLeftover > 0) emit MintLeftoverReturned(proposalId, msg.sender, idrxLeftover, stockLeftover);
```
`ThresholdNotMet(uint256, uint8, uint8)` and `RedeemThresholdNotMet` keep their signatures (read in `PulsarProtocolStorage.sol:143,146`), so `_tallyAndReward` returns `uint8 count`; checked math reverts if a roster ever passed 255 voters, which cannot happen with roles granted only through the timelock.

**New delegating stub in `PulsarProtocol`:** `function closeExpiredMint(uint256 proposalId) external { _delegateToOps(); }`.

**`PulsarProtocolOps` (R2, R5, R7, R9):**

```solidity
// R2. Before: function distributeFees() external {
function distributeFees() external onlyRole(GUARDIAN_ROLE) {

// R7. New helper used by approveMint and rejectMint instead of _requireOpenProposal.
function _requireLiveProposal(uint256 proposalId) internal view returns (MintProposal storage proposal) {
    proposal = _requireOpenProposal(proposalId);
    if (block.timestamp > proposal.createdAt + MINT_PROPOSAL_LIFETIME) revert ProposalExpired(proposalId);
}

// R7. Closes an expired proposal so the ticker is free again.
function closeExpiredMint(uint256 proposalId) external onlyRole(CUSTODIAN_ROLE) {
    MintProposal storage proposal = _requireOpenProposal(proposalId);
    if (block.timestamp <= proposal.createdAt + MINT_PROPOSAL_LIFETIME) revert ProposalNotExpired(proposalId);
    proposal.rejected = true;
    hasPendingRequest[proposal.ticker] = false;
    emit MintExpired(proposalId, msg.sender);
}

// R9. executeRejectMint, executeRedeem, executeReject. Before: compare the stored count.
uint8 rejects = _tallyAndReward(hasRejectedMint, proposalId);     // executeRejectMint
uint8 approvals = _tallyAndReward(hasApprovedRedeem, requestId);  // executeRedeem
uint8 rejects = _tallyAndReward(hasRejectedRedeem, requestId);    // executeReject

// R5. emergencyWithdraw, after the RemoveAllLiquidity unlock:
hook.lockPool(poolKeys[ticker]);
```

**`PulsarSwapHook` (R3, R5):**

```solidity
mapping(PoolId poolId => bool locked) public poolLocked;              // NEW
error DonationsDisabled();                                            // NEW
error PoolLocked(PoolId poolId);                                      // NEW
event PoolLockChanged(PoolId indexed poolId, bool locked);            // NEW

// Proxy-only, same check as registerPool.
function lockPool(PoolKey calldata key) external {
    if (msg.sender != address(feeConfig)) revert NotFeeConfig(msg.sender);
    PoolId poolId = key.toId();
    poolLocked[poolId] = true;
    emit PoolLockChanged(poolId, true);
}

// getHookPermissions: beforeDonate false -> true.
function _beforeDonate(address, PoolKey calldata, uint256, uint256, bytes calldata) internal pure override returns (bytes4) {
    revert DonationsDisabled();
}

// _beforeAddLiquidity: view -> non-view; after the sender check:
PoolId poolId = key.toId();
if (poolLocked[poolId]) { poolLocked[poolId] = false; emit PoolLockChanged(poolId, false); }

// _beforeSwap: first line after whenNotPaused:
if (poolLocked[key.toId()]) revert PoolLocked(key.toId());
```
`IPulsarSwapHookControl` gains `function lockPool(PoolKey calldata key) external;`. The `_beforeDonate` signature was read from `lib/uniswap-hooks/src/base/BaseHook.sol:287`; marking it `pure` with an override of a non-pure virtual is UNVERIFIED (Solidity allows tightening `view`/`pure` on override), resolved at compile time.

**Call flow, emergency and refill:** custodian → `emergencyWithdraw(T)` → hook paused (all pools) → liquidity of T to treasury → `hook.lockPool(T)` → guardian → `unpauseHook()` → other pools trade, T swaps revert `PoolLocked` → custodian → `addLiquidity(T, ..., bounds)` → `modifyLiquidity` → hook `_beforeAddLiquidity` clears the lock → T trades again.

**Size.** `PulsarProtocol` is 24,159 B (margin 417 B). R1 removes code from `requestMint`; R6, R7 and R9 add code to `executeMint`; the stub adds a selector. The net size is UNVERIFIED until `forge build --sizes`. If it goes over 24,576 B, the heaviest function (likely `executeMint`) moves into `PulsarProtocolOps` and `PulsarProtocol` keeps a `_delegateToOps()` stub, the same pattern as the other 19 stubs; address and ABI do not change. The owner allowed this on 2026-12-17 (D23); the result reports which functions moved. A plain `CALL` through an interface is not used: the function reads proposals, votes and funds in proxy storage and checks the caller's role, which only `delegatecall` keeps.

**Deleted:** nothing. `approvalCount` and `rejectCount` stay.

### 5.12 v1.19 app follow-up

```ts
// contractHooks.ts — New. Same shape as useExecuteRejectMint: simulate, write, wait, record.
export function useCloseExpiredMint(): UseMutationResult<`0x${string}`, Error, bigint>;
//   simulateContract({ functionName: 'closeExpiredMint', args: [proposalId] })
//   -> writeContractAsync -> waitForTransactionReceipt -> recordMintRejectExecution(Number(proposalId), hash)

// contractHooks.ts formatProtocolError — two new branches:
if (errorName === 'ProposalExpired') return `Request #${id} expired after 7 days. Close it to free the ticker.`;
if (errorName === 'ProposalNotExpired') return `Request #${id} has not expired yet.`;

// Deleted: useDistributeFees (contractHooks.ts ~L505-545).

// RequestQueue.tsx RequestActions — first branch, mint only:
const MINT_PROPOSAL_LIFETIME_MS = 7 * 24 * 60 * 60 * 1000;
const isExpired = isMint && Date.now() - new Date(request.created_at).getTime() > MINT_PROPOSAL_LIFETIME_MS;
if (isExpired) return <button className={OUTLINE_BUTTON} onClick={() => run(request, actions.closeExpiredMint)}>Close expired</button>;
// Execute Mint branch: button + <span className="text-[11px] text-[var(--body)]">Unused IDRX or stock returns to your wallet.</span>

// swapHooks.ts — the PoolManager wraps a hook revert in WrappedError(target, selector, reason, details).
const HOOK_ERRORS_ABI = [
  { type: 'error', name: 'WrappedError', inputs: [address target, bytes4 selector, bytes reason, bytes details] },
  { type: 'error', name: 'PoolLocked', inputs: [bytes32 poolId] },
  { type: 'error', name: 'DonationsDisabled', inputs: [] },
];
// When decoding against the protocol ABI fails, decode the revert data against HOOK_ERRORS_ABI;
// for WrappedError decode `reason` again; PoolLocked -> the locked-pool message in §3.11.
```

Whether viem surfaces the raw revert data of an error that is not in the call's ABI (needed to decode `WrappedError` against a second ABI) is UNVERIFIED; resolved by `test_swap_revertsOnLockedPoolAfterUnpause`, which asserts the exact revert bytes `WrappedError(hook, beforeSwap.selector, PoolLocked(poolId), HookCallFailed.selector)`, plus a unit check of the decoder on those bytes. If viem does not expose the data, `WrappedError` and `PoolLocked` are appended to the ABI passed to `simulateContract` instead.

### 5.13 v1.21 redeem expiry

**New** (`PulsarProtocolOps`):
```solidity
// Closes a redeem request older than REDEEM_REQUEST_LIFETIME and refunds the user.
function closeExpiredRedeem(uint256 requestId) external {
    RedeemRequest storage request = _requireOpenRedeemRequest(requestId);
    if (block.timestamp <= request.createdAt + REDEEM_REQUEST_LIFETIME) revert RedeemRequestNotExpired(requestId);
    request.processed = true;
    IERC20(stocks[request.ticker]).safeTransfer(request.user, request.tokenAmount);
    if (request.feeIdrx > 0) IERC20(idrx).safeTransfer(request.user, request.feeIdrx);
    emit RedeemExpired(requestId, msg.sender);
}
```

**Moved:** `requestRedeem` body from `PulsarProtocol` to `PulsarProtocolOps`, unchanged except `request.createdAt = uint64(block.timestamp);`. `PulsarProtocol.requestRedeem` and `PulsarProtocol.closeExpiredRedeem` are `_delegateToOps()` stubs. `_quoteStockToIdrx` moves from `PulsarProtocol` to `PulsarProtocolStorage`, body unchanged.

**Storage:** `RedeemRequest { ...; bool approved; uint64 createdAt; }`; `uint256 internal constant REDEEM_REQUEST_LIFETIME = 7 days;`; `event RedeemExpired(uint256 indexed requestId, address indexed closer);`; `error RedeemRequestNotExpired(uint256 requestId);`.

**Frontend:** `useCloseExpiredRedeem()` mirrors `useCloseExpiredMint()` (simulate, write, wait, `recordRedeemRejectionExecution`). `RequestQueue` uses one `PROPOSAL_LIFETIME_MS` for both kinds and picks `closeExpiredMint` or `closeExpiredRedeem` by kind.

## 6. UI/UX Changes (Lo-Fi)

**Governance banner (every page, above the nav bar):**

```
┌──────────────────────────────────────────────────────────────────────────────┐
│ ⏳ Scheduled change: Upgrade PulsarProtocol implementation · runs in 47h 12m │
│ ⏳ Scheduled change: Set swap fee to 40 bps · Ready to execute               │
└──────────────────────────────────────────────────────────────────────────────┘
│ PulsarFi   Home   Stocks   Portfolio   Custodian                    [Wallet] │
```

**Redeem form:** no visible change. The quoted fee plus a margin is sent as `maximumFeeIdrx`. A revert shows "The redeem fee moved above your limit. Please try again."

**Custodian mint request:** two read-only fields under the amount: "Initial price (IDR)", taken from the Yahoo IDX price, and "Allowed price range ±1%". Execute shows for every custodian once 3 approvals are in.

**Arm panel:** one extra wallet prompt, "Sign trade permission". It is a signature, not a transaction, so no gas.

**Swap modal fee line:**

```
You pay        1,000,000.00 IDRX
Trade fee (0.2%)   2,000.00 IDRX
LP fee (0.3%)      3,000.00 IDRX
You receive (est.)   123.45 BRPTP
Same fees apply when trading this pool directly on Uniswap.
```

**Custodian fee panel (custodian page):**

```
Fees this period            Trade 12,400.00 IDRX · LP 18,600.00 IDRX
Your activity points        6 of 10 (60%)
Your estimated share        Trade 1,736.00 IDRX · LP 8,928.00 IDRX
Carried LP fees             0.00 IDRX
Distributed by the admin Safe.          (v1.19: the button is removed, R2)
```

**Custodian request queue (v1.19):**

```
REQ-12  mint · BBCA  ...  8d   [Close expired]                        (older than 7 days, R7)
REQ-13  mint · TLKM  ...  1h   [Execute Mint]                          (3 approvals in)
                               Unused IDRX or stock returns to your wallet.   (R6)
```

**Swap on a locked pool (v1.19, R5):** the error toast reads "This pool is closed after an emergency withdraw. Trading resumes after liquidity is added again."

## 7. Flowchart

```mermaid
flowchart TD
    A[Audit + Slither done] --> B[Rewrite contracts: V4 only, fixes, renames, no comments]
    B --> C[forge build --sizes: Protocol and Ops each under 24,576 B?]
    C -- no --> B
    C -- yes --> D[Foundry tests + fork tests + Slither re-run]
    D --> E[Deterministic deploy on two forks: addresses equal?]
    E -- no --> B
    E -- yes --> F[Owner: Safe owners, custodian keys, agent wallet, approve broadcast]
    F --> G[Deploy on Arbitrum Sepolia]
    G --> H[Owner approves IDRX mint for pairing]
    H --> I[Remint script: per ticker request, 2 approvals, execute]
    I --> J[Backend + frontend env, ABIs, stocks.contract_address]
    J --> K[Timelock indexer + banner live]
    K --> L[pashov re-audit on new code]
```

## 8. Verification Plan

| Check | Test or command | Resolves |
|---|---|---|
| Sizes | `forge build --sizes` | §3.1 split |
| Four swap cases | `test_swap_feeParityAcrossFourCases`: buy/sell × exact-input/exact-output, both token orders; each pays `(trade + liquidity) bps` of the IDRX leg within 1 wei | fee-bypass-exact-output, exact-output delta sign |
| Venue parity | `test_swap_directPoolManagerSwapPaysSameAsProtocolSwap` (fork; swap through a plain unlock router vs `PulsarProtocol.swap`) | §3.9 goal |
| Split counters | `test_withdrawFees_returnsTradeAndLiquiditySeparately`, `test_withdrawFees_onlyFeeConfig` | `BaseHookFee._afterSwap` split |
| No LP accrual | `test_addLiquidity_accruesNoFeeAfterSwaps` | pool LP fee 0 |
| Init and liquidity gates | `test_initialize_revertsForNonProtocolSender`, `test_addLiquidity_revertsForNonProtocolSender`, `test_executeMint_createsPoolWithGate` (fork) | pool-init-frontrun, `_beforeInitialize` / `_beforeAddLiquidity` signatures |
| Distribution | `test_distributeFees_tradeFeesSplitEqually`, `test_distributeFees_liquidityFeesSplitByPoints`, `test_distributeFees_carriesLiquidityFeesWithoutPoints`, `test_distributeFees_revokedCustodianGetsNothing`, `testFuzz_distributeFees_paysOutOrCarriesEveryUnit` | §3.9 distribution, no IDRX lost to rounding |
| Price bounds | `test_addLiquidity_revertsOutsideBounds`, `test_executeMint_revertsWhenPriceMoved` | missing-liquidity-slippage, empty-pool-price-reset |
| Refund | `test_executeMint_refundsUnusedIdrxAndStock`, `test_executeMint_burnsNothing` | mint-liquidity-leftover |
| Redeem fee cap | `test_requestRedeem_revertsWhenFeeAboveMaximum` | spot-price-fee-manipulation |
| Exclusive votes | `test_rejectRedeem_revertsAfterApprove`, the same for the other three | approve-reject-not-exclusive |
| Any custodian executes | `test_executeRedeem_byNonInitiatorAfterThreshold`, `test_executeRejectMint_byAnyCustodian` | initiator veto |
| Revoked custodian | `test_distributeFees_skipsRevokedCustodian` | revoked-custodian-fee-share |
| Emergency after pause | `test_emergencyWithdraw_succeedsWhenHookAlreadyPaused` | emergency-withdraw-pause-revert |
| Agent consent | `test_grantTradePermission_revertsWithoutOwnerSignature`, `test_grantTradePermission_acceptsErc1271Owner` | missing-owner-consent |
| Budget unit | `test_executeTrade_revertsOnSideMismatch`, `test_executeTrade_revertsOnTickerMismatch` | budget-unit-mismatch, Slither arbitrary-send-erc20 |
| Agent guards | `test_executeTrade_revertsOnZeroMinimumOutput`, `test_executeTrade_revertsOnFailedSubTask`, `test_recordSubTasks_revertsOnForeignTaskId` | leads |
| Invariant | `invariant_protocolIdrxBalanceCoversEscrowAndFees`, `invariant_protocolStockBalanceCoversEscrow` | balance-sweep class cannot return |
| Deterministic addresses | `test_deploy_sameAddressesOnTwoForks` (Arbitrum Sepolia fork + second chain fork) | §3.6, CreateX salt byte 20 behaviour, `deployCreate2AndInit` |
| Governance roles | `test_deploy_deployerHoldsNoRole`, `test_timelock_upgradeNeedsDelay`, `test_deploy_treasuryIsTreasurySafe` | §3.5 |
| Two speeds | `test_guardian_unpausesWithoutDelay`, `test_guardian_revokesCustodianWithoutDelay`, `test_guardian_cannotGrantRole`, `test_guardian_cannotUpgrade`, `test_guardian_cannotRaiseFees`, `test_guardian_lowersFeesWithoutDelay`, `test_timelock_raisesFeesAfterDelay`, `test_timelock_minimumDelayIs24Hours` | §3.5, D8, D10, D11 |
| Agent kill switch | `test_agentTaskManager_pauseBlocksExecuteTrade`, `test_agentTaskManager_cancelTaskWorksWhilePaused`, `test_revokeAgent_removesRoleOnly` | §3.5 agent key leak |
| Proxy size with new stub | `forge build --sizes` | §5.3 `revokeCustodian` stub fits |
| Static analysis | `slither .` on the new tree, triaged in a plan changelog row | Definition of Done |
| Re-mint dry run | `forge script script/Remint.s.sol --fork-url $RPC` (no broadcast): prints the IDRX total and per-ticker price | §3.7 |
| Backend indexer | `go test ./test/service/indexer -run TestTimelockIndexer` against a local anvil timelock | §3.8, checkpoint id reuse |
| Banner | Manual: schedule a no-op on the testnet timelock and check the countdown and the "Ready to execute" line | §6 |
| Re-audit | pashov `solidity-auditor` 1 pass (12 agents, memory on) on the fixed code, plus Slither. Another single pass runs only if this one raises a new finding at 75 or above, after it is fixed. Starts only after the owner confirms; coding and tests finishing does not start it. | DoD |
| R1 no point on request | `test_requestMint_givesNoActivityPoint`, `test_requestMint_addsRequesterToRoster` | activity-point-farming |
| R2 guardian-only distribution | `test_distributeFees_revertsForNonGuardian`, `test_distributeFees_byGuardian` | fee-period-reset |
| R3 donation blocked | `test_donate_reverts` (direct `PoolManager.donate` through an unlock router) | donated-fees-in-caller-delta, `_beforeDonate` override |
| R5 pool lock | `test_emergencyWithdraw_locksPool`, `test_swap_revertsOnLockedPoolAfterUnpause`, `test_addLiquidity_unlocksPool`, `test_lockPool_onlyFeeConfig` | empty-pool-price-push |
| R6 leftover event | `test_executeMint_emitsLeftoverReturned` (pool price moved inside bounds) | mint-liquidity-leftover by design |
| R7 expiry | `test_approveMint_revertsAfterExpiry`, `test_executeMint_revertsAfterExpiry`, `test_closeExpiredMint_freesTicker`, `test_closeExpiredMint_revertsBeforeExpiry` | pending-request-squat |
| R9 active votes | `test_executeMint_ignoresRevokedApproval`, `test_executeRedeem_ignoresRevokedApproval`, `test_executeRejectMint_ignoresRevokedReject` | revoked-custodian-vote-counts |
| R11 points at close | `test_approveMint_givesNoPoint`, `test_executeMint_pointsToWinningApprovers`, `test_executeRejectMint_pointsToRejecters`, `test_executeRedeem_pointsToApprovers`, `test_closeExpiredMint_givesNoPoint`, `test_executeMint_belowThresholdKeepsNoPoint` | two-custodian collusion |
| R12 stub selectors | `test_everyOpsStubExistsInOps` | `_delegateToOps` pairing |
| v1.16 size | `forge build --sizes`: `PulsarProtocol` ≤ 24,576 B, after any move allowed by D23 | §5.11 size |
| v1.19 frontend builds | `npm run lint` and `npm run build` in `frontend/` on the regenerated ABI | §3.11, ABI tuple indexes |
| v1.19 backend builds | `go build ./...` and `go vet ./src/abi/...` in `backend/` on the regenerated binding | §3.11 |
| v1.19 locked-pool decode | `test_swap_revertsOnLockedPoolAfterUnpause` asserts the `WrappedError(... PoolLocked ...)` bytes; the frontend decoder is run once on those bytes with `npx tsx` (scratch, not committed) | §5.12 UNVERIFIED |
| v1.19 manual | On a local anvil deploy (only with the owner's go-ahead to start anvil): the fee panel shows no button; an expired proposal (`anvil` time warp) shows "Close expired" and closes | §3.11 |

| R13 redeem expiry | `test_closeExpiredRedeem_refundsUser`, `test_closeExpiredRedeem_revertsBeforeExpiry`, `test_closeExpiredRedeem_byAnyone`, `test_closeExpiredRedeem_afterSplitVoteAndRevoke`, `test_requestRedeem_setsCreatedAt` | redeem-no-exit |
| v1.21 size | `forge build --sizes`: `PulsarProtocol` ≤ 24,576 B after moving `requestRedeem` | §3.12 size |
| v1.21 last audit | 1 pass (12 agents, memory on) plus Slither on the v1.21 code. This is the last audit: the deploy follows whatever it finds (D27). | D27 |

Every broadcast (deploy, IDRX mint, re-mint, timelock schedule) runs only after the owner approves it, and names the signer before it runs.

## 9. Open Decisions

**Decided (2026-12-15):**

| # | Decision |
|---|---|
| D1 | Keep only `// SPDX-License-Identifier`. Remove `/// @custom:oz-upgrades-unsafe-allow constructor` (the repo does not use `openzeppelin-foundry-upgrades`, so nothing reads it) and all section banners. |
| F1 | Pool LP fee 0. The hook takes trade fee 0.2% and LP fee 0.3%, both in IDRX, the same on PulsarFi and on Uniswap directly. Exact-output swaps are supported. |
| F2 | Trade fee: 30% treasury / 70% custodians, split equally. LP fee: 20% treasury / 80% custodians, split by activity points (1 point per vote). With no points, the custodian part of the LP fee carries over. |
| F3 | Only the proxy can initialize pools and add liquidity (`beforeInitialize` + `beforeAddLiquidity` gates). |
| D6 | `executeMint` only mints, never burns. Unused IDRX and stock go back to the executing custodian. |
| D3 | Tokens recovered by `emergencyWithdraw` go to `treasury`, which is the treasury Safe 2-of-3 (decided 2026-12-16). |
| D4 | The admin Safe unpauses directly through `GUARDIAN_ROLE`, without the timelock (decided 2026-12-16, as part of D8). |
| D8 | Two speeds (decided 2026-12-16). The 24-hour timelock is only for major moves such as an upgrade of the proxy. Protective moves (unpause, pause the agent, revoke the agent or a custodian) go directly from the admin Safe. Table in §3.5. |
| D7a | Admin Safe owners: `0x5617…CAE4`, `0xb31F…fBb7`, `0x42Ce…6b59`. Treasury Safe owners: `0xD3AB…F2D9`, `0x99D7…30Ba`, `0xb56b…020C`. Both 2-of-3. Agent wallet stays `0x4580…4B11`, no multisig (decided 2026-12-16). |
| D9 | Custodians in the new deploy are `CUSTODIAN_1..5` only, threshold 3 of 5. `DEMO_CUSTODIAN_1..3` get no role (decided 2026-12-16). |
| D2 | Owner consent for agent tasks is an EIP-712 signature by the task owner. The agent wallet sends the transaction and pays gas; the contract checks the owner's signature (decided 2026-12-16). |
| D10 | Raising a fee rate goes through the timelock; lowering it is direct from the admin Safe (decided 2026-12-16). |
| D11 | Timelock minimum delay is 24 hours (`86_400`), not 48. It can be raised later through `updateDelay` (decided 2026-12-16). |
| D5 | The `V4` prefix is dropped from function, event and error names, for example `addV4Liquidity` → `addLiquidity` and `emergencyWithdrawV4` → `emergencyWithdraw` (decided 2026-12-16). |
| D7b | Safe `saltNonce` values are `uint256(keccak256("pulsar.safe.admin"))` and `uint256(keccak256("pulsar.safe.treasury"))`, so each Safe has the same address on every chain (decided 2026-12-16). |
| D13 | `script/DeployAgentTaskManager.s.sol` is folded into `Deploy.s.sol` and then deleted (decided 2026-12-16). |
| D12 | When no address holds `CUSTODIAN_ROLE` at distribution time (for example all five revoked after collusion), the custodian part of the trade fee goes to treasury. The custodian part of the LP fee still carries over, because revoked custodians' points are excluded (decided 2026-12-16). |

**Decided (2026-12-17), re-audit fixes (§3.10):**

| # | Decision |
|---|---|
| D14 (R1) | `requestMint` gives no activity point; the requester joins the roster only. |
| D15 (R2) | `distributeFees` is callable only by `GUARDIAN_ROLE` (admin Safe). |
| D16 (R3) | The hook rejects every donation (`beforeDonate` reverts), instead of separating donated fees in the accounting, to keep the code small. |
| D17 (R4, R8) | Spot-price redeem fee and swap partial fill are accepted; R5 closes the free case of both. |
| D18 (R5) | `emergencyWithdraw` locks the emptied pool to swaps; the next liquidity add unlocks it. |
| D19 (R6) | Mint leftovers stay with the executing custodian, who provides the shares and the IDRX (D6), plus a `MintLeftoverReturned` event. |
| D20 (R7, R9) | Mint proposals expire after 7 days; executes count only votes from current custodians. |
| D21 (R10) | Signed slippage for the agent moves to the separate backend plan. |
| D22 (R11) | Activity points are given at close, to current custodians on the winning side only. |
| D23 | If `PulsarProtocol` does not fit, functions move into Ops through `delegatecall` stubs (not interface calls); reported in the result. |
| D24 (R12) | A test checks that every Ops stub selector exists in `PulsarProtocolOps`. |
| D25 | Re-audit is 1 pass plus Slither; repeat one pass only after a new finding at 75 or above (2026-12-17). |
| D26 | The frontend and backend follow-up of R2, R5, R6 and R7 is part of this plan (§3.11), not a separate plan (2026-12-17). |
| D27 (R13) | Redeem requests expire after 7 days and anyone can close an expired one, refunding the user. After this fix one last audit pass runs, and the deploy follows whatever it finds; the deploy itself still waits for the env values and the owner's "jalan" (2026-12-18). |

**Open:** none.
