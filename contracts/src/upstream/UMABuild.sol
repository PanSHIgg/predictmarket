// SPDX-License-Identifier: MIT
pragma solidity 0.8.16;

// Compile the pinned UMA oracle stack separately from the Solidity 0.8.34 project contracts.
import "uma-protocol/common/implementation/AddressWhitelist.sol";
import "uma-protocol/common/implementation/AncillaryData.sol";
import "uma-protocol/common/implementation/ExpandedERC20.sol";
import "uma-protocol/common/implementation/FixedPoint.sol";
import "uma-protocol/common/implementation/Lockable.sol";
import "uma-protocol/common/implementation/MultiCaller.sol";
import "uma-protocol/common/implementation/MultiRole.sol";
import "uma-protocol/common/implementation/Testable.sol";
import "uma-protocol/common/implementation/Timer.sol";
import "uma-protocol/common/implementation/Withdrawable.sol";
import "uma-protocol/data-verification-mechanism/implementation/AdminIdentifierLib.sol";
import "uma-protocol/data-verification-mechanism/implementation/Constants.sol";
import "uma-protocol/data-verification-mechanism/implementation/Finder.sol";
import "uma-protocol/data-verification-mechanism/implementation/FixedSlashSlashingLibrary.sol";
import "uma-protocol/data-verification-mechanism/implementation/GovernorV2.sol";
import "uma-protocol/data-verification-mechanism/implementation/IdentifierWhitelist.sol";
import "uma-protocol/data-verification-mechanism/implementation/Registry.sol";
import "uma-protocol/data-verification-mechanism/implementation/ResultComputationV2.sol";
import "uma-protocol/data-verification-mechanism/implementation/Staker.sol";
import "uma-protocol/data-verification-mechanism/implementation/Store.sol";
import "uma-protocol/data-verification-mechanism/implementation/VoteTiming.sol";
import "uma-protocol/data-verification-mechanism/implementation/VotingToken.sol";
import "uma-protocol/data-verification-mechanism/implementation/VotingV2.sol";
import "uma-protocol/optimistic-oracle-v2/implementation/OptimisticOracleV2.sol";
