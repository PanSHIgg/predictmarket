// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {IERC1271} from "@openzeppelin/contracts/interfaces/IERC1271.sol";
import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {BinaryMarketRegistry} from "../src/BinaryMarketRegistry.sol";
import {DemoExchange} from "../src/DemoExchange.sol";
import {FixedEventRegistry} from "../src/FixedEventRegistry.sol";
import {MockUSD} from "../src/MockUSD.sol";
import {SmartAccount} from "../src/SmartAccount.sol";
import {SmartAccountFactory} from "../src/SmartAccountFactory.sol";
import {IConditionalTokens} from "../src/ctf/IConditionalTokens.sol";
import {IDemoExchange} from "../src/interfaces/IDemoExchange.sol";
import {INegRiskAdapter} from "../src/interfaces/INegRiskAdapter.sol";
import {INegRiskOperator} from "../src/interfaces/INegRiskOperator.sol";
import {IUmaCtfAdapter} from "../src/interfaces/IUmaCtfAdapter.sol";
import {OrderTest} from "./helpers/OrderTest.sol";

contract UnregisteredAccount is IERC1271 {
    function isValidSignature(bytes32, bytes calldata) external pure returns (bytes4) {
        return IERC1271.isValidSignature.selector;
    }
}

contract SmartAccountTest is OrderTest {
    uint256 private constant OWNER_KEY = 0xA11CE;
    uint256 private constant OTHER_KEY = 0xB0B;
    address private constant RELAYER = address(0x5001);
    address private constant OTHER_RELAYER = address(0x5002);
    address private constant OPERATOR = address(0x1010);
    address private constant FEE_RECEIVER = address(0x1011);
    address private constant PROPOSER = address(0x1003);
    uint16 private constant FEE_RATE = 500;
    bytes32 private constant QUESTION = keccak256("wallet-binary");
    bytes32 private constant RULES = keccak256("rules");

    IConditionalTokens private ctf;
    UmaCore private core;
    MockUSD private usd;
    INegRiskAdapter private adapter;
    INegRiskOperator private negRiskOperator;
    IUmaCtfAdapter private binaryUma;
    IUmaCtfAdapter private negRiskUma;
    BinaryMarketRegistry private binaryOracle;
    FixedEventRegistry private negRiskOracle;
    DemoExchange private binaryExchange;
    DemoExchange private negRiskExchange;
    SmartAccountFactory private factory;
    SmartAccount private account;
    address private owner;
    address private other;
    uint64 private closeTime;
    bytes32 private binaryQuestion;
    bytes32 private binaryCondition;
    uint256 private yesId;
    uint256 private noId;
    bytes32 private negRiskMarket;
    bytes32[] private negRiskQuestions;
    bytes32[] private negRiskRequests;

    function setUp() public {
        owner = vm.addr(OWNER_KEY);
        other = vm.addr(OTHER_KEY);
        ctf = IConditionalTokens(deployCode("ConditionalTokens.sol:ConditionalTokens"));
        usd = new MockUSD(address(this));
        core = _deployUmaCore(address(usd));
        BinaryStack memory binaryStack = _deployBinaryStack(core, ctf, usd, address(this));
        NegRiskStack memory negRiskStack = _deployNegRiskStack(core, ctf, usd, FEE_RECEIVER, address(this));
        adapter = negRiskStack.adapter;
        negRiskOperator = negRiskStack.operator_;
        binaryUma = binaryStack.adapter;
        negRiskUma = negRiskStack.umaAdapter;
        binaryOracle = binaryStack.registry;
        negRiskOracle = negRiskStack.registry;
        factory = new SmartAccountFactory();
        binaryExchange = new DemoExchange(binaryOracle, address(this), OPERATOR, factory);
        negRiskExchange = new DemoExchange(negRiskOracle, address(this), OPERATOR, factory);
        factory.configureExchanges(binaryExchange, negRiskExchange);
        vm.prank(RELAYER);
        account = factory.createAccount(owner);

        usd.mint(address(this), 100e6);
        usd.mint(PROPOSER, 100e6);
        usd.approve(address(binaryOracle), type(uint256).max);
        usd.approve(address(negRiskOracle), type(uint256).max);
        closeTime = uint64(block.timestamp + 1 days);
        (binaryQuestion, binaryCondition) = binaryOracle.createMarket(
            keccak256("wallet-binary-key"),
            "Will the wallet binary event occur?",
            "https://example.com/binary",
            RULES,
            closeTime
        );
        (, yesId, noId) = binaryOracle.getMarketIds(binaryQuestion);
        binaryExchange.registerMarket(binaryQuestion, FEE_RATE, FEE_RECEIVER);
        negRiskMarket = negRiskOracle.createEvent(keccak256("wallet-event"), RULES, closeTime, _eventOptions());
        negRiskQuestions = negRiskOracle.getQuestionIds(negRiskMarket);
        negRiskRequests = negRiskOracle.getRequestIds(negRiskMarket);
        for (uint256 i; i < negRiskQuestions.length; ++i) {
            negRiskExchange.registerMarket(negRiskQuestions[i], FEE_RATE, FEE_RECEIVER);
        }
    }

    function test_PermissionlessDeployPreservesPrefundedAddressAndOwner() public {
        address predicted = factory.accountAddress(other);
        usd.mint(predicted, 4e6);
        assertFalse(factory.isAccount(predicted));

        vm.prank(OTHER_RELAYER);
        SmartAccount second = factory.createAccount(other);
        assertEq(address(second), predicted);
        assertEq(second.owner(), other);
        assertEq(factory.ownerOf(predicted), other);
        assertTrue(factory.isAccount(predicted));
        assertEq(usd.balanceOf(predicted), 4e6);
        assertEq(address(factory.createAccount(other)), predicted);

        vm.prank(OTHER_RELAYER);
        vm.expectRevert(SmartAccount.Unauthorized.selector);
        second.execute(address(usd), 0, abi.encodeCall(IERC20.transfer, (OTHER_RELAYER, 4e6)));
        vm.prank(other);
        second.execute(address(usd), 0, abi.encodeCall(IERC20.transfer, (other, 4e6)));
        assertEq(usd.balanceOf(other), 4e6);
    }

    function test_RelayedBinarySplitMergeAndRedeemPayOnlyAccount() public {
        usd.mint(address(account), 10e6);
        _relay(address(usd), abi.encodeCall(IERC20.approve, (address(ctf), 6e6)));
        _relay(address(ctf), _binarySplit(address(usd), bytes32(0), binaryCondition));
        _relay(
            address(ctf),
            abi.encodeCall(
                IConditionalTokens.mergePositions, (address(usd), bytes32(0), binaryCondition, _partition(), 2e6)
            )
        );
        assertEq(usd.balanceOf(address(account)), 6e6);
        assertEq(ctf.balanceOf(address(account), yesId), 4e6);

        vm.warp(closeTime + 1);
        _propose(core, binaryUma, binaryQuestion, 1 ether, PROPOSER);
        vm.warp(block.timestamp + OO_LIVENESS);
        binaryUma.resolve(binaryQuestion);
        uint256[] memory yesOnly = new uint256[](1);
        yesOnly[0] = 1;
        _relay(
            address(ctf),
            abi.encodeCall(IConditionalTokens.redeemPositions, (address(usd), bytes32(0), binaryCondition, yesOnly))
        );
        assertEq(account.relayNonce(), 4);
        assertEq(usd.balanceOf(address(account)), 10e6);
        assertEq(usd.balanceOf(address(ctf)), 0);
        assertEq(usd.balanceOf(RELAYER), 0);
        assertEq(ctf.balanceOf(address(account), yesId), 0);
        assertEq(ctf.balanceOf(address(account), noId), 4e6);
    }

    function test_RelayedNegRiskSplitConvertAndRedeem() public {
        usd.mint(address(account), 4e6);
        _relay(address(usd), abi.encodeCall(IERC20.approve, (address(adapter), 4e6)));
        _relay(address(ctf), abi.encodeCall(IConditionalTokens.setApprovalForAll, (address(adapter), true)));
        for (uint256 i; i < 2; ++i) {
            _relay(
                address(adapter),
                abi.encodeCall(INegRiskAdapter.splitPosition, (adapter.getConditionId(negRiskQuestions[i]), 2e6))
            );
        }
        _relay(address(adapter), abi.encodeCall(INegRiskAdapter.convertPositions, (negRiskMarket, 3, 2e6)));
        assertEq(usd.balanceOf(address(account)), 2e6);
        assertEq(usd.balanceOf(adapter.wcol()), 2e6);

        _resolveNegRiskWinner(2);
        uint256[] memory amounts = new uint256[](2);
        amounts[0] = 2e6;
        _relay(
            address(adapter),
            abi.encodeCall(INegRiskAdapter.redeemPositions, (adapter.getConditionId(negRiskQuestions[2]), amounts))
        );
        assertEq(account.relayNonce(), 6);
        assertEq(usd.balanceOf(address(account)), 4e6);
        assertEq(usd.balanceOf(adapter.wcol()), 0);
        assertEq(usd.balanceOf(RELAYER), 0);
    }

    function test_RelayBindsCallerTargetCalldataNonceAndDeadline() public {
        bytes memory data = abi.encodeCall(IERC20.approve, (address(ctf), 6e6));
        bytes memory sig = _relaySignature(address(usd), data, 0, closeTime);
        vm.prank(OTHER_RELAYER);
        vm.expectRevert(SmartAccount.WrongRelayer.selector);
        account.executeRelayed(address(usd), data, 0, closeTime, RELAYER, sig);

        vm.prank(OTHER_RELAYER);
        vm.expectRevert(SmartAccount.InvalidSignature.selector);
        account.executeRelayed(address(usd), data, 0, closeTime, OTHER_RELAYER, sig);
        vm.prank(RELAYER);
        vm.expectRevert(SmartAccount.InvalidSignature.selector);
        account.executeRelayed(address(adapter), data, 0, closeTime, RELAYER, sig);
        vm.prank(RELAYER);
        vm.expectRevert(SmartAccount.InvalidSignature.selector);
        account.executeRelayed(
            address(usd), abi.encodeCall(IERC20.approve, (address(ctf), 7e6)), 0, closeTime, RELAYER, sig
        );
        vm.prank(RELAYER);
        vm.expectRevert(SmartAccount.InvalidSignature.selector);
        account.executeRelayed(address(usd), data, 0, uint256(closeTime) + 1, RELAYER, sig);
        vm.prank(RELAYER);
        vm.expectRevert(SmartAccount.InvalidNonce.selector);
        account.executeRelayed(address(usd), data, 1, closeTime, RELAYER, sig);

        vm.prank(RELAYER);
        account.executeRelayed(address(usd), data, 0, closeTime, RELAYER, sig);
        assertEq(usd.allowance(address(account), address(ctf)), 6e6);
        assertEq(account.relayNonce(), 1);
        vm.prank(RELAYER);
        vm.expectRevert(SmartAccount.InvalidNonce.selector);
        account.executeRelayed(address(usd), data, 0, closeTime, RELAYER, sig);

        sig = _relaySignature(address(usd), data, 1, closeTime);
        vm.warp(closeTime);
        vm.prank(RELAYER);
        vm.expectRevert(SmartAccount.ExpiredAuthorization.selector);
        account.executeRelayed(address(usd), data, 1, closeTime, RELAYER, sig);
    }

    function test_RelayRejectsCrossAccountAndCrossChainSignatures() public {
        bytes memory data = abi.encodeCall(IERC20.approve, (address(ctf), 6e6));
        bytes memory sig = _relaySignature(address(usd), data, 0, closeTime);
        SmartAccount second = new SmartAccountFactory().createAccount(owner);
        vm.prank(RELAYER);
        vm.expectRevert(SmartAccount.InvalidSignature.selector);
        second.executeRelayed(address(usd), data, 0, closeTime, RELAYER, sig);

        vm.chainId(block.chainid + 1);
        vm.prank(RELAYER);
        vm.expectRevert(SmartAccount.InvalidSignature.selector);
        account.executeRelayed(address(usd), data, 0, closeTime, RELAYER, sig);
    }

    function test_WhitelistRejectsSignedTransfersUnknownSpendersAndForeignMarkets() public {
        usd.mint(address(account), 6e6);
        _denied(address(usd), abi.encodeCall(IERC20.transfer, (RELAYER, 6e6)));
        _denied(address(usd), abi.encodeCall(IERC20.approve, (RELAYER, 6e6)));
        _denied(address(ctf), abi.encodeCall(IConditionalTokens.setApprovalForAll, (RELAYER, true)));
        _denied(address(ctf), _binarySplit(adapter.wcol(), bytes32(0), binaryCondition));
        _denied(address(ctf), _binarySplit(address(usd), bytes32(uint256(1)), binaryCondition));
        _denied(address(ctf), _binarySplit(address(usd), bytes32(0), keccak256("unknown-condition")));
        _denied(address(adapter), abi.encodeCall(INegRiskAdapter.splitPosition, (binaryCondition, 6e6)));
        _denied(address(adapter), abi.encodeCall(INegRiskAdapter.convertPositions, (negRiskMarket, 8, 1e6)));
        bytes32 foreignMarket = adapter.prepareMarket(0, "foreign");
        adapter.prepareQuestion(foreignMarket, "A");
        adapter.prepareQuestion(foreignMarket, "B");
        _denied(address(adapter), abi.encodeCall(INegRiskAdapter.convertPositions, (foreignMarket, 1, 1e6)));
        assertEq(account.relayNonce(), 0);
        assertEq(usd.balanceOf(address(account)), 6e6);
    }

    function test_RevertingCallDoesNotConsumeNonceAndOwnerCanInvalidate() public {
        usd.mint(address(account), 6e6);
        bytes memory data = _binarySplit(address(usd), bytes32(0), binaryCondition);
        bytes memory sig = _relaySignature(address(ctf), data, 0, closeTime);
        vm.prank(RELAYER);
        vm.expectRevert();
        account.executeRelayed(address(ctf), data, 0, closeTime, RELAYER, sig);
        assertEq(account.relayNonce(), 0);

        vm.prank(RELAYER);
        vm.expectRevert(SmartAccount.Unauthorized.selector);
        account.invalidateRelayNonce(1);
        vm.prank(owner);
        account.invalidateRelayNonce(1);
        vm.prank(RELAYER);
        vm.expectRevert(SmartAccount.InvalidNonce.selector);
        account.executeRelayed(address(ctf), data, 0, closeTime, RELAYER, sig);
        assertEq(ctf.balanceOf(address(account), yesId), 0);
        assertEq(usd.balanceOf(address(account)), 6e6);
    }

    function test_FactoryPolicyCanOnlyBeConfiguredOnce() public {
        vm.prank(RELAYER);
        vm.expectRevert(SmartAccountFactory.Unauthorized.selector);
        factory.configureExchanges(binaryExchange, negRiskExchange);
        vm.expectRevert(SmartAccountFactory.AlreadyConfigured.selector);
        factory.configureExchanges(binaryExchange, negRiskExchange);
    }

    function test_FactoryErc1271AccountTradesAndOwnerCanCancel() public {
        usd.mint(address(account), 10e6);
        usd.mint(other, 10e6);
        _relay(address(usd), abi.encodeCall(IERC20.approve, (address(binaryExchange), 10e6)));
        vm.prank(other);
        usd.approve(address(binaryExchange), 10e6);

        IDemoExchange.Order memory maker = _order(address(account), yesId, BUY, 10e6, 60, closeTime, 0, 1);
        IDemoExchange.Order memory taker = _order(other, noId, BUY, 6e6, 40, closeTime, FEE_RATE, 2);
        IDemoExchange.MakerFill[] memory fills = _oneFill(binaryExchange, maker, OWNER_KEY, 6e6, 60);
        bytes memory sig = _sign(binaryExchange, taker, OTHER_KEY);
        vm.prank(OPERATOR);
        binaryExchange.matchOrders(binaryCondition, taker, sig, fills);
        assertEq(ctf.balanceOf(address(account), yesId), 6e6);
        assertEq(ctf.balanceOf(other, noId), 6e6);
        assertEq(usd.balanceOf(address(account)), 6_400_000);
        assertEq(usd.balanceOf(FEE_RECEIVER), 72_000);

        vm.prank(owner);
        account.execute(address(binaryExchange), 0, abi.encodeCall(IDemoExchange.cancelOrder, (maker)));
        assertTrue(binaryExchange.cancelled(binaryExchange.hashOrder(maker)));
    }

    function test_ExchangeRejectsErc1271OutsideFactoryAndWrongAccountSignature() public {
        IDemoExchange.Order memory maker = _order(other, yesId, BUY, 6e6, 60, closeTime, 0, 1);
        IDemoExchange.MakerFill[] memory fills = _oneFill(binaryExchange, maker, OTHER_KEY, 6e6, 60);
        IDemoExchange.Order memory taker =
            _order(address(new UnregisteredAccount()), noId, BUY, 6e6, 40, closeTime, FEE_RATE, 2);
        vm.prank(OPERATOR);
        vm.expectRevert(DemoExchange.InvalidSignature.selector);
        binaryExchange.matchOrders(binaryCondition, taker, "", fills);

        taker.maker = address(account);
        bytes memory sig = _sign(binaryExchange, taker, OTHER_KEY);
        vm.prank(OPERATOR);
        vm.expectRevert(DemoExchange.InvalidSignature.selector);
        binaryExchange.matchOrders(binaryCondition, taker, sig, fills);
    }

    function _resolveNegRiskWinner(uint8 winner) private {
        vm.warp(closeTime + 1);
        for (uint256 i; i < negRiskRequests.length; ++i) {
            _propose(core, negRiskUma, negRiskRequests[i], i == winner ? int256(1 ether) : int256(0), PROPOSER);
        }
        vm.warp(block.timestamp + OO_LIVENESS);
        for (uint256 i; i < negRiskRequests.length; ++i) {
            negRiskUma.resolve(negRiskRequests[i]);
        }
        vm.warp(vm.getBlockTimestamp() + negRiskOperator.DELAY_PERIOD());
        negRiskOperator.finalizeEvent(negRiskMarket);
    }

    function _eventOptions() private pure returns (FixedEventRegistry.OptionInput[] memory options) {
        options = new FixedEventRegistry.OptionInput[](3);
        options[0] = FixedEventRegistry.OptionInput("Does A win?", "https://example.com/a", keccak256("A"));
        options[1] = FixedEventRegistry.OptionInput("Does B win?", "https://example.com/b", keccak256("B"));
        options[2] = FixedEventRegistry.OptionInput("Does C win?", "https://example.com/c", keccak256("C"));
    }

    function _binarySplit(address asset, bytes32 parent, bytes32 condition) private pure returns (bytes memory) {
        return abi.encodeCall(IConditionalTokens.splitPosition, (asset, parent, condition, _partition(), 6e6));
    }

    function _partition() private pure returns (uint256[] memory partition) {
        partition = new uint256[](2);
        partition[0] = 1;
        partition[1] = 2;
    }

    function _relaySignature(address target, bytes memory data, uint256 nonce, uint256 deadline)
        private
        view
        returns (bytes memory)
    {
        return _signDigest(account.hashWalletCall(target, keccak256(data), nonce, deadline, RELAYER), OWNER_KEY);
    }

    function _relay(address target, bytes memory data) private {
        uint256 nonce = account.relayNonce();
        uint256 deadline = block.timestamp + 1 hours;
        bytes memory sig = _relaySignature(target, data, nonce, deadline);
        vm.prank(RELAYER);
        account.executeRelayed(target, data, nonce, deadline, RELAYER, sig);
    }

    function _denied(address target, bytes memory data) private {
        bytes memory sig = _relaySignature(target, data, 0, closeTime);
        vm.prank(RELAYER);
        vm.expectRevert(SmartAccountFactory.DisallowedRelayCall.selector);
        account.executeRelayed(target, data, 0, closeTime, RELAYER, sig);
    }
}
