// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {Create2} from "@openzeppelin/contracts/utils/Create2.sol";
import {DemoExchange} from "./DemoExchange.sol";
import {FixedEventRegistry} from "./FixedEventRegistry.sol";
import {SmartAccount, IRelayCallPolicy} from "./SmartAccount.sol";
import {IConditionalTokens} from "./ctf/IConditionalTokens.sol";
import {INegRiskAdapter} from "./interfaces/INegRiskAdapter.sol";
import {ISmartAccountRegistry} from "./interfaces/ISmartAccountRegistry.sol";

contract SmartAccountFactory is ISmartAccountRegistry, IRelayCallPolicy {
    error Unauthorized();
    error InvalidConfiguration();
    error AlreadyConfigured();
    error NotConfigured();
    error InvalidOwner();
    error DisallowedRelayCall();

    event ExchangesConfigured(address indexed binaryExchange, address indexed negRiskExchange);
    event AccountDeployed(address indexed owner, address indexed account);

    uint256 private constant WORD = 32;

    address public immutable initializer = msg.sender;
    DemoExchange public binaryExchange;
    DemoExchange public negRiskExchange;
    IConditionalTokens public ctf;
    IERC20 public collateral;
    INegRiskAdapter public negRiskAdapter;
    FixedEventRegistry public fixedEventRegistry;

    mapping(address account => address owner) public ownerOf;

    /// @notice Completes the circular deployment wiring once; there is no subsequent allowlist admin.
    function configureExchanges(DemoExchange binary, DemoExchange negRisk) external {
        if (msg.sender != initializer) revert Unauthorized();
        if (address(binaryExchange) != address(0)) revert AlreadyConfigured();
        if (
            address(binary).code.length == 0 || address(negRisk).code.length == 0
                || address(binary.smartAccounts()) != address(this) || address(negRisk.smartAccounts()) != address(this)
                || address(binary.negRiskAdapter()) != address(0) || address(negRisk.negRiskAdapter()) == address(0)
                || binary.ctf() != negRisk.ctf() || binary.collateral() != negRisk.collateral()
        ) revert InvalidConfiguration();

        binaryExchange = binary;
        negRiskExchange = negRisk;
        ctf = binary.ctf();
        collateral = binary.collateral();
        negRiskAdapter = negRisk.negRiskAdapter();
        fixedEventRegistry = FixedEventRegistry(address(negRisk.marketRegistry()));
        emit ExchangesConfigured(address(binary), address(negRisk));
    }

    function accountAddress(address owner) public view returns (address) {
        if (owner == address(0)) revert InvalidOwner();
        return Create2.computeAddress(
            _salt(owner), keccak256(abi.encodePacked(type(SmartAccount).creationCode, abi.encode(owner)))
        );
    }

    function createAccount(address owner) external returns (SmartAccount account) {
        account = SmartAccount(payable(accountAddress(owner)));
        if (ownerOf[address(account)] != address(0)) return account;

        account = new SmartAccount{salt: _salt(owner)}(owner);
        ownerOf[address(account)] = owner;
        emit AccountDeployed(owner, address(account));
    }

    function isAccount(address account) external view returns (bool) {
        return ownerOf[account] != address(0);
    }

    function validateRelayCall(address target, bytes calldata data) external view {
        if (address(binaryExchange) == address(0)) revert NotConfigured();
        if (data.length < 4) revert DisallowedRelayCall();

        bytes4 selector = bytes4(data[:4]);
        bytes calldata args = data[4:];
        if (target == address(collateral) && selector == IERC20.approve.selector && args.length == 2 * WORD) {
            (address spender,) = abi.decode(args, (address, uint256));
            if (spender == address(ctf) || _isPositionOperator(spender)) return;
        } else if (target == address(ctf)) {
            if (selector == IConditionalTokens.setApprovalForAll.selector && args.length == 2 * WORD) {
                (address positionOperator,) = abi.decode(args, (address, bool));
                if (_isPositionOperator(positionOperator)) return;
            } else if (_isBinaryPositionCall(selector, args)) {
                return;
            }
        } else if (target == address(negRiskAdapter) && _isNegRiskPositionCall(selector, args)) {
            return;
        }
        revert DisallowedRelayCall();
    }

    function _isPositionOperator(address spender) private view returns (bool) {
        return
            spender == address(binaryExchange) || spender == address(negRiskExchange)
                || spender == address(negRiskAdapter);
    }

    function _isBinaryPositionCall(bytes4 selector, bytes calldata args) private view returns (bool) {
        if (
            (selector == IConditionalTokens.splitPosition.selector
                    || selector == IConditionalTokens.mergePositions.selector) && args.length == 8 * WORD
        ) {
            (address asset, bytes32 parent, bytes32 condition, uint256[] memory indexSets, uint256 amount) =
                abi.decode(args, (address, bytes32, bytes32, uint256[], uint256));
            return amount != 0 && _isBinaryRoot(asset, parent, condition) && _isPartition(indexSets);
        }
        if (
            selector == IConditionalTokens.redeemPositions.selector
                && (args.length == 6 * WORD || args.length == 7 * WORD)
        ) {
            (address asset, bytes32 parent, bytes32 condition, uint256[] memory indexSets) =
                abi.decode(args, (address, bytes32, bytes32, uint256[]));
            if (!_isBinaryRoot(asset, parent, condition)) return false;
            return indexSets.length == 1 ? (indexSets[0] == 1 || indexSets[0] == 2) : _isPartition(indexSets);
        }
        return false;
    }

    function _isBinaryRoot(address asset, bytes32 parent, bytes32 condition) private view returns (bool) {
        return asset == address(collateral) && parent == bytes32(0) && binaryExchange.isMarketRegistered(condition);
    }

    function _isPartition(uint256[] memory indexSets) private pure returns (bool) {
        return indexSets.length == 2 && indexSets[0] == 1 && indexSets[1] == 2;
    }

    function _isNegRiskPositionCall(bytes4 selector, bytes calldata args) private view returns (bool) {
        if (
            (selector == INegRiskAdapter.splitPosition.selector || selector == INegRiskAdapter.mergePositions.selector)
                && args.length == 2 * WORD
        ) {
            (bytes32 condition, uint256 amount) = abi.decode(args, (bytes32, uint256));
            return amount != 0 && negRiskExchange.isMarketRegistered(condition);
        }
        if (selector == INegRiskAdapter.redeemPositions.selector && args.length == 5 * WORD) {
            (bytes32 condition, uint256[] memory amounts) = abi.decode(args, (bytes32, uint256[]));
            return amounts.length == 2 && (amounts[0] != 0 || amounts[1] != 0)
                && negRiskExchange.isMarketRegistered(condition);
        }
        if (selector == INegRiskAdapter.convertPositions.selector && args.length == 3 * WORD) {
            (bytes32 marketId, uint256 indexSet, uint256 amount) = abi.decode(args, (bytes32, uint256, uint256));
            uint8 count = fixedEventRegistry.getOptionCount(marketId);
            return count >= 2 && amount != 0 && indexSet != 0 && (indexSet >> count) == 0;
        }
        return false;
    }

    function _salt(address owner) private pure returns (bytes32) {
        return bytes32(uint256(uint160(owner)));
    }
}
