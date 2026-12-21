# Prrr Protocol — Contracts

Solidity implementation of the EASA mechanism from
[arXiv:2511.12626](https://arxiv.org/abs/2511.12626) (Chen, Ke, Deng, Eyal 2025).

---

## Deployed Addresses — Base Sepolia

| Contract | Address |
|---|---|
| `Prrr` | `0xb55D3f3dd8F41Fe51a5CAc359422B257d1740125` |
| `FraudProof` | `0xdC059e11f42010323e8C6e95FCD8EE51240221B1` |

Both contracts are verified on [Base Sepolia Blockscout](https://base-sepolia.blockscout.com).

---

## Source Layout

```
src/
├── Prrr.sol              ← Core protocol state machine
├── FraudProof.sol        ← Fraud enforcement + bounty distribution
└── lib/
    └── VRFVerifier.sol   ← ECDSA-VRF, polarized score, inline RLP parser (pure library)

script/
└── Deploy.s.sol          ← Foundry broadcast deploy script

test/
├── unit/
│   ├── Prrr.t.sol        ← Full protocol unit tests (all 5 Algorithm 3 cases)
│   ├── FraudProof.t.sol  ← Challenge, bounty, remainder tests
│   └── VRFVerifier.t.sol ← Score, extractRandao, RMIN/RMAX constants
└── integration/
    ├── FullRound.t.sol   ← initGame → enter → submitBlock → withdraw
    └── FraudScenario.t.sol ← Validator picks wrong agent, fraud proven, bounty paid
```

---

## Protocol Parameters

| Constant | Value | Source |
|---|---|---|
| `RMIN` | 0.0001 ETH | Floor: RAllPub(NMAX) < RMIN (Property 2) |
| `RMAX` | 0.0003 ETH | Ceiling: RMAX/RMIN = 3.0 < 1+e (Property 2) |
| `DEPOSIT` | 0.0003 ETH | = RMAX — one deposit covers one max payout |
| `NMAX` | 100 | Monotonicity domain: N ≤ 1/p (Property 1) |
| `TPUB` | 100 blocks | Agent commit window (~3.3 min on Base Sepolia) |
| `X_LOOKAHEAD` | 128 blocks | RANDAO lookahead + reorg safety |
| `MIN_COMMIT_LEAD` | 32 blocks | Validator must commit ≥ 32 blocks before futureBlock |
| `CHALLENGE_DURATION` | 7 days | Challenge window after submitBlock |

`TPUB` is owner-adjustable via `setTpub()` (testnet convenience; will become a constant
before mainnet). The constraint `epochLength > TPUB + 128 + 256` is enforced in `initGame`.

### Parameter derivation

**Skipping resistance (Property 2)**:
```
RAllPub(100) = 100 × (1/100) × (99/100)^99 × (RMAX − RMIN)
             ≈ 0.3697 × 0.0002 ETH ≈ 0.000074 ETH < RMIN (0.0001 ETH) ✓

RMAX / RMIN = 3.0 < 1 + e ≈ 3.718 ✓
```

**Monotonicity (Property 1):** holds for N ≤ 1/p = NMAX = 100 ✓

If NMAX ever changes, `P_THRESHOLD = type(uint256).max / NMAX` must change to match.

---

## Algorithm 3 — Reward Cases

`_settleEpoch` implements all five cases from Algorithm 3 of the paper:

| Case | Condition | rank1 earns | Validator earns |
|---|---|---|---|
| **1** | s1 ≥ s2 > RMIN | s1 − s2 | s2 |
| **1-tie** | s1 == s2 == RMAX | 0 | RMAX |
| **2** | rank2Hash == 0 (succinct) | s1 − RMIN | RMIN |
| **3** | >2 reports | architecturally prevented | — |
| **4** | s1 < s2 (wrong order) | s1 | 0 |
| **5** | s2 == RMIN | s1 | 0 |

Cases 4 and 5 redistribute the validator's withheld share to rank1 (rather than
absorbing it into the reserve), ensuring rank1 always earns their full score when
the validator misbehaves.

---

## Security Model — Three-Check Chain

`submitBlock` enforces three independent checks in sequence:

1. **Commitment match** — `keccak256(Sk) == skCommitments[epochId]`
   Proves Sk was locked on-chain *before* Qk existed.

2. **Authentic Qk** — `keccak256(rlpHeader) == blockhash(futureBlock)`
   Proves Qk came from unpredictable consensus RANDAO, not a chosen parameter.

3. **ECDSA signature** — `VRFVerifier.verify(Qk, Sk, sig, validator)`
   Proves Sk was cryptographically bound to this exact Qk by the validator's key.

All three must pass. Each alone is insufficient.

### Why future-block RANDAO

`block.prevrandao` in the same block as `submitBlock` is manipulable — a validator/
proposer can check the value, revert if unfavorable, and retry at gas cost only.
Future-block RANDAO cannot be manipulated because the relevant block is predetermined
at `commitSk` time.

---

## Deployment

### Prerequisites

```bash
# Install Foundry
curl -L https://foundry.paradigm.xyz | bash && foundryup

# Install dependencies (OpenZeppelin)
forge install
```

### Environment setup

```bash
cp .env.example .env
# Edit .env — set RPC_URL, ETHERSCAN_API_KEY, VALIDATOR_ADDRESS, START_BLOCK, EPOCH_LENGTH
# Pass PRIVATE_KEY from your terminal, never write it to .env:
export PRIVATE_KEY=your64hexcharsnox
```

### Deploy

```bash
forge script script/Deploy.s.sol \
  --rpc-url $RPC_URL \
  --broadcast \
  --verify \
  -vvvv
```

The deploy script outputs both contract addresses. Copy them into `.env`:

```
FRAUD_PROOF_ADDRESS=0x...
PRRR_ADDRESS=0x...
```

### Initialise

```bash
# Bind Prrr to the validator and FraudProof, set epoch parameters
cast send $PRRR_ADDRESS \
  "initGame(address,address,uint64,uint64)" \
  $VALIDATOR_ADDRESS $FRAUD_PROOF_ADDRESS $START_BLOCK $EPOCH_LENGTH \
  --rpc-url $RPC_URL --private-key $PRIVATE_KEY

# Bind FraudProof to Prrr (one-time, deployer-only)
cast send $FRAUD_PROOF_ADDRESS "setPrrr(address)" $PRRR_ADDRESS \
  --rpc-url $RPC_URL --private-key $PRIVATE_KEY
```

### Adjust TPUB (testnet)

```bash
# Set agent commit window to 300 blocks (~10 min)
cast send $PRRR_ADDRESS "setTpub(uint64)" 300 \
  --rpc-url $RPC_URL --private-key $PRIVATE_KEY
```

---

## Building and Testing

```bash
# Build
forge build

# All tests with verbosity
forge test -vvv

# Specific suites
forge test --match-test testSubmitBlock -vvv      # all 5 Algorithm 3 cases
forge test --match-test testFraud -vvv             # challenge + bounty
forge test --match-test testExtractRandao -vvv     # inline RLP parser
forge test --match-test testScore -vvv             # polarized score + Qk binding

# Coverage
forge coverage
```

### Test count

84 tests — all passing. Key coverage:

- `commitSk`: sentinel guard, MIN_COMMIT_LEAD enforcement, deadline
- `enter`: duplicate agent, duplicate hash, wrong deposit, phase guard
- `submitBlock`: each of the 3 security checks independently; all 5 Algorithm 3 cases
- `withdrawReward`: locked during CHALLENGE, blocked if fraudProven
- `reclaimDeposit`: window expiry, epoch-submitted guard
- `challenge`: hash ownership, exclusion check, score threshold, succinct case
- `withdrawRemainder`: cannot drain pending bounties via totalPendingBounty guard
- `extractRandao`: correct field [13] from minimal Cancun header, leading-zero byte handling
- `phaseOf(0)`: IDLE (uint64 underflow guard)

---

## Protocol Reserve

After each settled epoch:

```
reserve_delta = N × DEPOSIT − (rank1Reward + validatorReward)
protocolReserve += reserve_delta
```

`epochDeposits[epochId]` tracks `N × DEPOSIT` per epoch. The `ProtocolReserveIncreased`
event is emitted with the delta and running total after each settlement.

The owner can withdraw accrued reserve via `withdrawProtocolReserve(amount)`. Two guards:
- `amount ≤ protocolReserve`
- `address(this).balance − amount ≥ totalLockedRewards` (solvency: all pending agent
  rewards must remain covered at all times)

---

## Known Limitations

**ECDSA-VRF vs EC-VRF (RFC 9381):** This implementation uses ECDSA for the VRF proof,
not full RFC 9381. The temporal binding (commit before futureBlock) and Qk-in-score
together close the Sk-iteration attack; the remaining gap is bounded but not eliminated
cryptographically. Full EC-VRF would require ~500k gas for on-chain elliptic-curve scalar
multiplication. `VRFVerifier.verify()` is designed to accept a full EC-VRF proof without
changing any other contract — it is the v2 upgrade path.

**Why EC-VRF cannot be used directly:** RFC 9381 requires `Sk = GEN_VRF(Qk, privKey)` —
Qk must exist before Sk is derived. This protocol requires the opposite order (commit Sk
before Qk exists). The requirements are mutually exclusive when validator ≠ block proposer.

---

## References

- Chen, C., Ke, S., Deng, X., & Eyal, I. (2025). *Prrr: Personal Random Rewards for Blockchain Reporting.* arXiv:2511.12626.
- [RFC 9381 — Verifiable Random Functions](https://www.rfc-editor.org/rfc/rfc9381)
- [EIP-4399 — RANDAO as prevRandao](https://eips.ethereum.org/EIPS/eip-4399)
- [Foundry Book](https://book.getfoundry.sh/)
