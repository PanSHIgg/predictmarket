// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {Test} from "forge-std/Test.sol";
import {UmaAncillaryData} from "../src/uma/UmaAncillaryData.sol";

contract AncillaryHarness {
    function binary(bytes32 key, string memory question, string memory source, bytes32 rules, uint64 closeTime)
        external
        pure
        returns (bytes memory)
    {
        return UmaAncillaryData.binaryMarket(key, question, source, rules, closeTime);
    }
}

contract UmaAncillaryDataTest is Test {
    AncillaryHarness private harness = new AncillaryHarness();
    bytes32 private constant KEY = keccak256("market");
    bytes32 private constant RULES = keccak256("rules");

    function test_RejectsControlCharactersAndReservedStructuralMarkers() public {
        vm.expectRevert(UmaAncillaryData.InvalidAncillaryInput.selector);
        harness.binary(KEY, string(abi.encodePacked("bad", bytes1(0x0a))), "https://example.com", RULES, 1);
        vm.expectRevert(UmaAncillaryData.InvalidAncillaryInput.selector);
        harness.binary(KEY, "bad", string(abi.encodePacked("https://x", bytes1(0))), RULES, 1);

        string[11] memory reserved = [
            "q:",
            "title:",
            "description:",
            "res_data",
            "p1:",
            "p2:",
            "p3:",
            "p4:",
            "earlyExpiration:",
            "initializer:",
            "ooRequester:"
        ];
        for (uint256 i; i < reserved.length; ++i) {
            vm.expectRevert(UmaAncillaryData.InvalidAncillaryInput.selector);
            harness.binary(KEY, string.concat("injected ", reserved[i], " text"), "https://example.com", RULES, 1);
        }
    }

    function test_EnforcesExactAdapterAwareLengthBoundary() public {
        uint256 low;
        uint256 high = 9000;
        while (low < high) {
            uint256 mid = (low + high + 1) / 2;
            if (_accepted(mid)) low = mid;
            else high = mid - 1;
        }
        bytes memory data = harness.binary(KEY, _filler(low), "https://example.com", RULES, 1);
        assertEq(data.length, UmaAncillaryData.MAX_REGISTRY_ANCILLARY_DATA);
        assertEq(UmaAncillaryData.MAX_REGISTRY_ANCILLARY_DATA, 8086);
        assertFalse(_accepted(low + 1));
        vm.expectRevert(UmaAncillaryData.AncillaryDataTooLong.selector);
        harness.binary(KEY, _filler(low + 1), "https://example.com", RULES, 1);
    }

    function test_ValidUtf8AndOrdinaryPunctuationRemainAccepted() public view {
        bytes memory data = harness.binary(
            KEY,
            unicode"Will candidate A win the 2026 election?",
            "https://example.com/source?x=1,y=2",
            RULES,
            1_800_000_000
        );
        assertTrue(data.length > 100);
        assertTrue(data.length <= UmaAncillaryData.MAX_REGISTRY_ANCILLARY_DATA);
    }

    function _accepted(uint256 questionLength) private view returns (bool) {
        try harness.binary(KEY, _filler(questionLength), "https://example.com", RULES, 1) returns (bytes memory) {
            return true;
        } catch {
            return false;
        }
    }

    function _filler(uint256 length) private pure returns (string memory) {
        bytes memory raw = new bytes(length);
        for (uint256 i; i < length; ++i) {
            raw[i] = "a";
        }
        return string(raw);
    }
}
