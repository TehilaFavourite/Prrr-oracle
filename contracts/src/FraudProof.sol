// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "./Prrr.sol";
import "./lib/VRFVerifier.sol";

/**
 * @title  FraudProof
 * @notice Enforcement contract for the Prrr protocol.
 *
 *         An excluded agent calls `challenge()` to prove the validator submitted
 *         an incorrect rank-2 (or omitted a qualifying agent in the succinct case).
 *
 *         If fraud is proven:
 *         1. Prrr.markFraudProven(epochId) is called, which:
 *            - Zeroes rank1 and validator pending rewards
 *            - Transfers the validator's reward share to this contract
 *         2. 50% of the received ETH is allocated as bounty to the challenger
 *         3. The remaining 50% is held for the deployer to withdraw
 *
 * @dev    Deployment order:
 *         1. Deploy FraudProof (no Prrr address yet)
 *         2. Deploy Prrr, passing address(this) as fraudProof
 *         3. Call FraudProof.setPrrr(prrrAddress) — one-time, deployer only
 */
contract FraudProof {
    Prrr    public prrr;
    address public immutable deployer;
    bool    private prrrSet;

    mapping(address => uint256) public pendingBounty;

    /// @dev Total ETH owed to challengers who have not yet called withdrawBounty().
    ///      withdrawRemainder() must not touch this portion of the contract balance.
    uint256 public totalPendingBounty;

    // ── Errors ────────────────────────────────────────────────────────────────

    error ZeroAddress();
    error AlreadySet();
    error NotDeployer();
    error PrrrNotSet();
    error NotChallengePhase();
    error AlreadyFraudProven();
    error HashNotYours();
    error NotExcluded();
    error ScoreTooLow();
    error NoBounty();
    error TransferFailed();

    // ── Events ────────────────────────────────────────────────────────────────

    event PrrrAddressSet(address indexed prrr);
    event FraudChallenged(
        uint64 indexed epochId,
        address indexed challenger,
        bytes32 excludedHash,
        uint256 excludedScore,
        uint256 rank2Score
    );
    event BountyWithdrawn(address indexed challenger, uint256 amount);

    // ── Constructor ───────────────────────────────────────────────────────────

    constructor() {
        deployer = msg.sender;
    }

    receive() external payable {}

    // ── One-time Prrr binding ─────────────────────────────────────────────────

    /**
     * @notice Set the Prrr contract address after deployment.
     *         One-time only, callable by deployer.
     */
    function setPrrr(address payable _prrr) external {
        if (msg.sender != deployer) revert NotDeployer();
        if (prrrSet)                revert AlreadySet();
        if (_prrr == address(0))    revert ZeroAddress();
        prrr    = Prrr(_prrr);
        prrrSet = true;
        emit PrrrAddressSet(_prrr);
    }

    // ── Challenge ─────────────────────────────────────────────────────────────

    /**
     * @notice Prove fraud and claim a bounty.
     *
     * @param  epochId       Epoch in which fraud occurred.
     * @param  excludedHash  Report hash the caller committed but was excluded from ranking.
     *
     * @dev    Caller must be the agent who committed excludedHash in epochId and
     *         must NOT be rank1 or rank2.
     *
     *         Standard case: excluded score must beat rank2 score.
     *         Succinct case (rank2 == address(0)): excluded score must exceed RMIN.
     *
     *         On success: 50% of the validator's slashed reward goes to the bounty
     *         mapping for the challenger; 50% stays for the deployer.
     */
    function challenge(uint64 epochId, bytes32 excludedHash) external {
        if (!prrrSet) revert PrrrNotSet();

        // ── 1. Phase check ────────────────────────────────────────────────
        if (prrr.phaseOf(epochId) != Prrr.Phase.CHALLENGE) revert NotChallengePhase();

        // ── 2. Not already proven ─────────────────────────────────────────
        if (prrr.fraudProven(epochId)) revert AlreadyFraudProven();

        // ── 3. Caller owns this hash ──────────────────────────────────────
        if (prrr.hashToAgent(epochId, excludedHash) != msg.sender) revert HashNotYours();

        // ── 4. Caller was excluded (not rank1 or rank2) ───────────────────
        Prrr.SubmittedBlock memory blk = prrr.getSubmittedBlock(epochId);
        if (msg.sender == blk.rank1 || msg.sender == blk.rank2) revert NotExcluded();

        // ── 5. Compute excluded score ─────────────────────────────────────
        bytes32 Sk            = prrr.epochSk(epochId);
        bytes32 Qk            = prrr.epochQk(epochId);
        uint256 excludedScore = VRFVerifier.score(Sk, excludedHash, Qk);

        // ── 6. Verify excluded score beats rank2 ──────────────────────────
        if (blk.rank2 == address(0)) {
            // Succinct case: any qualifying agent means fraud
            if (excludedScore <= VRFVerifier.RMIN) revert ScoreTooLow();
        } else {
            // Standard case: excluded must score higher than rank2
            if (excludedScore <= blk.rank2Score) revert ScoreTooLow();
        }

        emit FraudChallenged(epochId, msg.sender, excludedHash, excludedScore, blk.rank2Score);

        // ── 7. Mark fraud proven — Prrr re-verifies score and transfers reward ──
        uint256 balBefore = address(this).balance;
        prrr.markFraudProven(epochId, excludedHash);
        uint256 received  = address(this).balance - balBefore;

        // ── 8. Allocate 50% bounty to challenger ──────────────────────────
        uint256 bounty = received / 2;
        if (bounty > 0) {
            pendingBounty[msg.sender] += bounty;
            totalPendingBounty        += bounty;
        }
        // Remaining 50% held for deployer
    }

    // ── withdrawBounty ────────────────────────────────────────────────────────

    /**
     * @notice Challenger withdraws their earned bounty.
     */
    function withdrawBounty() external {
        uint256 amount = pendingBounty[msg.sender];
        if (amount == 0) revert NoBounty();
        pendingBounty[msg.sender] = 0;
        totalPendingBounty        -= amount;
        (bool ok,) = msg.sender.call{ value: amount }("");
        if (!ok) revert TransferFailed();
        emit BountyWithdrawn(msg.sender, amount);
    }

    // ── Deployer: withdraw remainder ──────────────────────────────────────────

    /**
     * @notice Deployer withdraws the 50% remainder held after fraud resolutions.
     */
    function withdrawRemainder() external {
        if (msg.sender != deployer) revert NotDeployer();
        // Exclude ETH owed to challengers who have not yet called withdrawBounty().
        // Without this guard, withdrawRemainder() could drain pending bounties,
        // causing subsequent withdrawBounty() calls to revert with TransferFailed.
        uint256 withdrawable = address(this).balance - totalPendingBounty;
        if (withdrawable == 0) revert NoBounty();
        (bool ok,) = deployer.call{ value: withdrawable }("");
        if (!ok) revert TransferFailed();
    }
}
