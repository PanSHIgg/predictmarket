// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {DemoExchange} from "../../src/DemoExchange.sol";
import {IDemoExchange} from "../../src/interfaces/IDemoExchange.sol";
import {UmaIntegration} from "./UmaIntegration.sol";

abstract contract OrderTest is UmaIntegration {
    uint8 internal constant BUY = 0;
    uint8 internal constant SELL = 1;

    function _order(
        address maker,
        uint256 tokenId,
        uint8 side,
        uint256 shares,
        uint8 tick,
        uint256 deadline,
        uint16 maxFeeRateBps,
        uint256 salt
    ) internal pure returns (IDemoExchange.Order memory) {
        uint256 quote = shares * tick / 100;
        return IDemoExchange.Order(
            salt,
            maker,
            tokenId,
            side,
            side == BUY ? quote : shares,
            side == BUY ? shares : quote,
            deadline,
            maxFeeRateBps
        );
    }

    function _sign(DemoExchange exchange, IDemoExchange.Order memory order, uint256 pk)
        internal
        view
        returns (bytes memory)
    {
        return _signDigest(exchange.hashOrder(order), pk);
    }

    function _signDigest(bytes32 digest, uint256 pk) internal view returns (bytes memory) {
        (uint8 v, bytes32 r, bytes32 s) = vm.sign(pk, digest);
        return abi.encodePacked(r, s, v);
    }

    function _oneFill(
        DemoExchange exchange,
        IDemoExchange.Order memory maker,
        uint256 pk,
        uint256 shares,
        uint8 yesPriceTick
    ) internal view returns (IDemoExchange.MakerFill[] memory fills) {
        fills = new IDemoExchange.MakerFill[](1);
        fills[0] = IDemoExchange.MakerFill(maker, _sign(exchange, maker, pk), shares, yesPriceTick);
    }
}
