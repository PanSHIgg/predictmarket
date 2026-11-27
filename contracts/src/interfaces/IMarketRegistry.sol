// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {IConditionalTokens} from "../ctf/IConditionalTokens.sol";
import {INegRiskAdapter} from "./INegRiskAdapter.sol";

interface IMarketRegistry {
    function ctf() external view returns (IConditionalTokens);
    function collateral() external view returns (address);
    function negRiskAdapter() external view returns (INegRiskAdapter);
    function getMarketCloseTime(bytes32 questionId) external view returns (uint64);
    function getMarketIds(bytes32 questionId)
        external
        view
        returns (bytes32 conditionId, uint256 yesTokenId, uint256 noTokenId);
}
