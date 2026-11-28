// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {Test} from "forge-std/Test.sol";
import {MockUSD} from "../src/MockUSD.sol";

contract MockUSDTest is Test {
    function testFaucetFundsCallerOnlyAndEnforcesChainAndCooldown() public {
        MockUSD usd = new MockUSD(address(this));
        address alice = makeAddr("alice");
        address bob = makeAddr("bob");

        vm.chainId(1);
        vm.expectRevert(MockUSD.FaucetOnlyOnAnvil.selector);
        vm.prank(alice);
        usd.mintTestFunds();

        vm.chainId(31337);
        vm.prank(alice);
        usd.mintTestFunds();
        assertEq(usd.balanceOf(alice), 100e6);
        assertEq(usd.balanceOf(bob), 0);

        uint256 availableAt = usd.nextMintAt(alice);
        vm.expectRevert(abi.encodeWithSelector(MockUSD.FaucetCooldown.selector, availableAt));
        vm.prank(alice);
        usd.mintTestFunds();

        vm.warp(availableAt);
        vm.prank(alice);
        usd.mintTestFunds();
        assertEq(usd.balanceOf(alice), 200e6);

        vm.expectRevert(MockUSD.UnauthorizedMinter.selector);
        vm.prank(alice);
        usd.mint(bob, 10e6);
        usd.mint(bob, 10e6);
        assertEq(usd.balanceOf(bob), 10e6);
    }
}
