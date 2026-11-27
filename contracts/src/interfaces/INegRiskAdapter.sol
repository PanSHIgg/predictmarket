// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {IConditionalTokens} from "../ctf/IConditionalTokens.sol";

interface INegRiskAdapter {
    error OnlyOracle();

    function ctf() external view returns (IConditionalTokens);
    function col() external view returns (address);
    function wcol() external view returns (address);
    function prepareMarket(uint256 feeBips, bytes calldata metadata) external returns (bytes32);
    function prepareQuestion(bytes32 marketId, bytes calldata metadata) external returns (bytes32);
    function getConditionId(bytes32 questionId) external view returns (bytes32);
    function getPositionId(bytes32 questionId, bool outcome) external view returns (uint256);
    function getQuestionCount(bytes32 marketId) external view returns (uint256);
    function getOracle(bytes32 marketId) external view returns (address);
    function getFeeBips(bytes32 marketId) external view returns (uint256);
    function NO_TOKEN_BURN_ADDRESS() external view returns (address);
    function reportOutcome(bytes32 questionId, bool outcome) external;

    function splitPosition(bytes32 conditionId, uint256 amount) external;
    function mergePositions(bytes32 conditionId, uint256 amount) external;
    function redeemPositions(bytes32 conditionId, uint256[] calldata amounts) external;
    function convertPositions(bytes32 marketId, uint256 indexSet, uint256 amount) external;

    function renounceAdmin() external;
    function isAdmin(address account) external view returns (bool);
}
