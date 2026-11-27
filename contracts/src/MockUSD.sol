// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {ERC20} from "@openzeppelin/contracts/token/ERC20/ERC20.sol";

/// @notice Test collateral, not a production stablecoin.
contract MockUSD is ERC20 {
    error InvalidMinter();
    error UnauthorizedMinter();

    address public immutable minter;

    constructor(address minter_) ERC20("Mock USD", "MockUSD") {
        if (minter_ == address(0)) revert InvalidMinter();
        minter = minter_;
    }

    function decimals() public pure override returns (uint8) {
        return 6;
    }

    function mint(address to, uint256 amount) external {
        if (msg.sender != minter) revert UnauthorizedMinter();
        _mint(to, amount);
    }
}
