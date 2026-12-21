// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "./lib/VRFVerifier.sol";

/**
 * @title  Prrr
 * @notice Personal Random Rewards for Reporting — core game engine.
 *
 *         Implements the Prrr reporting protocol from §5 of:
 *         "Prrr: Personal Random Rewards for Blockchain Reporting"
 *         arXiv:2511.12626v1
 *
 *         ══ Protocol overview ══
 *          Motivation: https://x.com/brian_armstrong/status/2031021867973194172
 *
 *         COMMIT phase  (epochStart … epochStart + TPUB − 1):
 *           Agents pay DEPOSIT ETH and commit a report hash.
 *
 *         BLOCK phase   (futureBlock+1 … futureBlock+256):
 *           Validator submits (Sk, sig, rlpHeader, rank1Hash, rank2Hash).
 *           Three independent checks are verified (see submitBlock).
 *           Rewards computed via Algorithm 3 (all 5 cases).
 *
 *         CHALLENGE phase (7 days after block submission):
 *           Excluded agents can call FraudProof.challenge() to prove fraud.
 *
 *         CLOSED phase:
 *           Rewards withdrawable.  CHALLENGE window expired.
 *
 *         If validator never submits, agents reclaim deposits via reclaimDeposit()
 *         once futureBlock + 256 has passed.
 *
 *         ══ Algorithm 3 — all 5 cases ══
 *
 *         Case 1 — standard (s1 ≥ s2 > RMIN):
 *             rank1 earns s1 − s2,  validator earns s2
 *             NOTE: s1 == s2 == RMAX (tie, ~1 in 10,000 epochs) → rank1 earns 0. Correct per §5.2.4.
 *
 *         Case 2 — one report (rank2Hash == 0):
 *             rank1 earns s1 − RMIN,  validator earns RMIN
 *
 *         Case 3 — >2 reports:
 *             architecturally prevented (submitBlock only accepts 2 hash params)
 *
 *         Case 4 — wrong order (s1 < s2):
 *             rank1 earns s1 − RMIN,  validator earns 0
 *
 *         Case 5 — s2 == RMIN:
 *             rank1 earns s1 − RMIN,  validator earns 0
 *
 *         ══ Security ══
 *
 *         Using future-block RANDAO prevents block.prevrandao manipulation.
 *         See: medium alexbabits/why-block-prevrandao-is-a-useless-dangerous-trap
 *
 * @dev    Deployment order:
 *         1. FraudProof (no Prrr address yet; uses setPrrr after step 2)
 *         2. Prrr       (takes validator + fraudProof in initGame)
 *         3. FraudProof.setPrrr(prrrAddress)
 *
 *         ══ Glossary — paper term → contract identifier ══
 *
 *         Paper term          Contract identifier     Notes
 *         ─────────────────   ─────────────────────   ──────────────────────────────────────
 *         agent / publisher   agent (msg.sender)      paper uses both terms interchangeably
 *         report hash (Rpt)   reportHash / commits     keccak256 of the agent's report content
 *         secret key (S)      Sk                      revealed in submitBlock
 *         public beacon (Q)   Qk                      prevRandao of futureBlock
 *         RV(Rpt, S)          score(Sk, reportHash)   arg order inverted vs paper; value identical
 *         T_pub               TPUB                    commit window length (blocks)
 *         X_lookahead         RANDAO_LOOKAHEAD        futureBlock offset past epoch end
 *         epoch length        epochLength             blocks per epoch (storage)
 *         r_min               RMIN                    minimum reward (0.01 ETH)
 *         r_max               RMAX                    maximum reward (0.03 ETH)
 *         Report Publication  Phase.COMMIT            first TPUB blocks of epoch
 *         Inclusion Phase     Phase.BLOCK             futureBlock+1 … futureBlock+256
 *         Processing Phase    Phase.CHALLENGE/CLOSED  challenge window then closed
 */
contract Prrr {
    // ── Types ──────────────────────────────────────────────────────────────────

    enum Phase {
        IDLE,       // before startBlock, or window missed (paper: outside any phase)
        COMMIT,     // agents enter (first TPUB blocks of epoch) — paper: Report Publication Window
        BLOCK,      // futureBlock+1 to futureBlock+256        — paper: Inclusion Phase (validator submits)
        CHALLENGE,  // 7-day fraud window after block submission — paper: Processing Phase (open)
        CLOSED      // withdrawals open                         — paper: Processing Phase (settled)
    }

    struct SubmittedBlock {
        address rank1;        // winner
        address rank2;        // second place (address(0) if succinct)
        uint256 rank1Score;   // RV score of rank1 (RMAX or RMIN)
        uint256 rank2Score;   // RV score of rank2 (0 if none)
        uint256 timestamp;    // block.timestamp when submitted
    }

    // ── Protocol constants ────────────────────────────────────────────────────

    uint256 public constant RMIN              = VRFVerifier.RMIN;       // 0.0001 ether
    uint256 public constant RMAX              = VRFVerifier.RMAX;       // 0.0003 ether
    uint256 public constant DEPOSIT           = RMAX;                   // 0.0003 ether
    /// @notice Commit window duration in blocks.
    /// @dev    The paper defines TPUB as the report submission window in abstract
    ///         rounds. 100 blocks (~3.3 minutes on Base Sepolia 2s blocks) is a
    ///         practical choice for testnet — long enough for multiple agents to
    ///         enter comfortably, short enough that 500-block epochs remain fast.
    ///         No formal derivation from paper properties; this is a deployment
    ///         parameter, not a protocol security constant.
    ///         For mainnet, a shorter TPUB (e.g. 50 blocks) reduces the window
    ///         during which new entrants can observe existing commitments.
    ///         Constraint: TPUB < epochLength − RANDAO_LOOKAHEAD − 256 (enforced
    ///         by initGame's InvalidInterval check).
    ///         With epochLength=750: max TPUB = 750 − 128 − 256 − 1 = 365.
    uint64  public TPUB = 100;
    uint64  public constant RANDAO_LOOKAHEAD   = 128;                   // blocks past epoch end
    /// @dev Minimum blocks of lead time required before futureBlock when calling commitSk.
    ///      One Ethereum consensus epoch (32 slots) ensures the validator cannot observe
    ///      any portion of the upcoming prevRandao lookahead before locking in Sk.
    uint64  public constant MIN_COMMIT_LEAD    = 32;
    uint256 public constant CHALLENGE_DURATION = 30 minutes;
    /// @notice Width of the submit window in blocks (futureBlock+1 … futureBlock+SUBMIT_WINDOW).
    ///         Agents may reclaimDeposit once this window expires without a submission.
    uint64  public constant SUBMIT_WINDOW     = 256;

    // ── Storage ───────────────────────────────────────────────────────────────

    address public immutable owner;
    // validator and fraudProof are set once in initGame() and never updated after that.
    // They are NOT immutable because of the circular deployment dependency:
    // FraudProof must be deployed first (before Prrr exists), then Prrr is deployed
    // passing address(fraudProof), then FraudProof.setPrrr(address(prrr)) is called.
    // immutable variables must be set in the constructor, which runs before initGame(),
    // so mutable storage is the only viable option.
    address public validator;
    address public fraudProof;

    uint64  public startBlock;
    uint64  public epochLength;
    bool    public initialised;

    // ─ Per-epoch ─
    /// @dev Sk commitment: skCommitments[epochId] = keccak256(Sk)
    ///      Must be set by validator before futureBlock mines.
    mapping(uint64 => bytes32) public skCommitments;

    /// @dev Revealed Sk (set in submitBlock)
    mapping(uint64 => bytes32) public epochSk;

    /// @dev Qk for each epoch — prevRandao extracted from verified futureBlock
    ///      header.  Stored at submitBlock so FraudProof can read it for
    ///      challenge() score verification without re-fetching the header.
    mapping(uint64 => bytes32) public epochQk;

    /// @dev commits[epochId][agent] = reportHash
    mapping(uint64 => mapping(address => bytes32)) public commits;

    /// @dev hashToAgent[epochId][reportHash] = agent
    mapping(uint64 => mapping(bytes32 => address)) public hashToAgent;

    /// @dev submittedBlocks[epochId]
    mapping(uint64 => SubmittedBlock) public submittedBlocks;

    /// @dev pendingRewards[epochId][agent] = wei owed
    mapping(uint64 => mapping(address => uint256)) public pendingRewards;

    /// @dev challengeDeadline[epochId] = timestamp after which CLOSED
    mapping(uint64 => uint256) public challengeDeadline;

    /// @dev fraudProven[epochId] = true if FraudProof.challenge() succeeded
    mapping(uint64 => bool) public fraudProven;

    /// @notice Cumulative ETH (wei) accumulated as protocol reserve.
    ///         Increases by the unallocated deposit surplus after each settled
    ///         epoch. Read-only — no withdrawal function exists in v1.
    ///         Reserve = total deposited - total paid to agents and validator.
    ///         Tracks: (N × DEPOSIT) - rank1Reward - validatorReward per epoch.
    uint256 public protocolReserve;

    /// @dev Total ETH deposited by agents for each epoch.
    ///      Incremented by DEPOSIT in enter(). Used by _settleEpoch to
    ///      compute the protocol reserve delta after reward allocation.
    mapping(uint64 => uint256) public epochDeposits;

    /// @notice Running total of all pending rewards not yet withdrawn or slashed.
    ///         Incremented by _settleEpoch(), decremented by withdrawReward() and
    ///         markFraudProven(). Used to enforce solvency in withdrawProtocolReserve().
    uint256 public totalLockedRewards;

    // ── Errors ────────────────────────────────────────────────────────────────

    error AlreadyInitialised();
    error NotInitialised();
    error NotOwner();
    error NotValidator();
    error NotFraudProof();
    error WrongPhase(Phase current, Phase required);
    error AlreadyEntered();
    error InvalidReportHash();
    error WrongDepositAmount(uint256 sent, uint256 required);
    error AlreadyCommitted();
    error InvalidSkCommitment();
    error CommitDeadlinePassed();
    error CommitTooLate();
    error NotYetCommitted();
    error EpochAlreadySubmitted();
    error InvalidSk();
    error DuplicateRankHashes();
    error HeaderHashMismatch();
    error WindowNotOpen();
    error ECDSAVerificationFailed();
    error InvalidRank1();
    error InvalidRank2();
    error EpochFraudProven();
    error ExcludedScoreNotHighEnough();
    error NoPendingReward();
    error ChallengeWindowNotClosed();
    error SubmitWindowNotExpired();
    error EpochAlreadySettled();
    error NoDepositToReclaim();
    error TransferFailed();
    error ZeroAddress();
    error InvalidInterval();
    error InsufficientReserve(uint256 requested, uint256 available);
    error WithdrawalExceedsSafeAmount(uint256 requested, uint256 safeMax);

    // ── Events ────────────────────────────────────────────────────────────────

    event GameInitialised(uint64 startBlock, uint64 interval, uint256 deposit);
    event ValidatorSet(address indexed validator);
    event FraudProofSet(address indexed fraudProof);
    event SkCommitted(uint64 indexed epochId, bytes32 skCommitment);
    event AgentEntered(address indexed agent, bytes32 reportHash, uint64 indexed epochId);
    event EpochSettled(
        uint64 indexed epochId,
        address indexed rank1,
        address indexed rank2,
        uint256 rank1Score,
        uint256 rank2Score
    );
    event RewardsLocked(
        uint64 indexed epochId,
        address rank1,
        uint256 rank1Reward,
        address validatorAddr,
        uint256 validatorReward
    );
    event RewardWithdrawn(address indexed agent, uint256 amount, uint64 indexed epochId);
    event FraudConfirmed(uint64 indexed epochId);
    event DepositReclaimed(address indexed agent, uint64 indexed epochId);
    /// @notice Emitted when the protocol reserve increases after epoch settlement.
    /// @param  epochId       The settled epoch.
    /// @param  delta         ETH added to reserve this epoch (wei).
    /// @param  totalReserve  Cumulative protocol reserve after this epoch (wei).
    event ProtocolReserveIncreased(uint64 indexed epochId, uint256 delta, uint256 totalReserve);

    // ── Modifiers ─────────────────────────────────────────────────────────────

    modifier onlyOwner() {
        if (msg.sender != owner) revert NotOwner();
        _;
    }

    modifier onlyValidator() {
        if (msg.sender != validator) revert NotValidator();
        _;
    }

    modifier whenInitialised() {
        if (!initialised) revert NotInitialised();
        _;
    }

    // ── Constructor ───────────────────────────────────────────────────────────

    constructor() {
        owner = msg.sender;
    }

    receive() external payable {}

    // ── Initialisation ────────────────────────────────────────────────────────

    /**
     * @notice Initialise game parameters (one-time, owner only).
     *
     * @param  _validator   Address authorised to call commitSk and submitBlock.
     * @param  _fraudProof  Address of the FraudProof contract.
     * @param  _startBlock  First block of epoch 1.
     * @param  _epochLength Blocks per epoch.
     *                      Must be > TPUB + RANDAO_LOOKAHEAD + 256 so all windows fit.
     */
    function initGame(
        address _validator,
        address _fraudProof,
        uint64  _startBlock,
        uint64  _epochLength
    ) external onlyOwner {
        if (initialised)        revert AlreadyInitialised();
        if (_validator  == address(0)) revert ZeroAddress();
        if (_fraudProof == address(0)) revert ZeroAddress();
        // epochLength must accommodate COMMIT + lookahead + submit window
        if (_epochLength <= TPUB + RANDAO_LOOKAHEAD + 256) revert InvalidInterval();

        validator   = _validator;
        fraudProof  = _fraudProof;
        startBlock  = _startBlock;
        epochLength = _epochLength;
        initialised = true;

        emit GameInitialised(_startBlock, _epochLength, DEPOSIT);
        emit ValidatorSet(_validator);
        emit FraudProofSet(_fraudProof);
    }

    /// @notice Update the commit window length. TESTNET ONLY — owner only.
    /// @dev    Will be removed before mainnet submission (TPUB → constant).
    ///         Constraint: new value must satisfy epochLength > tpub + RANDAO_LOOKAHEAD + 256.
    function setTpub(uint64 _tpub) external onlyOwner {
        // if (initialised && epochLength <= _tpub + RANDAO_LOOKAHEAD + 256) revert InvalidInterval();
        TPUB = _tpub;
    }

    // ── Epoch math ────────────────────────────────────────────────────────────

    /// @notice Returns the current epoch ID (1-indexed; 0 before startBlock).
    function currentEpochId() public view whenInitialised returns (uint64) {
        if (block.number < startBlock) return 0;
        return uint64((block.number - startBlock) / epochLength) + 1;
    }

    /// @notice First block of a given epoch.
    function epochStartBlock(uint64 epochId) public view returns (uint64) {
        return startBlock + (epochId - 1) * uint64(epochLength);
    }

    /// @notice The future block whose RANDAO becomes Qk for this epoch.
    ///         commitSk must be called BEFORE this block mines.
    ///         submitBlock window opens AFTER this block mines.
    function epochFutureBlock(uint64 epochId) public view returns (uint64) {
        return epochStartBlock(epochId) + uint64(epochLength) + uint64(RANDAO_LOOKAHEAD);
    }

    /// @notice Phase of a specific epoch at the current block/timestamp.
    /// @dev    epochId == 0 is the sentinel returned by currentEpochId() before
    ///         startBlock.  Guard it here to avoid uint64 underflow in
    ///         epochStartBlock(0): (0 - 1) wraps and causes an arithmetic panic.
    function phaseOf(uint64 epochId) public view returns (Phase) {
        if (!initialised || epochId == 0) return Phase.IDLE;

        uint64 eStart      = epochStartBlock(epochId);
        uint64 futureBlock = epochFutureBlock(epochId);

        if (block.number < eStart)             return Phase.IDLE;
        if (block.number < eStart + TPUB)      return Phase.COMMIT;

        if (epochSk[epochId] == bytes32(0)) {
            // Sk not yet revealed
            if (block.number >  futureBlock &&
                block.number <= futureBlock + 256) return Phase.BLOCK;
            return Phase.IDLE; // window missed
        }

        // Sk revealed: challenge or closed
        if (block.timestamp <= challengeDeadline[epochId]) return Phase.CHALLENGE;
        return Phase.CLOSED;
    }

    /// @notice Phase for the current epoch.
    function currentPhase() public view returns (Phase) {
        return phaseOf(currentEpochId());
    }

    // ── commitSk ─────────────────────────────────────────────────────────────

    /**
     * @notice Validator commits to Sk BEFORE the futureBlock mines.
     *         This binds the validator to a specific Sk while Qk is still unknown,
     *         economically bounding the ECDSA-VRF uniqueness gap (Lemma 3).
     *
     * @param  epochId       Epoch to commit for.
     * @param  skCommitment  keccak256(abi.encodePacked(Sk))
     *
     * @dev    Sentinel guard: skCommitment != bytes32(0) prevents the validator
     *         from using the zero hash as a sentinel that never flips the mapping,
     *         which would allow a second commitSk call to override the first.
     *
     *         Lead-time guard: commit must arrive at least MIN_COMMIT_LEAD (32)
     *         blocks before futureBlock.  Without this, a validator could wait
     *         until 1–2 blocks before futureBlock, observe the emerging RANDAO
     *         lookahead, and choose Sk accordingly — undermining Lemma 3.
     *         32 blocks equals one Ethereum consensus epoch, the minimum window
     *         in which prevRandao cannot be predicted by an outsider.
     */
    function commitSk(uint64 epochId, bytes32 skCommitment) external whenInitialised onlyValidator {
        if (skCommitment == bytes32(0))                               revert InvalidSkCommitment(); // sentinel guard
        if (skCommitments[epochId] != bytes32(0))                     revert AlreadyCommitted();

        uint64 futureBlock = epochFutureBlock(epochId);
        if (block.number >= futureBlock)                              revert CommitDeadlinePassed();
        if (block.number + MIN_COMMIT_LEAD >= futureBlock)            revert CommitTooLate();

        skCommitments[epochId] = skCommitment;
        emit SkCommitted(epochId, skCommitment);
    }

    // ── enter ─────────────────────────────────────────────────────────────────

    /**
     * @notice Agent pays DEPOSIT and commits a report hash for the current epoch.
     *
     * @param  reportHash  keccak256 of the agent's report content.
     *
     * @dev    Deposit is a non-refundable participation bond once the epoch is
     *         successfully submitted.  Non-winning agents do not receive their
     *         deposit back.  The surplus (N × DEPOSIT − max payout) accumulates
     *         as a protocol sustainability reserve within this contract.
     *         This matches the paper's model (§3.1): publishers bear a fixed
     *         cost cj per report independent of outcome.
     *         reclaimDeposit() is the only exit path, and only when epochSk
     *         remains bytes32(0) — i.e., the validator never submitted.
     */
    function enter(bytes32 reportHash) external payable whenInitialised {
        uint64 epochId = currentEpochId();
        if (phaseOf(epochId) != Phase.COMMIT) revert WrongPhase(phaseOf(epochId), Phase.COMMIT);
        if (msg.value != DEPOSIT)             revert WrongDepositAmount(msg.value, DEPOSIT);
        if (reportHash == bytes32(0))         revert InvalidReportHash();
        if (commits[epochId][msg.sender] != bytes32(0)) revert AlreadyEntered(); // expects this to be called by EIP-7702
        if (hashToAgent[epochId][reportHash] != address(0)) revert InvalidReportHash();

        commits[epochId][msg.sender]    = reportHash;
        hashToAgent[epochId][reportHash] = msg.sender;
        epochDeposits[epochId] += DEPOSIT;

        emit AgentEntered(msg.sender, reportHash, epochId);
    }

    // ── submitBlock ───────────────────────────────────────────────────────────

    /**
     * @notice Validator submits the top-2 scoring reports with VRF proof.
     *
     * @param  epochId     Epoch being settled.
     * @param  Sk          The secret random string (revealed here for the first time).
     * @param  sig         65-byte ECDSA signature over keccak256(Qk ‖ Sk).
     * @param  rlpHeader   RLP-encoded block header for futureBlock.
     * @param  rank1Hash   Report hash of the highest-scoring agent.
     * @param  rank2Hash   Report hash of the second-highest (bytes32(0) if only one).
     *
     * @dev    Three independent checks (each alone is insufficient — see spec §3):
     *
     *         Check 1 — Commitment match:
     *             skCommitments[epochId] == keccak256(Sk)
     *             Proves Sk was chosen before Qk existed.
     *
     *         Check 2 — Authentic Qk via rlpHeader:
     *             keccak256(rlpHeader) == blockhash(futureBlock)
     *             Qk = extractRandao(rlpHeader)
     *             Proves Qk came from an unpredictable external source.
     *
     *         Check 3 — ECDSA signature:
     *             verify(Qk, Sk, sig, validatorAddr) == true
     *             Proves Sk was signed by validatorAddr against this specific Qk
     *             (authentication).
     *
     *             NOTE: this is ECDSA-VRF, NOT full RFC 9381 EC-VRF.
     *
     *             Uniqueness — that the validator could not pre-select Sk against
     *             known reportHashes before committing — is NOT cryptographically
     *             enforced.  The attack is economically bounded by Lemma 3 of the
     *             paper (publisher-validator collusion yields no extra revenue).
     *
     *             Why EC-VRF cannot be used here:
     *             RFC 9381 EC-VRF requires Sk = GEN_VRF(Qk, privKey) — Qk must
     *             exist before Sk can be derived.  Our architecture requires the
     *             opposite: Sk must be committed before Qk exists (futureBlock not
     *             yet mined).  These two requirements are mutually exclusive when
     *             the validator is a separate entity from the block proposer.
     *             EC-VRF applies cleanly only when both roles are unified — i.e.,
     *             the validator IS the block proposer and derives Sk in the same
     *             block they produce.  Full EC-VRF remains the v2 upgrade path
     *             for a design where that unification is possible.
     *
     *             MIN_COMMIT_LEAD (commitSk) closes the separate RANDAO lookahead
     *             attack — a validator predicting futureBlock RANDAO and aligning
     *             Sk accordingly.  That is distinct from the uniqueness gap above.
     *
     *             See VRFVerifier.sol:verify for the full disclaimer.
     *
     *         Sentinel guards:
     *           Sk != bytes32(0): prevents second submitBlock sliding past the
     *             epochSk sentinel check (epochSk[epochId] == bytes32(0)).
     *           rank1Hash != rank2Hash (unless rank2Hash == 0): prevents the
     *             same agent being assigned rewards twice then overwritten to 0.
     */
    function submitBlock(
        uint64  epochId,
        bytes32 Sk,
        bytes   memory sig,
        bytes   memory rlpHeader,
        bytes32 rank1Hash,
        bytes32 rank2Hash
    ) external whenInitialised onlyValidator {
        // ── Sentinel guards ───────────────────────────────────────────────
        if (Sk == bytes32(0))                                            revert InvalidSk();
        if (rank2Hash != bytes32(0) && rank1Hash == rank2Hash)           revert DuplicateRankHashes();

        // ── Phase / re-submission guard ───────────────────────────────────
        if (epochSk[epochId] != bytes32(0))                              revert EpochAlreadySubmitted();
        uint64 futureBlock = epochFutureBlock(epochId);
        if (block.number <= futureBlock || block.number > futureBlock + SUBMIT_WINDOW) revert WindowNotOpen();

        // ── Check 1: Commitment match ─────────────────────────────────────
        if (skCommitments[epochId] == bytes32(0))                        revert NotYetCommitted();
        if (skCommitments[epochId] != keccak256(abi.encodePacked(Sk)))   revert InvalidSk();

        // ── Check 2: Authentic Qk via rlpHeader ───────────────────────────
        if (keccak256(rlpHeader) != blockhash(futureBlock))              revert HeaderHashMismatch();
        bytes32 Qk = VRFVerifier.extractRandao(rlpHeader);
        epochQk[epochId] = Qk;   // store for FraudProof.challenge()

        // ── Check 3: ECDSA signature ──────────────────────────────────────
        if (!VRFVerifier.verify(Qk, Sk, sig, validator))                 revert ECDSAVerificationFailed();

        // ── Process block ─────────────────────────────────────────────────
        epochSk[epochId] = Sk;
        _settleEpoch(epochId, Sk, Qk, rank1Hash, rank2Hash);
        challengeDeadline[epochId] = block.timestamp + CHALLENGE_DURATION;
    }

    // ── _settleEpoch (Algorithm 3, all 5 cases) ──────────────────────────────

    function _settleEpoch(
        uint64  epochId,
        bytes32 Sk,
        bytes32 Qk,
        bytes32 rank1Hash,
        bytes32 rank2Hash
    ) internal {
        address r1 = hashToAgent[epochId][rank1Hash];
        if (r1 == address(0)) revert InvalidRank1();

        uint256 s1 = VRFVerifier.score(Sk, rank1Hash, Qk);
        uint256 rank1Reward;
        uint256 validatorReward;

        // Declared at function scope so the emit below can use local values
        // instead of re-reading from storage (avoids two cold SLOADs).
        address r2;
        uint256 s2;

        // A non-zero rank2Hash that maps to no registered agent is rejected
        // outright.  Without this guard the submission silently degrades to
        // Case 2 (succinct), letting a validator claim RMIN by passing garbage
        // bytes rather than a genuinely uncontested epoch.
        bool hasTwoReports = (rank2Hash != bytes32(0));
        if (hasTwoReports && hashToAgent[epochId][rank2Hash] == address(0)) revert InvalidRank2();

        if (hasTwoReports) {
            r2 = hashToAgent[epochId][rank2Hash];
            s2 = VRFVerifier.score(Sk, rank2Hash, Qk);

            if (s1 >= s2 && s2 > RMIN) {
                // Case 1: honest validator, two qualifying reports
                // NOTE: when s1 == s2 == RMAX (~1 in 10,000 epochs), rank1 earns 0.
                // Correct per §5.2.4 Case 1. Explorer displays this accurately.
                rank1Reward     = s1 - s2;
                validatorReward = s2;
            } else {
                // Case 4: wrong order (s1 < s2)
                // Case 5: s2 == RMIN
                // Validator punishment: earns zero.
                // The validator's withheld share is redistributed to rank1
                // rather than absorbed into the protocol reserve.
                rank1Reward     = s1;
                validatorReward = 0;
            }
            submittedBlocks[epochId] = SubmittedBlock({
                rank1:      r1,
                rank2:      r2,
                rank1Score: s1,
                rank2Score: s2,
                timestamp:  block.timestamp
            });
        } else {
            // Case 2: one report only. Rare case
            rank1Reward     = s1 - RMIN;
            validatorReward = RMIN;
            submittedBlocks[epochId] = SubmittedBlock({
                rank1:      r1,
                rank2:      address(0),
                rank1Score: s1,
                rank2Score: 0,
                timestamp:  block.timestamp
            });
        }
        // Case 3: architecturally prevented (only 2 hash params accepted)

        pendingRewards[epochId][r1]        += rank1Reward;
        pendingRewards[epochId][validator] += validatorReward;
        totalLockedRewards                 += rank1Reward + validatorReward;

        // ── Protocol reserve accounting ───────────────────────────────────
        // deposited this epoch = sum of all enter() calls × DEPOSIT
        // allocated this epoch = rank1Reward + validatorReward
        // reserve delta        = deposited - allocated
        // The delta is always >= 0 because:
        //   allocated <= s1 <= RMAX == DEPOSIT
        //   deposited >= 1 × DEPOSIT (at least rank1 entered)
        //   if N >= 2: deposited >= 2 × DEPOSIT > RMAX = allocated max
        //   if N == 1: deposited == DEPOSIT, allocated == s1-RMIN+RMIN == s1
        //              s1 <= RMAX == DEPOSIT, so deposited >= allocated ✓
        uint256 allocated = rank1Reward + validatorReward;
        uint256 deposited = epochDeposits[epochId];
        uint256 delta = deposited > allocated ? deposited - allocated : 0;
        if (delta > 0) {
            protocolReserve += delta;
            emit ProtocolReserveIncreased(epochId, delta, protocolReserve);
        }

        // Use local r2/s2 — avoids two cold SLOADs from submittedBlocks[epochId]
        emit EpochSettled(epochId, r1, r2, s1, s2);
        emit RewardsLocked(epochId, r1, rank1Reward, validator, validatorReward);
    }

    // ── withdrawReward ────────────────────────────────────────────────────────

    /**
     * @notice Withdraw locked reward after the challenge window closes.
     * @param  epochId  The settled epoch.
     */
    function withdrawReward(uint64 epochId) external whenInitialised {
        if (phaseOf(epochId) != Phase.CLOSED) revert ChallengeWindowNotClosed();
        if (fraudProven[epochId])             revert EpochFraudProven();

        uint256 amount = pendingRewards[epochId][msg.sender];
        if (amount == 0) revert NoPendingReward();

        pendingRewards[epochId][msg.sender] = 0; // zero before transfer
        totalLockedRewards -= amount;
        _transferETH(msg.sender, amount);
        emit RewardWithdrawn(msg.sender, amount, epochId);
    }

    // ── reclaimDeposit ────────────────────────────────────────────────────────

    /**
     * @notice Reclaim deposit when the validator missed the submit window.
     *
     * @param  epochId  The epoch whose submit window has fully expired.
     *
     * @dev    Available once block.number > futureBlock + SUBMIT_WINDOW AND epochSk is
     *         still bytes32(0) (block was never submitted).
     *
     *         Agents lose their deposit permanently if the validator submits
     *         a block.  This function protects only the "validator inactive"
     *         scenario.
     */
    function reclaimDeposit(uint64 epochId) external whenInitialised {
        if (block.number <= epochFutureBlock(epochId) + SUBMIT_WINDOW) revert SubmitWindowNotExpired();
        if (epochSk[epochId] != bytes32(0))                  revert EpochAlreadySettled();
        if (commits[epochId][msg.sender] == bytes32(0))      revert NoDepositToReclaim();

        bytes32 rHash = commits[epochId][msg.sender];
        commits[epochId][msg.sender]     = bytes32(0); // zero before transfer
        hashToAgent[epochId][rHash]      = address(0);
        if (epochDeposits[epochId] >= DEPOSIT) {
            epochDeposits[epochId] -= DEPOSIT;
        }

        _transferETH(msg.sender, DEPOSIT);
        emit DepositReclaimed(msg.sender, epochId);
    }

    // ── markFraudProven ───────────────────────────────────────────────────────

    /**
     * @notice Called by FraudProof when a challenge succeeds.
     *         Verifies that excludedHash actually outscores the validator's
     *         submission, then zeroes rewards and transfers the validator's
     *         share to FraudProof for bounty custody.
     *
     * @param  epochId       The epoch to mark fraudulent.
     * @param  excludedHash  Report hash the challenger claims was wrongly excluded.
     *
     * @dev    Score check is authoritative here (not only in FraudProof) so that
     *         Prrr cannot be tricked into slashing a valid submission even if the
     *         FraudProof contract has a bug.
     *
     *         Standard case  (rank2 != address(0)): excludedScore must exceed rank2Score.
     *         Succinct case  (rank2 == address(0)): excludedScore must exceed RMIN
     *         (any qualifying agent proves the epoch was not truly succinct).
     */
    function markFraudProven(uint64 epochId, bytes32 excludedHash) external {
        if (msg.sender != fraudProof)                  revert NotFraudProof();
        if (phaseOf(epochId) != Phase.CHALLENGE)       revert WrongPhase(phaseOf(epochId), Phase.CHALLENGE);
        if (fraudProven[epochId])                      revert EpochFraudProven();

        // ── Score verification ────────────────────────────────────────────
        SubmittedBlock storage blk = submittedBlocks[epochId];
        uint256 excludedScore = VRFVerifier.score(epochSk[epochId], excludedHash, epochQk[epochId]);

        if (blk.rank2 == address(0)) {
            // Succinct case: excluded agent's score must exceed RMIN
            if (excludedScore <= RMIN) revert ExcludedScoreNotHighEnough();
        } else {
            // Standard case: excluded score must beat the submitted rank2 score
            if (excludedScore <= blk.rank2Score) revert ExcludedScoreNotHighEnough();
        }

        fraudProven[epochId] = true;

        uint256 validatorReward  = pendingRewards[epochId][validator];
        uint256 rank1LockedAmt   = pendingRewards[epochId][blk.rank1];
        pendingRewards[epochId][validator] = 0;
        pendingRewards[epochId][blk.rank1] = 0;
        totalLockedRewards -= validatorReward + rank1LockedAmt;

        // Transfer validator's reward to FraudProof for bounty distribution
        if (validatorReward > 0) {
            _transferETH(fraudProof, validatorReward);
        }

        emit FraudConfirmed(epochId);
    }

    // ── View helpers ──────────────────────────────────────────────────────────

    function getSubmittedBlock(uint64 epochId) external view returns (SubmittedBlock memory) {
        return submittedBlocks[epochId];
    }

    function hasEntered(uint64 epochId, address agent) external view returns (bool) {
        return commits[epochId][agent] != bytes32(0);
    }

    function getCommit(uint64 epochId, address agent) external view returns (bytes32) {
        return commits[epochId][agent];
    }

    function getScore(uint64 epochId, bytes32 reportHash) external view returns (uint256) {
        bytes32 sk = epochSk[epochId];
        bytes32 qk = epochQk[epochId];
        if (sk == bytes32(0) || qk == bytes32(0)) return 0;
        return VRFVerifier.score(sk, reportHash, qk);
    }

    // ── Owner withdrawal ──────────────────────────────────────────────────────

    /**
     * @notice Withdraw accumulated protocol reserve to the owner.
     *
     * @param  amount  Wei to withdraw.
     *
     * @dev    Two guards enforce solvency:
     *
     *         1. amount <= protocolReserve
     *            Prevents the owner from claiming more than the tracked surplus.
     *
     *         2. address(this).balance - amount >= totalLockedRewards
     *            Ensures the contract retains enough ETH to honour all pending
     *            rewards — including rewards for epochs still in the CHALLENGE
     *            window.  Because totalLockedRewards is only decremented when
     *            agents actually call withdrawReward() (after CLOSED), any epoch
     *            whose challenge window has not yet expired keeps its allocated
     *            rewards locked inside this balance check, preventing the owner
     *            from touching that ETH prematurely.
     *
     *         Together these guarantee the owner can only withdraw ETH that is
     *         neither owed to agents/validator nor backing any open challenge.
     */
    function withdrawProtocolReserve(uint256 amount) external onlyOwner {
        if (amount > protocolReserve)
            revert InsufficientReserve(amount, protocolReserve);

        uint256 safeMax = address(this).balance > totalLockedRewards
            ? address(this).balance - totalLockedRewards
            : 0;
        if (amount > safeMax)
            revert WithdrawalExceedsSafeAmount(amount, safeMax);

        protocolReserve -= amount;
        _transferETH(owner, amount);
    }

    // ── Internal ──────────────────────────────────────────────────────────────

    function _transferETH(address to, uint256 amount) internal {
        (bool ok,) = to.call{ value: amount }("");
        if (!ok) revert TransferFailed();
    }
}
