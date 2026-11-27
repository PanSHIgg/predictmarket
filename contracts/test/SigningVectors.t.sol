// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {stdJson} from "forge-std/StdJson.sol";
import {ECDSA} from "@openzeppelin/contracts/utils/cryptography/ECDSA.sol";
import {IERC1271} from "@openzeppelin/contracts/interfaces/IERC1271.sol";
import {BinaryMarketRegistry} from "../src/BinaryMarketRegistry.sol";
import {DemoExchange} from "../src/DemoExchange.sol";
import {MockUSD} from "../src/MockUSD.sol";
import {SmartAccount} from "../src/SmartAccount.sol";
import {IConditionalTokens} from "../src/ctf/IConditionalTokens.sol";
import {IDemoExchange} from "../src/interfaces/IDemoExchange.sol";
import {ISmartAccountRegistry} from "../src/interfaces/ISmartAccountRegistry.sol";
import {UmaIntegration} from "./helpers/UmaIntegration.sol";

contract SigningVectorsTest is UmaIntegration {
    using stdJson for string;

    function test_CastOrderVectorsMatchSolidityDigest() public {
        string memory json = _fixture("binary-mint.json");
        vm.chainId(json.readUint(".market.signingDomain.chainId"));
        address verifyingContract = json.readAddress(".market.signingDomain.verifyingContract");
        IConditionalTokens ctf = IConditionalTokens(deployCode("ConditionalTokens.sol:ConditionalTokens"));
        MockUSD usd = new MockUSD(address(this));
        UmaCore memory core = _deployUmaCore(address(usd));
        BinaryStack memory stack = _deployBinaryStack(core, ctf, usd, address(this));
        BinaryMarketRegistry oracle = stack.registry;
        DemoExchange template =
            new DemoExchange(oracle, address(this), address(this), ISmartAccountRegistry(address(0)));
        vm.etch(verifyingContract, address(template).code);

        _assertOrder(json, ".intent.taker", DemoExchange(verifyingContract));
        _assertOrder(json, ".intent.fills[0].maker", DemoExchange(verifyingContract));
    }

    function test_CastWalletVectorMatchesSolidityDigestAndErc1271() public {
        string memory json = _fixture("wallet-call.json");
        vm.chainId(json.readUint(".domain.chainId"));
        address verifyingContract = json.readAddress(".domain.verifyingContract");
        SmartAccount template = new SmartAccount(json.readAddress(".owner"));
        vm.etch(verifyingContract, address(template).code);
        SmartAccount sample = SmartAccount(payable(verifyingContract));

        bytes32 dataHash = keccak256(json.readBytes(".data"));
        assertEq(dataHash, json.readBytes32(".message.dataHash"));
        bytes32 digest = sample.hashWalletCall(
            json.readAddress(".message.target"),
            dataHash,
            vm.parseUint(json.readString(".message.nonce")),
            vm.parseUint(json.readString(".message.deadline")),
            json.readAddress(".message.relayer")
        );
        assertEq(digest, json.readBytes32(".authorizationHash"));
        assertEq(sample.isValidSignature(digest, json.readBytes(".signature")), IERC1271.isValidSignature.selector);
    }

    function _assertOrder(string memory json, string memory path, DemoExchange exchange) private view {
        string memory prefix = string.concat(path, ".order.");
        IDemoExchange.Order memory order;
        order.salt = vm.parseUint(json.readString(string.concat(prefix, "salt")));
        order.maker = json.readAddress(string.concat(prefix, "maker"));
        order.tokenId = vm.parseUint(json.readString(string.concat(prefix, "tokenId")));
        order.side = uint8(json.readUint(string.concat(prefix, "side")));
        order.makerAmount = vm.parseUint(json.readString(string.concat(prefix, "makerAmount")));
        order.takerAmount = vm.parseUint(json.readString(string.concat(prefix, "takerAmount")));
        order.deadline = vm.parseUint(json.readString(string.concat(prefix, "deadline")));
        order.maxFeeRateBps = uint16(json.readUint(string.concat(prefix, "maxFeeRateBps")));
        bytes32 digest = exchange.hashOrder(order);
        assertEq(digest, json.readBytes32(string.concat(path, ".orderHash")));
        assertEq(ECDSA.recover(digest, json.readBytes(string.concat(path, ".signature"))), order.maker);
    }

    function _fixture(string memory filename) private view returns (string memory) {
        return vm.readFile(string.concat(vm.projectRoot(), "/../spec/fixtures/", filename));
    }
}
