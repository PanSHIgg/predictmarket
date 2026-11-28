// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {Strings} from "@openzeppelin/contracts/utils/Strings.sol";

/// @notice Builds plaintext UMIP-107/Polymarket ancillary data consumed by UMA voters.
/// @dev There is no lossless escaping convention for this plaintext format, so registry-owned free-text fields are
/// validated instead. Validation is intentionally case-sensitive because the UMIP/Polymarket keys themselves are
/// case-sensitive. The scan is O(length × constant key count) and runs once at market creation, not on a hot path.
library UmaAncillaryData {
    error InvalidAncillaryInput();
    error AncillaryDataTooLong();

    // OO V2 accepts at most 8139 bytes after the requester appends `,initializer:<40 hex>` (53 bytes).
    uint256 internal constant MAX_ADAPTER_ANCILLARY_DATA = 8139;
    uint256 internal constant INITIALIZER_SUFFIX_LENGTH = 53;
    uint256 internal constant MAX_REGISTRY_ANCILLARY_DATA = MAX_ADAPTER_ANCILLARY_DATA - INITIALIZER_SUFFIX_LENGTH;

    function binaryMarket(
        bytes32 marketKey,
        string memory question,
        string memory resolutionSource,
        bytes32 rulesHash,
        uint64 closeTime
    ) internal pure returns (bytes memory data) {
        _validateFreeText(question);
        _validateFreeText(resolutionSource);
        data = bytes(
            string.concat(
                "q: title: ",
                question,
                ", description: Market key ",
                Strings.toHexString(uint256(marketKey), 32),
                ". Resolve Yes only if the referenced event occurred according to the market rules; otherwise resolve No. ",
                "Rules hash: ",
                Strings.toHexString(uint256(rulesHash), 32),
                ". Resolution source: ",
                resolutionSource,
                ". Result evaluation time: at or after Unix timestamp ",
                Strings.toString(uint256(closeTime)),
                " UTC. Proposals before that time are not accepted. ",
                "res_data: p1: 0, p2: 1, p3: 0.5. Where p1 corresponds to No, p2 to Yes, p3 to unknown/50-50"
            )
        );
        _validateLength(data);
    }

    function negRiskOption(
        bytes32 eventKey,
        uint8 optionIndex,
        string memory question,
        string memory resolutionSource,
        bytes32 eventRulesHash,
        bytes32 optionRulesHash,
        uint64 closeTime
    ) internal pure returns (bytes memory data) {
        _validateFreeText(question);
        _validateFreeText(resolutionSource);
        data = bytes(
            string.concat(
                "q: title: ",
                question,
                ", description: Event key ",
                Strings.toHexString(uint256(eventKey), 32),
                ", option index ",
                Strings.toString(optionIndex),
                ". Resolve Yes only if this option is the single winner of the mutually exclusive fixed-option event; ",
                "otherwise resolve No. Event rules hash: ",
                Strings.toHexString(uint256(eventRulesHash), 32),
                ". Option rules hash: ",
                Strings.toHexString(uint256(optionRulesHash), 32),
                ". Resolution source: ",
                resolutionSource,
                ". Result evaluation time: at or after Unix timestamp ",
                Strings.toString(uint256(closeTime)),
                " UTC. Proposals before that time are not accepted. ",
                "res_data: p1: 0, p2: 1, p3: 0.5. Where p1 corresponds to No, p2 to Yes, ",
                "and p3 means unknown and requires a new request without paying out"
            )
        );
        _validateLength(data);
    }

    function _validateLength(bytes memory data) private pure {
        if (data.length > MAX_REGISTRY_ANCILLARY_DATA) revert AncillaryDataTooLong();
    }

    function _validateFreeText(string memory value) private pure {
        bytes memory raw = bytes(value);
        for (uint256 i; i < raw.length; ++i) {
            // Reject all ASCII control characters (including NUL/CR/LF/TAB) and DEL. UTF-8 bytes >= 0x80 are allowed.
            if (uint8(raw[i]) < 0x20 || raw[i] == 0x7f) revert InvalidAncillaryInput();
        }
        // Structural keys whose injection could duplicate or override the generated UMIP/Polymarket dictionary.
        if (
            _contains(raw, "q:") || _contains(raw, "title:") || _contains(raw, "description:")
                || _contains(raw, "res_data") || _contains(raw, "p1:") || _contains(raw, "p2:") || _contains(raw, "p3:")
                || _contains(raw, "p4:") || _contains(raw, "earlyExpiration:") || _contains(raw, "initializer:")
                || _contains(raw, "ooRequester:")
        ) revert InvalidAncillaryInput();
    }

    function _contains(bytes memory haystack, bytes memory needle) private pure returns (bool) {
        if (needle.length > haystack.length) return false;
        for (uint256 start; start <= haystack.length - needle.length; ++start) {
            bool matches = true;
            for (uint256 j; j < needle.length; ++j) {
                if (haystack[start + j] != needle[j]) {
                    matches = false;
                    break;
                }
            }
            if (matches) return true;
        }
        return false;
    }
}
