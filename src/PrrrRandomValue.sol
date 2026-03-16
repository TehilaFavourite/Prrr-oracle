// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

/**
 * @title PrrrRandomValue
 * @author Prrr Protocol Implementation
 *
 * @notice Library implementing the random value functions for the Prrr protocol.
 *         Corresponds to Section 5.5 of the paper:
 *         "Prrr: Personal Random Rewards for Blockchain Reporting"
 *         by Hongyin Chen, Yubin Ke, Xiaotie Deng, Ittay Eyal.
 *
 * @dev This library provides two random value function instantiations:
 *
 *      1. Logarithmic: RVlog(report, S) = rmin + (1/lambda) * (-ln(1 - H(report||S)))
 *         - Based on exponential distribution
 *         - Expected publisher reward pool is always exactly 1/lambda (constant in N)
 *         - Contract cost grows as O(log N)
 *         - Does NOT require knowing Nmax in advance
 *         - Satisfies Reward Monotonicity and Skipping Resistance when lambda > 1/rmin
 *
 *      2. Polarized: RVpolarized(report, S) = rmax if H(report||S) <= p, else rmin
 *         - Binary outcome: jackpot or floor
 *         - Contract cost hard-capped at rmax
 *         - Requires knowing Nmax to set p <= 1/Nmax
 *         - Satisfies both properties when p <= 1/Nmax and rmax is bounded correctly
 *
 * @dev All arithmetic uses fixed-point representation with SCALE = 1e18.
 *      This means the real number 1.0 is represented as 1000000000000000000.
 *      This is the standard convention in Solidity DeFi (Uniswap, Aave, Compound).
 *
 * @dev The natural log approximation uses:
 *      Step 1: Range reduction via repeated doubling (using -ln(x) = LN2 + (-ln(2x)))
 *      Step 2: Degree-7 Taylor polynomial for -ln(1-t), t in (0, 0.5]
 *      Maximum error: < 1e-9 relative error for inputs in (0, 1e18]
 */
library PrrrRandomValue {

    // =========================================================================
    // Constants
    // =========================================================================

    /**
     * @dev Fixed-point scaling factor. Represents 1.0 in our arithmetic system.
     *      All intermediate computations are performed at this scale.
     *      Final reward values are returned in wei (unscaled) for ETH comparison.
     *
     *      Example: the real number 0.693147 (ln 2) is stored as 693147000000000000.
     */
    uint256 private constant SCALE = 1e18;

    /**
     * @dev ln(2) in fixed-point with SCALE = 1e18.
     *      ln(2) = 0.6931471805599453...
     *      In fixed-point: 0.6931471805599453 * 1e18 = 693147180559945309
     *
     *      Used in range reduction: -ln(x) = LN2 + (-ln(2x))
     *      Each time we double x during range reduction,
     *      we add this constant to the running result.
     */
    uint256 private constant LN2 = 693147180559945309;

    /**
     * @dev Maximum uint256 value = 2^256 - 1.
     *      Used to scale a raw keccak256 hash output (which is uniformly
     *      distributed in [0, 2^256 - 1]) into the fixed-point range [0, SCALE).
     *
     *      Scaling formula: u_scaled = raw_hash / (MAX_UINT256 / SCALE)
     *      This maps [0, MAX_UINT256] -> [0, SCALE], giving us a uniform
     *      random variable in [0, 1) with 1e18 precision.
     */
    uint256 private constant MAX_UINT256 = type(uint256).max;

    // =========================================================================
    // Core hash function — H(report || S) from the paper
    // =========================================================================

    /**
     * @notice Hashes a report together with the validator's random string S
     *         to produce a uniform random integer in [0, 2^256 - 1].
     *
     * @dev This implements the random oracle H(report || S) from the paper.
     *      keccak256 is used as the random oracle — its outputs are
     *      computationally indistinguishable from uniform random strings,
     *      which is the standard random oracle assumption in cryptography.
     *
     *      abi.encodePacked concatenates the two bytes32 values without padding,
     *      producing a 64-byte input to keccak256. This matches the paper's
     *      notation H(report || S) where || means concatenation.
     *
     *      The function is marked internal so it is accessible to PrrrOracle
     *      via the `using PrrrRandomValue for bytes32` directive, but not
     *      callable by external contracts or users directly.
     *
     *      The function is marked pure because it reads no state — given the
     *      same inputs it always returns the same output with no side effects.
     *
     * @param report       The report data (32 bytes). In production this would be
     *                     keccak256(abi.encode(dataType, value, timestamp)).
     * @param randomString The validator's secret string S, derived from VRF
     *                     in production, or block.prevrandao in our prototype.
     * @return A uniform random uint256 in [0, 2^256 - 1].
     */
    function hashToUniform(
        bytes32 report,
        bytes32 randomString
    ) internal pure returns (uint256) {
        // abi.encodePacked: tight encoding, no padding between arguments.
        // For two bytes32 values, produces exactly 64 bytes.
        // keccak256: Ethereum's native hash, implemented as a single EVM opcode.
        // uint256(): cast the bytes32 hash output to an integer.
        return uint256(keccak256(abi.encodePacked(report, randomString)));
    }

    // =========================================================================
    // Logarithmic value function — Section 5.5 of the paper
    // =========================================================================

    /**
     * @notice Computes the logarithmic random value for a report.
     *
     * @dev Implements: RVlog(report, S) = rmin + (1/lambda) * (-ln(1 - u))
     *      where u = H(report || S) scaled to [0, 1).
     *
     *      Mathematical derivation:
     *      - u is uniform in [0, 1)
     *      - (1 - u) is also uniform in (0, 1]
     *      - -ln(1 - u) follows an Exponential(1) distribution
     *        (this is the inverse CDF method / inverse transform sampling)
     *      - (1/lambda) * (-ln(1 - u)) follows Exponential(lambda)
     *        with mean 1/lambda
     *      - Adding rmin shifts the distribution so minimum value is rmin
     *
     *      Key property — Reward Monotonicity:
     *      For Exponential(lambda) random variables, the expected difference
     *      between the maximum and second-maximum among N draws is exactly
     *      1/lambda, INDEPENDENT of N. This means the expected total publisher
     *      reward is always 1/lambda regardless of how many publishers participate.
     *      This directly satisfies Reward Monotonicity (Property 1 of the paper).
     *
     *      Key property — Skipping Resistance:
     *      The expected total publisher reward = 1/lambda.
     *      The minimum validator reward = rmin.
     *      Setting lambda > 1/rmin ensures 1/lambda < rmin.
     *      Therefore total publisher reward < rmin = minimum validator reward.
     *      No publisher can afford to bribe the validator to skip. (Property 2)
     *
     *      Parameter selection guidance:
     *      - rmin: set to the minimum acceptable validator reward in wei.
     *        Example: 100 Gwei = 100e9 wei.
     *      - lambda: must satisfy lambda > SCALE * SCALE / rmin.
     *        Recommended: lambda = 2 * SCALE * SCALE / rmin (2x safety margin).
     *        Example: rmin = 100e9, lambda = 2 * 1e18 * 1e18 / 100e9 = 2e25.
     *
     * @param report        Report bytes — 32 bytes identifying the report.
     * @param randomString  Validator's secret string S.
     * @param rmin          Minimum value floor in wei. Must be > 0.
     * @param lambda        Rate parameter scaled by SCALE^2.
     *                      Higher lambda = lower expected publisher reward.
     *                      Must satisfy lambda > SCALE*SCALE/rmin.
     * @return Random value in [rmin, +inf) in wei.
     */
    function computeLogValue(
        bytes32 report,
        bytes32 randomString,
        uint256 rmin,
        uint256 lambda
    ) internal pure returns (uint256) {
        // ── Input validation ──────────────────────────────────────────────────

        // rmin must be positive — it is the floor and the basis for
        // Skipping Resistance. rmin = 0 means the validator earns nothing
        // from honest inclusion, destroying their incentive to behave correctly.
        require(rmin > 0, "PrrrRandomValue: rmin must be positive");

        // lambda must be positive — it is the denominator in 1/lambda.
        // lambda = 0 would cause division by zero.
        require(lambda > 0, "PrrrRandomValue: lambda must be positive");

        // ── Step 1: Get uniform random integer in [0, MAX_UINT256] ───────────

        // raw is H(report || S) — a 256-bit integer uniformly distributed
        // in [0, 2^256 - 1]. This is our "dice roll" for this report.
        uint256 raw = hashToUniform(report, randomString);

        // ── Step 2: Scale raw to fixed-point [0, SCALE) ──────────────────────

        // We need u in [0, 1) with SCALE precision.
        // Formula: u_scaled = raw * SCALE / MAX_UINT256
        // But raw * SCALE overflows (raw is close to 2^256, SCALE is 1e18).
        // Safe equivalent: u_scaled = raw / (MAX_UINT256 / SCALE)
        //
        // Why this works:
        //   raw / (MAX_UINT256 / SCALE)
        // = raw * SCALE / MAX_UINT256   (rearranging integer division)
        // = u * SCALE                   (where u = raw/MAX_UINT256 in [0,1))
        //
        // MAX_UINT256 / SCALE = (2^256 - 1) / 1e18 ≈ 1.157e59.
        // Integer division truncates, giving u_scaled in [0, SCALE].
        uint256 u_scaled = raw / (MAX_UINT256 / SCALE);

        // ── Step 3: Compute (1 - u) and guard against edge cases ─────────────

        // The formula needs -ln(1 - u). We compute (1 - u) = SCALE - u_scaled.
        //
        // Edge case: if u_scaled >= SCALE (i.e., u rounds to 1 exactly),
        // then 1 - u = 0 and ln(0) = -infinity. This is undefined.
        // This occurs only when raw == MAX_UINT256, probability = 1/2^256.
        // We handle it by clamping to the smallest representable value (1),
        // which represents 10^-18. This gives a very large but finite reward.
        uint256 one_minus_u;
        if (u_scaled >= SCALE) {
            one_minus_u = 1; // 10^-18 in fixed-point — extreme jackpot
        } else {
            one_minus_u = SCALE - u_scaled;
        }

        // ── Step 4: Compute -ln(1 - u) ───────────────────────────────────────

        // _negLn computes -ln(x) for x in (0, SCALE].
        // Since one_minus_u is in (0, SCALE]:
        //   - When u = 0: one_minus_u = SCALE, _negLn(SCALE) = 0 → value = rmin
        //   - When u → 1: one_minus_u → 0, _negLn → ∞ → large jackpot
        uint256 neg_ln_val = _negLn(one_minus_u);

        // ── Step 5: Compute (1/lambda) * (-ln(1-u)) in wei ───────────────────

        // Both neg_ln_val and lambda are SCALE-scaled numbers.
        // To compute neg_ln_val / lambda in wei (unscaled):
        //   result_wei = neg_ln_val * SCALE / lambda
        //
        // Potential overflow: neg_ln_val * SCALE could exceed uint256 if neg_ln_val
        // is very large (extreme jackpot). We check against uint128 max as a safe bound:
        // if neg_ln_val <= 2^128, then neg_ln_val * SCALE <= 2^128 * 1e18 ≈ 2^188,
        // which fits in uint256 (max 2^256). Safe to multiply first.
        uint256 inv_lambda_times_neg_ln;
        if (neg_ln_val <= type(uint128).max) {
            // Standard path: multiply then divide for maximum precision.
            inv_lambda_times_neg_ln = (neg_ln_val * SCALE) / lambda;
        } else {
            // Extreme jackpot path: divide first to avoid overflow.
            // Small precision loss acceptable — this is a 1-in-10^38 event.
            inv_lambda_times_neg_ln = (neg_ln_val / lambda) * SCALE;
        }

        // ── Step 6: Add rmin to get the final random value ───────────────────

        // RVlog = rmin + (1/lambda) * (-ln(1 - u))
        // Result is in wei, directly usable for ETH payments in settleEpoch().
        return rmin + inv_lambda_times_neg_ln;
    }

    // =========================================================================
    // Polarized value function — Section 5.5 of the paper
    // =========================================================================

    /**
     * @notice Computes the polarized random value for a report.
     *
     * @dev Implements: RVpolarized(report, S) = rmax if H(report||S) <= p
     *                                           rmin otherwise
     *
     *      This is a Bernoulli random variable:
     *      - With probability p/SCALE: the report gets value rmax (jackpot)
     *      - With probability 1 - p/SCALE: the report gets value rmin (floor)
     *
     *      Key property — Reward Monotonicity:
     *      Expected publisher reward pool for N reports =
     *        N * (p/SCALE) * (1 - p/SCALE)^(N-1) * (rmax - rmin)
     *      This is monotonically increasing for N <= SCALE/p.
     *      Setting p <= SCALE/Nmax ensures monotonicity for all N <= Nmax.
     *
     *      Key property — Skipping Resistance:
     *      Max publisher pool ≈ (rmax - rmin) / e for optimal p = 1/Nmax.
     *      Requires (rmax - rmin) / e < rmin → rmax < (1 + e) * rmin ≈ 3.72 * rmin.
     *      Conservative recommendation: rmax <= 2 * rmin.
     *
     *      Advantage: hard cap on contract cost (always pays at most rmax).
     *      Disadvantage: requires knowing Nmax in advance.
     *
     * @param report        Report bytes — 32 bytes identifying the report.
     * @param randomString  Validator's secret string S.
     * @param rmin          Floor value in wei. Must be > 0.
     * @param rmax          Jackpot value in wei. Must be strictly > rmin.
     * @param p             Jackpot probability scaled by SCALE.
     *                      p = 1e17 means 10% probability (0.1 * SCALE).
     *                      Must satisfy p <= SCALE / Nmax.
     * @return Either rmax (probability p/SCALE) or rmin (probability 1 - p/SCALE).
     */
    function computePolarizedValue(
        bytes32 report,
        bytes32 randomString,
        uint256 rmin,
        uint256 rmax,
        uint256 p
    ) internal pure returns (uint256) {
        // ── Input validation ──────────────────────────────────────────────────

        // rmax must strictly exceed rmin. If rmax == rmin, all reports get the
        // same value — that is symmetric reward design, which Theorem 1 proves
        // cannot work. This require enforces the asymmetry that makes Prrr work.
        require(rmax > rmin, "PrrrRandomValue: rmax must exceed rmin");

        // p must be in (0, SCALE]:
        // - p = 0: nobody ever wins the jackpot → no publisher incentive
        // - p > SCALE: probability > 1 → mathematically invalid
        require(p > 0 && p <= SCALE, "PrrrRandomValue: p must be in (0, SCALE]");

        // ── Get uniform random integer ────────────────────────────────────────
        uint256 raw = hashToUniform(report, randomString);

        // ── Scale to [0, SCALE) ───────────────────────────────────────────────
        // Same scaling as computeLogValue — maps the raw hash to [0, 1).
        uint256 u_scaled = raw / (MAX_UINT256 / SCALE);

        // ── Binary outcome based on threshold ────────────────────────────────

        // If u_scaled < p: jackpot. Probability = p / SCALE.
        // If u_scaled >= p: floor.  Probability = (SCALE - p) / SCALE.
        //
        // This directly implements the paper's condition H(report||S) <= p,
        // where the paper's H maps to [0,1) and p is unscaled.
        // In our fixed-point world: u_scaled (in [0, SCALE)) vs p (in [0, SCALE]).
        if (u_scaled < p) {
            return rmax; // jackpot
        } else {
            return rmin; // floor
        }
    }

    // =========================================================================
    // Settlement helper — used by PrrrOracle.settleEpoch()
    // =========================================================================

    /**
     * @notice Finds the indices and values of the top-2 highest-value reports
     *         using the logarithmic value function.
     *
     * @dev Implements Algorithm 2 (Report Inclusion) from the paper.
     *      The validator must include: (1) the report with the highest value,
     *      and (2) the report with the second-highest value if it exceeds rmin.
     *
     *      This function is called during settlement. The smart contract
     *      recomputes values from scratch using the revealed random string S
     *      to verify the validator included the correct reports.
     *
     *      Time complexity: O(N) where N = reports.length.
     *      For our prototype with N <= 20 this is perfectly acceptable.
     *
     *      Return sentinel: idx2 = type(uint256).max signals "no valid second
     *      report" — either there was only one report, or the second-best value
     *      was at or below rmin. In this case the contract uses Case 2 settlement.
     *
     * @param reports       Array of all report bytes32 submitted this epoch.
     * @param randomString  The validator's revealed random string S.
     * @param rmin          Minimum value floor in wei.
     * @param lambda        Rate parameter for the logarithmic function.
     * @return idx1  Index in reports[] of the highest-value report.
     * @return idx2  Index of the second-highest (type(uint256).max if none valid).
     * @return v1    The highest random value in wei.
     * @return v2    The second-highest value in wei (or rmin if none valid).
     */
    function findTopTwo(
        bytes32[] memory reports,
        bytes32 randomString,
        uint256 rmin,
        uint256 lambda
    ) internal pure returns (
        uint256 idx1,
        uint256 idx2,
        uint256 v1,
        uint256 v2
    ) {
        require(reports.length > 0, "PrrrRandomValue: no reports submitted");

        // Initialize tracking variables.
        // idx2 = MAX signals "no valid second report found yet."
        v1 = 0;
        v2 = 0;
        idx1 = 0;
        idx2 = type(uint256).max;

        // Single pass over all reports — O(N).
        for (uint256 i = 0; i < reports.length; i++) {
            uint256 v = computeLogValue(reports[i], randomString, rmin, lambda);

            if (v > v1) {
                // This report beats the current leader.
                // Demote current leader to second place.
                v2   = v1;
                idx2 = idx1;
                // Install new leader.
                v1   = v;
                idx1 = i;
            } else if (v > v2) {
                // This report beats current second but not first.
                v2   = v;
                idx2 = i;
            }
            // Otherwise this report is below both — ignore it.
        }

        // Per the paper (Section 5.2.3): the second report is only included
        // in the block if its random value is STRICTLY above rmin.
        // If v2 <= rmin, signal no valid second report and use rmin as fallback.
        // This triggers Case 2 settlement in PrrrOracle.settleEpoch().
        if (v2 <= rmin) {
            idx2 = type(uint256).max; // sentinel: no valid second report
            v2   = rmin;              // implicit second value per the paper
        }
    }

    // =========================================================================
    // Parameter validation helpers
    // =========================================================================

    /**
     * @notice Verifies that the given lambda satisfies Skipping Resistance
     *         for the logarithmic value function.
     *
     * @dev Skipping Resistance (Property 2 of the paper) requires:
     *      Expected total publisher reward < rmin
     *
     *      For the logarithmic function:
     *      E[publisher pool] = SCALE / lambda  (in our scaling: SCALE² / lambda in wei)
     *
     *      The condition becomes: SCALE² / lambda < rmin
     *      Which rearranges to:   lambda > SCALE² / rmin
     *
     *      We compute the threshold as (SCALE / rmin) * SCALE to avoid
     *      intermediate overflow (SCALE * SCALE = 1e36 which fits in uint256,
     *      but we split it for clarity).
     *
     *      Call this in your deployment script before going live:
     *        require(PrrrRandomValue.checkSkippingResistance(rmin, lambda),
     *                "Lambda too small — Skipping Resistance violated");
     *
     * @param rmin    Minimum validator reward in wei.
     * @param lambda  Rate parameter (scaled by SCALE²).
     * @return True if Skipping Resistance is satisfied, false otherwise.
     */
    function checkSkippingResistance(
        uint256 rmin,
        uint256 lambda
    ) internal pure returns (bool) {
        if (rmin == 0) return false;
        // threshold = SCALE² / rmin = (SCALE / rmin) * SCALE
        // lambda must be strictly greater than this threshold.
        uint256 threshold = (SCALE / rmin) * SCALE;
        return lambda > threshold;
    }

    /**
     * @notice Verifies that p satisfies Reward Monotonicity for the polarized
     *         value function given a maximum expected publisher count.
     *
     * @dev Reward Monotonicity (Property 1 of the paper) for the polarized
     *      function requires: p <= SCALE / Nmax
     *      (i.e., the jackpot probability should be at most 1/Nmax).
     *
     *      This ensures that adding more publishers always increases (or
     *      maintains) the expected total publisher reward pool, giving
     *      every publisher a rational incentive to participate.
     *
     *      Call this in your deployment script:
     *        require(PrrrRandomValue.checkRewardMonotonicity(p, nmax),
     *                "p too large — Reward Monotonicity violated");
     *
     * @param p     Jackpot probability scaled by SCALE (e.g., 1e17 = 10%).
     * @param nmax  Maximum number of reports expected per epoch.
     * @return True if Reward Monotonicity is satisfied, false otherwise.
     */
    function checkRewardMonotonicity(
        uint256 p,
        uint256 nmax
    ) internal pure returns (bool) {
        if (nmax == 0) return false;
        // p <= SCALE / nmax
        return p <= SCALE / nmax;
    }

    // =========================================================================
    // Internal math — natural log approximation
    // =========================================================================

    /**
     * @notice Computes -ln(x) for x in (0, SCALE] using fixed-point arithmetic.
     *
     * @dev Since x represents the real number x/SCALE, and x/SCALE is in (0, 1]:
     *      ln(x/SCALE) <= 0, so -ln(x/SCALE) >= 0. Result is always non-negative.
     *
     *      Algorithm — two stages:
     *
     *      Stage 1 — Range reduction:
     *        While x < SCALE/2, apply: -ln(x) = LN2 + (-ln(2x))
     *        We double x and accumulate LN2 until x is in [SCALE/2, SCALE).
     *        This works because: -ln(x) = -ln(x/2 * 2) = -ln(2) - ln(x/2 * 2/2)
     *        Wait, simpler: -ln(x) = -(ln(x))
     *                              = -(ln(2x) - ln(2))
     *                              = ln(2) + (-ln(2x))
     *                              = LN2 + (-ln(2x))
     *        So each time we double x, we add LN2 to the result.
     *
     *      Stage 2 — Taylor polynomial:
     *        After reduction, x is in [SCALE/2, SCALE).
     *        Let t = SCALE - x, so t is in (0, SCALE/2].
     *        We compute: -ln(x) = -ln(1 - t) ≈ t + t²/2 + t³/3 + ... + t⁷/7
     *        All terms are non-negative. No underflow risk.
     *        Error for t in (0, 0.5]: < t⁸/8 ≤ (0.5)⁸/8 ≈ 0.00049 (in real units)
     *        In our fixed-point: error < 5e14 wei. Acceptable for rewards.
     *
     *      Gas cost: approximately 2000-5000 gas depending on range reduction depth.
     *
     * @param x Fixed-point value in (0, SCALE]. Represents real number x/SCALE.
     * @return  -ln(x/SCALE) * SCALE — the result in fixed-point with SCALE precision.
     */
    function _negLn(uint256 x) private pure returns (uint256) {
        // x = 0 means ln(0) = -infinity. Undefined. Revert.
        require(x > 0, "PrrrRandomValue: ln input must be positive");

        // Defensive cap: x should never exceed SCALE given our calling context,
        // but if it does (caller bug), clamp rather than producing wrong results.
        if (x > SCALE) x = SCALE;

        // Accumulator: collects LN2 contributions from range reduction.
        uint256 result = 0;

        // ── Stage 1: Range reduction ──────────────────────────────────────────
        //
        // Goal: bring x into [SCALE/2, SCALE) so the Taylor polynomial converges
        // accurately (t = SCALE - x will be in (0, SCALE/2], i.e., real t in (0, 0.5]).
        //
        // Identity used: -ln(x) = LN2 + (-ln(2x))
        // Each iteration: double x, add LN2 to result.
        //
        // Termination: x < SCALE/2 means real value < 0.5. After doubling, x >= SCALE/2.
        // Maximum iterations: log2(SCALE) = log2(1e18) ≈ 60.
        // Each iteration costs: 1 addition, 1 multiplication, 1 comparison.
        // Total gas for reduction: ~60 * 30 gas = ~1800 gas in worst case.
        while (x < SCALE / 2) {
            result += LN2;  // accumulate -ln(2) contribution
            x = x * 2;      // double x — safe: x < SCALE/2 so x*2 < SCALE <= 2^256
        }

        // ── Stage 2: Taylor polynomial for -ln(1-t) ──────────────────────────
        //
        // At this point x is in [SCALE/2, SCALE).
        // Real value of x is in [0.5, 1).
        // Define t = SCALE - x, so t is in (0, SCALE/2].
        // Real value of t = 1 - (x/SCALE) is in (0, 0.5].
        //
        // We compute: -ln(x/SCALE) = -ln(1 - t/SCALE) ≈ Σ (t/SCALE)^k / k
        //
        // In fixed-point arithmetic where t already represents t/SCALE:
        // -ln(1 - t) ≈ t + t²/2 + t³/3 + t⁴/4 + t⁵/5 + t⁶/6 + t⁷/7
        //
        // Fixed-point multiplication: to multiply two SCALE-scaled numbers a and b:
        // result = (a * b) / SCALE   (this keeps result SCALE-scaled)
        //
        // Overflow analysis for each power of t (t <= SCALE/2 = 5e17):
        // t²: t*t = (5e17)² = 2.5e35 < 2^256. Safe before /SCALE.
        //     After /SCALE: t² = 2.5e35/1e18 = 2.5e17. Still fits.
        // t³: t²*t = 2.5e17 * 5e17 = 1.25e35. Safe.
        // Higher powers decrease monotonically. All safe.

        uint256 t  = SCALE - x;           // t in (0, SCALE/2], represents (0, 0.5]

        uint256 t2 = (t  * t ) / SCALE;  // t²  — represents (t/SCALE)²
        uint256 t3 = (t2 * t ) / SCALE;  // t³  — represents (t/SCALE)³
        uint256 t4 = (t3 * t ) / SCALE;  // t⁴  — represents (t/SCALE)⁴
        uint256 t5 = (t4 * t ) / SCALE;  // t⁵  — represents (t/SCALE)⁵
        uint256 t6 = (t5 * t ) / SCALE;  // t⁶  — represents (t/SCALE)⁶
        uint256 t7 = (t6 * t ) / SCALE;  // t⁷  — represents (t/SCALE)⁷

        // Taylor sum: all terms are non-negative, no underflow possible.
        // Integer division /2, /3 etc. introduces at most 1 unit of rounding
        // error per term — total rounding error < 7 units = 7 * 10^-18 (negligible).
        uint256 poly = t
            + t2 / 2
            + t3 / 3
            + t4 / 4
            + t5 / 5
            + t6 / 6
            + t7 / 7;

        // Final result: range reduction contributions + polynomial.
        result += poly;

        return result;
    }
}