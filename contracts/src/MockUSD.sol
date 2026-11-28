// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {ERC20} from "@openzeppelin/contracts/token/ERC20/ERC20.sol";

/// @notice Test collateral, not a production stablecoin.
contract MockUSD is ERC20 {
    error InvalidMinter();
    error UnauthorizedMinter();
    error FaucetOnlyOnAnvil();
    error FaucetCooldown(uint256 nextMintAt);

    uint256 public constant FAUCET_AMOUNT = 100e6;
    uint256 public constant FAUCET_COOLDOWN = 1 hours;
    address public immutable minter;
    mapping(address account => uint256) public nextMintAt;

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

    /// @notice Fixed test funds for the calling wallet, never an arbitrary mint.
    function mintTestFunds() external {
        if (block.chainid != 31337) revert FaucetOnlyOnAnvil();
        uint256 availableAt = nextMintAt[msg.sender];
        if (block.timestamp < availableAt) revert FaucetCooldown(availableAt);
        nextMintAt[msg.sender] = block.timestamp + FAUCET_COOLDOWN;
        _mint(msg.sender, FAUCET_AMOUNT);
    }
}
