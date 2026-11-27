// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {FixedEventRegistry} from "../src/FixedEventRegistry.sol";
import {MockUSD} from "../src/MockUSD.sol";
import {IConditionalTokens} from "../src/ctf/IConditionalTokens.sol";
import {INegRiskAdapter} from "../src/interfaces/INegRiskAdapter.sol";
import {INegRiskOperator} from "../src/interfaces/INegRiskOperator.sol";
import {IUmaCtfAdapter} from "../src/interfaces/IUmaCtfAdapter.sol";
import {UmaIntegration} from "./helpers/UmaIntegration.sol";

contract FixedEventTopologyTest is UmaIntegration {
    function test_ConstructorRequiresOperatorOracleToBeTheSameUmaAdapter() public {
        IConditionalTokens ctf = IConditionalTokens(deployCode("ConditionalTokens.sol:ConditionalTokens"));
        MockUSD usd = new MockUSD(address(this));
        UmaCore memory core = _deployUmaCore(address(usd));
        INegRiskAdapter adapter =
            INegRiskAdapter(deployCode("NegRiskAdapter.sol:NegRiskAdapter", abi.encode(ctf, usd, address(0x1003))));
        INegRiskOperator operator_ =
            INegRiskOperator(deployCode("NegRiskOperator.sol:NegRiskOperator", abi.encode(address(adapter))));
        IUmaCtfAdapter umaAdapter = IUmaCtfAdapter(
            deployCode("UmaCtfAdapter.sol:UmaCtfAdapter", abi.encode(address(operator_), address(core.finder)))
        );

        vm.expectRevert(FixedEventRegistry.InvalidConfiguration.selector);
        new FixedEventRegistry(
            adapter, operator_, umaAdapter, address(0x1002), OO_REWARD, OO_PROPOSAL_BOND, OO_LIVENESS
        );

        operator_.setOracle(address(umaAdapter));
        FixedEventRegistry registry = new FixedEventRegistry(
            adapter, operator_, umaAdapter, address(0x1002), OO_REWARD, OO_PROPOSAL_BOND, OO_LIVENESS
        );
        assertEq(address(registry.umaCtfAdapter()), address(umaAdapter));
    }
}
