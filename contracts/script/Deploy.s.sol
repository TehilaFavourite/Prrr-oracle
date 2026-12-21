// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "forge-std/Script.sol";
import "../src/FraudProof.sol";
import "../src/Prrr.sol";

/**
 * @title  Deploy
 * @notice Deploys FraudProof and Prrr in the required order, then wires them
 *         together with setPrrr() and initGame().
 *
 * @dev    Deployment order (circular dependency resolution):
 *           1. Deploy FraudProof  — no Prrr address yet
 *           2. Deploy Prrr        — passes address(fraudProof) in initGame()
 *           3. FraudProof.setPrrr — completes the binding
 *
 *         Env vars read from .env (copy .env.example → .env and fill in):
 *           RPC_URL            — chain RPC endpoint
 *           ETHERSCAN_API_KEY  — for --verify
 *           VALIDATOR_ADDRESS  — address authorised to call commitSk/submitBlock
 *           START_BLOCK        — first block of epoch 1 (future block number)
 *           EPOCH_LENGTH       — blocks per epoch (> 434)
 *
 *         PRIVATE_KEY is NOT in .env — set it in your terminal only:
 *           set -x PRIVATE_KEY your_hex_key_no_0x
 *
 *         Run (Sepolia or any RPC_URL target):
 *           forge script script/Deploy.s.sol \
 *             --rpc-url $RPC_URL             \
 *             --private-key $PRIVATE_KEY     \
 *             --broadcast                    \
 *             --verify                       \
 *             --etherscan-api-key $ETHERSCAN_API_KEY
 *
 *         Run on local Anvil (no verification):
 *           forge script script/Deploy.s.sol \
 *             --rpc-url $RPC_URL             \
 *             --private-key $PRIVATE_KEY     \
 *             --broadcast
 */
contract Deploy is Script {
    function run() external {
        uint256 deployerKey      = vm.envUint("PRIVATE_KEY");
        address validatorAddress = vm.envAddress("VALIDATOR_ADDRESS");
        uint64  startBlock       = uint64(vm.envUint("START_BLOCK"));
        uint64  epochLength      = uint64(vm.envUint("EPOCH_LENGTH"));

        vm.startBroadcast(deployerKey);

        // ── Step 1: Deploy FraudProof ─────────────────────────────────────
        FraudProof fraudProof = new FraudProof();
        console.log("FraudProof deployed:", address(fraudProof));

        // ── Step 2: Deploy Prrr ───────────────────────────────────────────
        Prrr prrr = new Prrr();
        console.log("Prrr deployed:       ", address(prrr));

        // ── Step 3: initGame — wires validator + fraudProof into Prrr ─────
        prrr.initGame(validatorAddress, address(fraudProof), startBlock, epochLength);
        console.log("Prrr.initGame() called");
        console.log("  validator:  ", validatorAddress);
        console.log("  startBlock: ", startBlock);
        console.log("  epochLength:", epochLength);

        // ── Step 4: setPrrr — completes the circular binding ──────────────
        fraudProof.setPrrr(payable(address(prrr)));
        console.log("FraudProof.setPrrr() called");

        vm.stopBroadcast();

        // ── Summary ───────────────────────────────────────────────────────
        console.log("---");
        console.log("FRAUD_PROOF_ADDRESS=", address(fraudProof));
        console.log("PRRR_ADDRESS=       ", address(prrr));
        console.log("Update .env with the addresses above.");
    }
}
