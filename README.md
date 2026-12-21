<p align="center">
  <img src="prrr-cover.svg" alt="Prrr Protocol" width="720"/>
</p>

<h1 align="center">Prrr — Personal Random Rewards for Reporting</h1>

<p align="center">
  <strong>The first on-chain implementation of EASA</strong><br/>
  A mechanism-design protocol that makes honest reporting the dominant Nash Equilibrium strategy
  by assigning random private scores to reports before anyone knows the outcome.
</p>

<p align="center">
  <a href="https://arxiv.org/abs/2511.12626"><img src="https://img.shields.io/badge/paper-arXiv%3A2511.12626-B31B1B?style=flat-square" alt="arXiv"/></a>
  <img src="https://img.shields.io/badge/network-Base%20Sepolia-0052FF?style=flat-square" alt="Base Sepolia"/>
  <img src="https://img.shields.io/badge/solidity-0.8.24-F0B429?style=flat-square" alt="Solidity"/>
  <img src="https://img.shields.io/badge/built%20with-Foundry-F0B429?style=flat-square" alt="Foundry"/>
  <img src="https://img.shields.io/badge/backend-Go%201.24-00ADD8?style=flat-square" alt="Go"/>
  <img src="https://img.shields.io/badge/license-MIT-22DD88?style=flat-square" alt="MIT"/>
</p>

---

## Table of Contents

1. [The Problem — Why Symmetric Protocols Fail](#1-the-problem--why-symmetric-protocols-fail)
2. [The Solution — EASA](#2-the-solution--easa)
3. [Protocol Mechanics](#3-protocol-mechanics)
4. [Smart Contract Architecture](#4-smart-contract-architecture)
5. [Security Model — The Three-Check Chain](#5-security-model--the-three-check-chain)
6. [Algorithm 3 — All 5 Reward Cases](#6-algorithm-3--all-5-reward-cases)
7. [Reward Parameter Derivation](#7-reward-parameter-derivation)
8. [The Score Function](#8-the-score-function)
9. [Go Backend Services](#9-go-backend-services)
10. [Explorer UI](#10-explorer-ui)
11. [Deployment](#11-deployment)
12. [Quick Start](#12-quick-start)
13. [Running Tests](#13-running-tests)
14. [Known Limitations and v2 Roadmap](#14-known-limitations-and-v2-roadmap)
15. [References](#15-references)

---

## 1. The Problem — Why Symmetric Protocols Fail

Decentralised reporting systems — where anonymous agents submit claims about real-world events
and are rewarded for accuracy — face a fundamental impossibility.

**Theorem 1 (Chen, Ke, Deng, Eyal 2025):** No symmetric reward protocol can simultaneously
satisfy all three of:

| Property | What it means |
|---|---|
| **Incentive Compatibility** | No agent has a profitable deviation from honest reporting — following the protocol is an equilibrium |
| **Efficiency** | The validator includes at most C reports per epoch — fixed block capacity regardless of how many are submitted |
| **Progress** | In equilibrium, honest reports are actually submitted — the system makes forward progress |

Any real deployment adds a fourth requirement: **Decentralisation** (no single party controls the
outcome or can be bribed to skew it) — making the design space doubly constrained.

A symmetric protocol treats all reports with the same reward function regardless of who submitted
them. The theorem proves this is structurally broken — any symmetric design can be gamed by
a coalition that coordinates to produce arbitrary outcomes.

Existing systems like prediction markets, oracle networks, and peer prediction mechanisms are
all symmetric in this sense. They trade off at least one of the three properties.

---

## 2. The Solution — EASA

Prrr breaks the impossibility using **Ex-Ante Synthetic Asymmetry (EASA)**.

The core insight is to introduce *artificial randomness* in the assignment of rewards — not in
the final payout, but in the *identity* of who receives what. Before any report is scored,
each submission is secretly assigned a random value drawn from a polarised distribution.
No agent knows their score relative to others. The asymmetry is real but its assignment is blind.

This breaks the impossibility theorem's precondition. The protocol is no longer symmetric in
the relevant sense — two identical reports can receive different scores purely due to randomness.
Agents cannot form a profitable coalition because they cannot predict which of them will win.

The result, proven in the paper, is that following the protocol constitutes a
**Subgame-Perfect Nash Equilibrium** robust against:

- Sybil attacks (entering N times does not increase expected reward)
- Publisher-validator collusion (Lemma 3: combined revenue equals honest play)
- Skipping attacks (abstaining is not profitable — Property 2)

---

## 3. Protocol Mechanics

Each epoch proceeds through five phases:

```
IDLE
 │
 ▼
COMMIT   (blocks 0 → TPUB-1 of epoch)
  Agents call enter(reportHash) payable
  Each agent deposits DEPOSIT = 0.0003 ETH
  reportHash = keccak256(report content)
  Up to NMAX = 100 agents per epoch
 │
 ▼  futureBlock = epochStart + interval + X_LOOKAHEAD (128 blocks)
    Validator calls commitSk(epochId, keccak256(Sk))
    ← Must arrive ≥ MIN_COMMIT_LEAD (32) blocks before futureBlock
    ← Sk chosen before Qk exists → cannot be aligned with RANDAO
 │
 ▼
BLOCK    (futureBlock+1 → futureBlock+256)
  futureBlock mines → Qk = prevRandao is now fixed and public
  Validator fetches RLP-encoded futureBlock header
  Verifies: keccak256(rlpHeader) == blockhash(futureBlock)
  Extracts: Qk = prevRandao (field [13] of Cancun header)
  Signs:    sig = ECDSA.sign(keccak256(Qk ‖ Sk), validatorPrivKey)
  Scores:   score(Sk, hash, Qk) for every agent hash
  Submits:  submitBlock(epochId, Sk, sig, rlpHeader, rank1Hash, rank2Hash)
 │
 ▼
CHALLENGE  (7 days)
  Any excluded agent whose score > rank2Score may call challenge()
  FraudProof verifies on-chain: VRFVerifier.score(Sk, excludedHash, Qk)
  If fraud proven: validator reward slashed, 50% bounty to challenger
 │
 ▼
CLOSED
  rank1 and validator call withdrawReward()
  Rewards unlocked, challenge window expired
```

If the validator misses the submit window (futureBlock+256), agents call `reclaimDeposit()`
to recover their 0.0003 ETH. Non-winning deposits after a successful epoch accumulate in the
`protocolReserve` — consistent with the paper's model (§3.1) where publishers bear a fixed
cost `cj` per report independent of outcome. The owner can withdraw accrued reserve via
`withdrawProtocolReserve(amount)`, subject to a solvency guard ensuring pending agent rewards
are always covered.

---

## 4. Smart Contract Architecture

Three contracts, one pure library, zero external RLP dependencies.

```
src/
├── Prrr.sol           ← Core game engine
├── FraudProof.sol     ← Enforcement + bounty
└── lib/
    └── VRFVerifier.sol ← ECDSA-VRF + polarized score + inline RLP parser
```

### Prrr.sol

The core engine implements the full protocol state machine. Key responsibilities:

- **Phase tracking** — `phaseOf(epochId)` returns the current phase from pure block arithmetic,
  no storage required. Five phases: IDLE, COMMIT, BLOCK, CHALLENGE, CLOSED.
- **Epoch math** — all timing is deterministic:
  ```solidity
  epochStartBlock(id) = startBlock + (id-1) × interval
  epochFutureBlock(id) = epochStartBlock(id) + interval + X_LOOKAHEAD
  ```
- **commitSk** — validator locks `keccak256(Sk)` on-chain before `futureBlock` mines,
  with a `MIN_COMMIT_LEAD = 32` block enforced deadline. Cannot use zero as sentinel.
- **enter** — agent deposits DEPOSIT, records `reportHash → agent` and `agent → reportHash`
  bidirectionally. Duplicate hash and duplicate agent guards prevent Sybil double-entry.
- **submitBlock** — three independent security checks (see §5), then all 5 Algorithm 3
  cases (see §6), then a 7-day challenge window is opened.
- **withdrawReward / reclaimDeposit** — pull-based ETH accounting with zero-before-transfer
  reentrancy guard.
- **markFraudProven** — called exclusively by FraudProof. Zeroes rank1 and validator rewards,
  transfers validator's ETH to FraudProof for bounty custody.
- **protocolReserve / epochDeposits** — `epochDeposits[epochId]` accumulates `N × DEPOSIT`
  per epoch; after settlement, `protocolReserve` grows by `deposited − allocated`. Emits
  `ProtocolReserveIncreased` per epoch.
- **withdrawProtocolReserve(amount)** — owner-only. Two guards: `amount ≤ protocolReserve`
  and `balance − amount ≥ totalLockedRewards` (solvency). Prevents draining agent rewards.

### FraudProof.sol

The enforcement contract where excluded agents prove fraud during the CHALLENGE window.

- `setPrrr(address)` — one-time deployer-only binding (resolves circular deployment dependency)
- `challenge(epochId, excludedHash)` — the challenger proves their score beats rank2's score
  using the same on-chain VRF. Succinct case (rank2 == address(0)) handled separately.
- `withdrawBounty()` — challenger pulls their 50% share
- `withdrawRemainder()` — deployer withdraws the other 50%. Guards against draining pending
  bounties via `totalPendingBounty` tracking.

### VRFVerifier.sol

A pure library — no deployment, linked at compile time. Three functions:

**`verify(Qk, Sk, sig, validatorAddr)`** — ECDSA-VRF authentication. Confirms only the
validator's private key produced this signature. Not full RFC 9381 EC-VRF (see §14).

**`score(Sk, reportHash, Qk)`** — the polarized RV function from paper §5.5. Qk is
included in the hash to close the Sk-iteration attack (see §8).

**`extractRandao(rlpHeader)`** — inline RLP parser. Zero external library dependency.
Walks the 20-field Cancun header, skips fields [0]–[12], reads prevRandao at field [13]
as a 32-byte string (not uint — preserving leading zero bytes via assembly `mload`).

### Deployment Order

```
1. FraudProof()                          ← no Prrr address yet
2. Prrr()                                ← owner = deployer
3. Prrr.initGame(validator, fraudProof, startBlock, interval)
4. FraudProof.setPrrr(prrrAddress)       ← one-time binding
```

---

## 5. Security Model — The Three-Check Chain

`submitBlock` enforces three independent checks. Each one alone is insufficient.
All three must pass.

### Check 1 — Commitment Match

```solidity
require(skCommitments[epochId] != bytes32(0));            // must have committed
require(skCommitments[epochId] == keccak256(abi.encodePacked(Sk)));
```

Proves Sk was chosen and locked on-chain **before** Qk existed. Without this check,
the validator could reveal any Sk after seeing Qk and craft a signature to match.

### Check 2 — Authentic Qk via rlpHeader

```solidity
require(keccak256(rlpHeader) == blockhash(futureBlock));
bytes32 Qk = VRFVerifier.extractRandao(rlpHeader);
```

Proves Qk came from an unpredictable external source — the Ethereum consensus RANDAO.
Without this check, the validator could supply an arbitrary Qk as a parameter and choose
one that produces favorable scores.

**Why not `block.prevrandao`?** Same-block prevrandao is manipulable: a validator/block-proposer
can call `submitBlock`, read `block.prevrandao`, compute scores, revert if unfavorable,
and retry — at cost of only gas. Future-block RANDAO eliminates this: the relevant block
is predetermined, not the current one.

### Check 3 — ECDSA Signature

```solidity
require(VRFVerifier.verify(Qk, Sk, sig, validator));
```

Proves Sk was cryptographically bound to this specific Qk by the validator's private key.
Without this check, the validator could supply arbitrary Sk and iterate freely after Qk
is known.

### MIN_COMMIT_LEAD = 32 Blocks

```solidity
require(block.number + MIN_COMMIT_LEAD < epochFutureBlock(epochId));
```

Closes the RANDAO lookahead attack: a validator who is also a block proposer has partial
visibility into upcoming RANDAO values 1–2 blocks in advance. Requiring commitment at
least 32 blocks (~64 s on Base Sepolia at 2 s/block) before `futureBlock` ensures
commitment happens before RANDAO is predictable even to a proposer.

### Sentinel Guards

```solidity
require(Sk != bytes32(0));                                     // epochSk sentinel
require(rank1Hash != rank2Hash || rank2Hash == bytes32(0));    // duplicate hash
require(skCommitment != bytes32(0));                           // commitSk sentinel
```

The `epochSk` mapping uses `bytes32(0)` as "not submitted". Allowing Sk = 0 would let
a second `submitBlock` call pass the `epochSk[epochId] == bytes32(0)` guard, overwriting
rewards. Duplicate rank hashes would assign rewards to the same agent twice, then zero
the second assignment.

---

## 6. Algorithm 3 — All 5 Reward Cases

`_settleEpoch` implements the complete reward schedule from Algorithm 3 of the paper.
Cases 3–5 are the punishment mechanism — the validator earns zero as a disincentive for
incorrect submission.

| Case | Condition | rank1 earns | Validator earns |
|---|---|---|---|
| **1 — standard** | s1 ≥ s2 > RMIN (two valid reports) | s1 − s2 | s2 |
| **1-tie** | s1 == s2 == RMAX | 0 ETH† | RMAX |
| **2 — succinct** | rank2Hash == bytes32(0) | s1 − RMIN | RMIN |
| **3 — excess** | > 2 reports submitted | s1 − RMIN | 0 |
| **4 — wrong order** | s1 < s2 | s1 | 0 |
| **5 — s2 at floor** | s2 == RMIN | s1 | 0 |

†Case 1-tie: when both rank1 and rank2 independently score RMAX (~1 in 10,000 epochs),
rank1 earns `s1 − s2 = 0`. Correct per §5.2.4.

**Case 3 is architecturally prevented** — `submitBlock` accepts exactly two hash parameters.
A validator who submits fewer than the top-2 qualifying reports triggers Case 4 or 5 on
the on-chain score verification, earning zero.

**Cases 4 & 5** — the validator's withheld share (`s2` or `RMIN`) is redistributed to
rank1 rather than absorbed into the protocol reserve. This ensures rank1 always earns at
least their full score `s1` when the validator misbehaves.

---

## 7. Reward Parameter Derivation

Parameters are not arbitrary — each is derived from formal proofs in the paper.

| Constant | Value | Derivation |
|---|---|---|
| `RMIN` | 0.0001 ETH | Floor for skipping resistance: RAllPub(Nmax) < RMIN |
| `RMAX` | 0.0003 ETH | Ceiling: RMAX/RMIN = 3.0 < 1+e ≈ 3.718 (Property 2) |
| `DEPOSIT` | 0.0003 ETH | = RMAX, self-funding: one deposit covers one max payout |
| `NMAX` | 100 | Monotonicity domain: N ≤ 1/p = 100 (Property 1) |
| `P_THRESHOLD` | MAX_UINT256 / 100 | p = 1/NMAX = 1% RMAX probability |
| `TPUB` | 100 blocks | Commit window (~3.3 min on Base Sepolia at 2 s/block) |
| `X_LOOKAHEAD` | 128 blocks | Past re-org depth + proposer lookahead |
| `MIN_COMMIT_LEAD` | 32 blocks | Proposer RANDAO lookahead bound (~64 s) |
| `CHALLENGE_DURATION` | 7 days | Standard settlement window |

**Skipping resistance verification (Property 2):**

```
RAllPub(100) = 100 × (1/100) × (99/100)^99 × (RMAX − RMIN)
             ≈ 1 × 0.3697 × 0.0002 ETH
             ≈ 0.000074 ETH  <  RMIN (0.0001 ETH)  ✓

RMAX / RMIN = 3.0  <  1 + e ≈ 3.718  ✓
```

**Reward monotonicity (Property 1):** Holds for N ≤ 1/p = 100 = NMAX ✓

If NMAX is ever changed, `P_THRESHOLD = type(uint256).max / NMAX` must change to match.

---

## 8. The Score Function

```solidity
function score(bytes32 Sk, bytes32 reportHash, bytes32 Qk)
    internal pure returns (uint256)
{
    uint256 h = uint256(keccak256(abi.encodePacked(Sk, reportHash, Qk)));
    return h <= RMAX_THRESHOLD ? RMAX : RMIN;
}
```

### Why Qk is in the score — the Sk-iteration attack

The paper's original score function `RV(Rpt, S)` does not include Qk because in the paper's
model the validator IS the block proposer — Sk is derived from Qk via EC-VRF, so Qk is
already implicit in Sk. Our architecture separates validator from block proposer, which
creates a window:

```
During COMMIT phase:
  All reportHashes are public on-chain
  futureBlock not yet mined → Qk does not exist

Without Qk in score:
  Validator iterates: score(Sk_i, aliceHash) == RMAX?
  Finds Sk_opt where preferred agent wins
  Commits keccak256(Sk_opt) — MIN_COMMIT_LEAD satisfied
  Scores are now determined — Alice always wins

With Qk in score:
  score(Sk, reportHash, Qk) cannot be evaluated without Qk
  Validator must commit Sk blindly — no iteration possible
  Attack is cryptographically closed ✓
```

### Why raw keccak256(reportHash) would break the equilibrium

The polarized function must use `abi.encodePacked(Sk, reportHash, Qk)` — not raw hashing.
Using raw keccak256 without Sk would make scores predictable at entry time, breaking
the ex-ante asymmetry that the entire equilibrium proof depends on.

---

## 9. Go Backend Services

Three independently deployable services share a common internal library. The **explorer**
and **validator** share a **PostgreSQL database** (e.g. [Neon](https://neon.tech)
serverless). The **agent** is stateless — it reads chain state directly and requires no DB.

```
service/
├── services/
│   ├── explorer/   ← Public read-only API + embedded UI + indexer
│   ├── agent/      ← Autonomous agent loop
│   └── validator/  ← Epoch commitment and settlement
└── internal/
    ├── chain/      ← ethclient wrapper, retry, nonce, WebSocket reconnect
    ├── vrf/        ← Score, SignVRF, VerifyVRF, ExtractRandao
    ├── indexer/    ← Event backfill + live subscription with reorg safety
    ├── store/      ← PostgreSQL store (pgx driver, used by explorer + validator)
    ├── explorer/   ← HTTP handlers + static UI
    ├── agent/      ← Enter, watch, challenge, withdraw logic
    └── validator/  ← CommitSk, FindTop2, Submit logic
```

```
┌──────────────────────────────────────────────────────┐
│                  Base Sepolia (L2)                    │
│                                                       │
│  ┌───────────────┐      ┌──────────────────────────┐ │
│  │   Prrr.sol    │◄────►│     FraudProof.sol       │ │
│  │ (game engine) │      │  (slash + bounty)        │ │
│  └───────┬───────┘      └──────────────────────────┘ │
│          │ VRFVerifier.sol (library, compile-linked)  │
└──────────┼───────────────────────────────────────────┘
           │ WebSocket RPC (PublicNode / Infura)
    ┌──────┼──────────────────────────────────────────┐
    │      │          Go Services                      │
    │  ┌───▼──────┐  ┌──────────┐  ┌──────────────┐  │
    │  │Validator │  │  Agent   │  │   Explorer   │  │
    │  │ Service  │  │ Service  │  │ Service +    │  │
    │  │          │  │          │  │ Indexer      │  │
    │  └────┬─────┘  └────┬─────┘  └──────┬───────┘  │
    │       └─────────────┴────────────────┘          │
    │                      │                          │
    │          ┌────────────▼────────────┐            │
    │          │   PostgreSQL            │            │
    │          │  (shared across all     │            │
    │          │   services, e.g. Neon)  │            │
    │          └─────────────────────────┘            │
    └──────────────────────────────────────────────────┘
```

### Explorer service

Indexes all Prrr contract events into the shared PostgreSQL database and serves a REST
API consumed by the embedded single-page explorer UI.

Event indexing covers: `AgentEntered`, `SkCommitted`, `EpochSettled`, `RewardsLocked`,
`RewardWithdrawn`, `DepositReclaimed`, `FraudConfirmed`, `ValidatorSet`.

The indexer uses `REORG_SAFETY_DEPTH = 5` — always resumes from `last_indexed_block - 5`
on startup. Base Sepolia 1–2 block reorgs are common. An orphaned `AgentEntered` event in
the DB that is not on the canonical chain would cause `submitBlock` to revert with
`InvalidRank1`. Block hash pairs are tracked for reorg detection.

Backfill fetches logs in batches of 500 blocks — the limit enforced by PublicNode's
free RPC tier. On first run, backfill starts from `contract.startBlock()` to avoid
scanning millions of irrelevant pre-deployment blocks.

### Agent service

Autonomous loop that:
1. Registers itself in the DB on startup — visible in the explorer immediately, even
   across restarts when the epoch was already entered in a previous run
2. Calls `enter(reportHash)` during COMMIT — chain-authoritative `hasEntered` check
   (reads `Commits(epochId, addr)` view) prevents double-entry on fresh containers
3. Challenges fraud if its excluded score > rank2Score during CHALLENGE phase
4. Withdraws rewards during CLOSED phase
5. Reclaims deposit if the validator missed the submit window

### Validator service

The most time-critical service:

1. **CommitSk** — generates a random Sk, persists it to the DB FIRST (crash-safe), then
   submits `keccak256(Sk)` on-chain. Timing guard: only commits when
   `currentBlock < futureBlock − MIN_COMMIT_LEAD`. Logs current phase on every tick.

2. **FindTop2** — scores all agent hashes with `score(Sk, hash, Qk)`, sorts descending
   by score with ascending hash tie-break (matching Algorithm 2 line 4 of the paper).
   Tie-break must match exactly — otherwise excluded agents with equal scores file
   incorrect challenges.

3. **Submit** — fetches RLP-encoded futureBlock header, extracts Qk via `header.MixDigest`
   (go-ethereum's canonical post-Merge mapping for prevRandao), signs `keccak256(Qk ‖ Sk)`
   with V adjusted from {0,1} to {27,28} for OpenZeppelin ecrecover compatibility,
   calls `submitBlock` with a 1.3× gas multiplier and 200,000 gas floor.

4. **Startup check** — reads `prrr.validator()` on-chain and fatals immediately if the
   address doesn't match the configured key. Surfaces `NotValidator` reverts before the
   first `commitSk` attempt.

### Key engineering fixes

| Issue | Fix |
|---|---|
| `crypto.Sign` returns V in {0,1}, OpenZeppelin expects {27,28} | `sig[64] += 27` in SignVRF |
| Sk lost on crash between generate and mine | SaveSk to DB before any network call |
| `hasEntered` on fresh container reads empty DB | Chain view call `Commits(epochId, addr)` |
| `NonceManager.Next()` + `Advance()` double-increments nonce | Removed `Advance()` — Next() is sole incrementer |
| Contract emits `FraudConfirmed`, indexer watched wrong name | Correct event names match current Prrr.sol exactly |
| `epochId == 0` before `startBlock` causes uint64 underflow | Guard at top of both service loops |
| WebSocket subscription silently dies on connection drop | `SubscribeWithReconnect` loop with re-dial |
| Viper `AutomaticEnv` doesn't override keys set to `""` in config.yaml | Explicit `os.Getenv` fallback for `DATABASE_URL`, `PRIVATE_KEY` |
| Backfill batch 2000 rejected by PublicNode (max 500) | `backfillBatchSize = 500` |
| Agent registered nowhere across restarts | `RegisterAgent` on startup (INSERT … ON CONFLICT DO NOTHING) |

---

## 10. Explorer UI

A polished single-page application served by the explorer binary.

**Eight views:**

| View | What it shows |
|---|---|
| **Dashboard** | Live block number, current epoch & phase, epoch length, total reports, RMAX outcomes, active challenges. Refreshes every 12 s. |
| **Epochs** | All epochs — phase badge, report count, rank1/rank2 scores (RMAX/RMIN), Algorithm 3 case, validator reward, rank1 reward. |
| **Reports** | All committed report hashes with polarized scores and rewards per epoch. |
| **Agents** | Leaderboard ranked by RMAX wins — address, hit rate vs expected 1%, total earned ETH. |
| **Validators** | Validator registry — address, epochs served, punishment count (Cases 4+5), status. |
| **Parameters** | All 9 protocol constants with inline paper-derived proofs (skipping resistance, monotonicity bounds, RMAX/RMIN ratio). |
| **VRF Verify** | Three-step off-chain verifier — paste any (Sk, commitment, sig) to check each check independently. |
| **Reward Calc** | Interactive Algorithm 3 calculator — input scores and N, get exact case label and reward breakdown with skipping resistance check. |

**API endpoints:**

```
GET /api/stats
GET /api/chain/status          ← blockNumber, currentEpochId, phase, epochLength, syncLatencyMs
GET /api/epochs?limit=&offset=
GET /api/epochs/:id
GET /api/epochs/:id/reports
GET /api/reports?limit=&offset=
GET /api/agents?limit=&offset=
GET /api/agents/:address
GET /api/validators
GET /api/verify/vrf
GET /api/verify/score
GET /api/parameters
```

**Notable UI decisions:**

- Scores shown as `■ RMAX` / `□ RMIN` — binary, matching the contract's polarized function.
  No decimal approximations that imply false precision.
- The chain status panel shows epoch length in blocks alongside the current block —
  so observers can estimate when the next phase transition happens.
- Parameters panel includes all paper-derived math inline: skipping resistance calculation,
  RMAX/RMIN ratio bound, monotonicity domain.

---

## 11. Deployment

### Contracts — Base Sepolia

| Contract | Address |
|---|---|
| `Prrr` | [`0xb55D3f3dd8F41Fe51a5CAc359422B257d1740125`](https://base-sepolia.blockscout.com/address/0xb55D3f3dd8F41Fe51a5CAc359422B257d1740125) |
| `FraudProof` | [`0xdC059e11f42010323e8C6e95FCD8EE51240221B1`](https://base-sepolia.blockscout.com/address/0xdC059e11f42010323e8C6e95FCD8EE51240221B1) |

All contracts verified on [Base Sepolia Blockscout](https://base-sepolia.blockscout.com).

### Deployed configuration

```
startBlock:         39211108
interval:           500 blocks (~17 min on Base Sepolia at 2 s/block)
TPUB:               100 blocks (~3.3 min)
X_LOOKAHEAD:        128 blocks
MIN_COMMIT_LEAD:    32 blocks
Submit window:      256 blocks after futureBlock
Challenge duration: 7 days
```

### Explorer — Live

```
https://prrr.example.com
```

---

## 12. Quick Start

### Prerequisites

- [Foundry](https://getfoundry.sh) — `forge --version` >= 0.2.0
- [Go](https://go.dev) 1.24+
- [Docker](https://docker.com) + Docker Compose
- A Base Sepolia WebSocket RPC endpoint (e.g. [PublicNode](https://www.publicnode.com))
- A PostgreSQL database — [Neon](https://neon.tech) free tier works

### Clone and build contracts

```bash
git clone https://github.com/your-handle/prrr-protocol
cd prrr-protocol/contracts

forge build
forge test -vvv
```

### Deploy to Base Sepolia

```bash
forge script script/Deploy.s.sol \
  --rpc-url $RPC_URL \
  --broadcast \
  --verify \
  -vvvv
```

Then initialize:

```bash
cast send $PRRR_ADDR \
  "initGame(address,address,uint64,uint64)" \
  $VALIDATOR_ADDR $FRAUD_PROOF_ADDR $START_BLOCK $EPOCH_LENGTH \
  --rpc-url $RPC_URL --private-key $OWNER_KEY
cast send $FRAUD_PROOF_ADDR "setPrrr(address)" $PRRR_ADDR \
  --rpc-url $RPC_URL --private-key $OWNER_KEY
```

### Environment variables

Services have different dependencies:

```bash
# Explorer + Validator (both use the shared DB)
export DATABASE_URL="postgresql://user:pass@host/db?sslmode=require"

# All services
export RPC_URL="wss://base-sepolia-rpc.publicnode.com"
export CONTRACT_ADDRESS="0x..."
export CHAIN_ID=84532           # Base Sepolia

# Validator + Agent only
export PRIVATE_KEY="your64hexchars"   # no 0x prefix
```

### Run locally (Go)

```bash
cd service

# Explorer (starts indexer + HTTP server on :8080)
go run ./services/explorer

# Validator
go run ./services/validator

# Agent
go run ./services/agent
```

### Run with Docker Compose

```bash
cd service
docker compose up --build
```

Each service has a `Dockerfile` under `services/{name}/`.

---

## 13. Running Tests

### Contract unit tests

```bash
# All tests
forge test -vvv

# Specific test suites
forge test --match-test testSubmitBlock -vvv
forge test --match-test testFraud -vvv
forge test --match-test testExtractRandao -vvv   # inline RLP parser
forge test --match-test testScore -vvv           # polarized function with Qk

# Coverage
forge coverage
```

### What the tests cover

```
Prrr.t.sol:
  ✓ initGame: interval enforcement, startBlock > current block
  ✓ commitSk: sentinel guard, MIN_COMMIT_LEAD enforcement, deadline
  ✓ enter: duplicate agent, duplicate hash, wrong deposit, phase guard
  ✓ submitBlock: each of the 3 checks independently, all sentinel guards
  ✓ submitBlock: all 5 Algorithm 3 cases including Case 1-tie (s1==s2==RMAX)
  ✓ withdrawReward: locked during CHALLENGE, blocked if fraudProven
  ✓ reclaimDeposit: window expiry, epoch-was-submitted guard
  ✓ phaseOf(0): returns IDLE (uint64 underflow guard)

FraudProof.t.sol:
  ✓ setPrrr: one-time, deployer-only
  ✓ challenge: hash ownership, exclusion check, score threshold
  ✓ withdrawRemainder: cannot drain pending bounties
  ✓ withdrawBounty: challenger receives correct 50%

VRFVerifier.t.sol:
  ✓ extractRandao: correct field [13] from minimal Cancun header
  ✓ extractRandao: prevRandao with leading zero byte (assembly cast, not toUint)
  ✓ score: polarized distribution at P_THRESHOLD boundary
  ✓ score: Qk changes output for same Sk+reportHash pair

integration/FullRound.t.sol:
  ✓ initGame → commitSk → agents enter →
    vm.setBlockhash(futureBlock, keccak256(rlpHeader)) →
    vm.roll(futureBlock+1) → submitBlock →
    vm.warp(7 days) → rank1 withdraws → validator withdraws

integration/FraudScenario.t.sol:
  ✓ Validator picks rank3 → excluded agent challenges →
    fraud proven → validator slashed → challenger 50% bounty
```

### Go service tests

```bash
cd service
go test ./...
```

---

## 14. Known Limitations and v2 Roadmap

### ECDSA-VRF Uniqueness Gap

This implementation uses ECDSA-VRF, not full RFC 9381 EC-VRF.

ECDSA-VRF provides:
- **Authentication** — only the validator's private key produced this proof
- **Temporal binding** — Sk fixed before Qk via `commitSk` + `MIN_COMMIT_LEAD`

ECDSA-VRF does NOT provide:
- **Uniqueness** — the validator could theoretically iterate Sk values against known
  reportHashes before committing

This is bounded but not eliminated by:
1. **Qk in score** — iteration requires knowing Qk, which doesn't exist at commit time
2. **MIN_COMMIT_LEAD** — closes the RANDAO lookahead attack
3. **Lemma 3** — proves validator-publisher collusion yields no extra revenue

Full EC-VRF (RFC 9381) would eliminate this gap cryptographically but requires:
- ~500,000 gas for on-chain elliptic curve scalar multiplication (vs ~3,000 for ecrecover)
- Or a custom precompile not available on vanilla testnets

The `VRFVerifier.verify()` function signature is designed to accept a full EC-VRF proof
without changing any other contract — it is the v2 upgrade path.

### Why EC-VRF cannot be used directly

RFC 9381 EC-VRF requires `Sk = GEN_VRF(Qk, privKey)` — Qk must exist before Sk is
derived. Our architecture requires the opposite: Sk must be committed before Qk exists.
These requirements are mutually exclusive when the validator is separate from the block
proposer. EC-VRF applies cleanly only when both roles are unified.

### v2 Roadmap

| Item | Description |
|---|---|
| Full EC-VRF | RFC 9381 proof if an affordable precompile becomes available |
| Multiple validators | Validator staking + rotation |
| Validator staking | Economic skin-in-the-game beyond punishment mechanism |
| ERC20 deposits | Flexible token support alongside ETH |
| BlockHeaderOracle | Separate contract for reusable RLP header verification |

---

## 15. References

**Paper:**
Chen, C., Ke, S., Deng, X., & Eyal, I. (2025).
*Prrr: Personal Random Rewards for Blockchain Reporting.*
arXiv:2511.12626. IC3 / Technion / Peking University.

**Key theorems implemented:**
- Theorem 1: Impossibility of symmetric protocols
- Theorem 2: EASA achieves SPNE under Prrr
- Lemma 3: Publisher-validator collusion yields zero additional revenue
- Property 1: Reward Monotonicity (N ≤ 1/p = NMAX)
- Property 2: Skipping Resistance (RAllPub(Nmax) < RMIN)
- Algorithm 2: Top-2 selection with ascending hash tie-break
- Algorithm 3: Five-case reward distribution

**Technical references:**
- [Future-block RANDAO entropy](https://medium.com/@alexbabits/why-block-prevrandao-is-a-useless-dangerous-trap-and-how-to-fix-it-5367ed3c6dfc)
- [entropy-oracle reference implementation](https://github.com/alexbabits/entropy-oracle)
- [RFC 9381 — Verifiable Random Functions](https://www.rfc-editor.org/rfc/rfc9381)
- [EIP-4399 — RANDAO as prevRandao](https://eips.ethereum.org/EIPS/eip-4399)
- [Cancun header RLP structure](https://github.com/ethereum/go-ethereum/blob/master/core/types/block.go)

---

<p align="center">
  Built for the <strong>Shape Rotator Virtual Hackathon</strong> — Encode Club 2025<br/>
  <em>Implementing EASA on Ethereum: from impossibility theorem to Nash Equilibrium in three contracts.</em>
</p>
