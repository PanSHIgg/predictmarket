// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

interface IDemoExchange {
    struct Order {
        uint256 salt;
        address maker;
        uint256 tokenId;
        uint8 side;
        uint256 makerAmount;
        uint256 takerAmount;
        uint256 deadline;
    }

    struct MakerFill {
        Order maker;
        bytes signature;
        uint256 shares;
        uint8 yesPriceTick;
    }

    event OrderFill(
        bytes32 indexed conditionId,
        bytes32 indexed takerOrderHash,
        bytes32 indexed makerOrderHash,
        uint8 kind,
        uint8 yesPriceTick,
        uint256 shares
    );

    function hashOrder(Order calldata order) external view returns (bytes32);

    function matchOrders(
        bytes32 conditionId,
        Order calldata taker,
        bytes calldata takerSignature,
        MakerFill[] calldata fills
    ) external;
}
