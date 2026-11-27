// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

interface ISmartAccountRegistry {
    function isAccount(address account) external view returns (bool);
}
