"""Verify offline EIP-712 order/wallet vectors and independently recompute settlement arithmetic."""

import json
import subprocess
from copy import deepcopy
from pathlib import Path

FIXTURES = Path(__file__).resolve().parents[1] / "spec/fixtures"
OTHER_CONTRACT = "0x0000000000000000000000000000000000009999"
BUY = 0
SELL = 1
PRICE_SCALE = 100
SIZE_STEP = 10_000
FEE_DENOMINATOR = 100_000_000


def verify(address, message, signature, mode):
    return subprocess.run(
        ["cast", "wallet", "verify", mode, "--address", address, message, signature],
        check=False, capture_output=True, text=True,
    )


def check(address, digest, signature, payload, signed_field, modified_value):
    for mode, value in (("--data", json.dumps(payload)), ("--no-hash", digest)):
        result = verify(address, value, signature, mode)
        if result.returncode != 0:
            raise SystemExit(result.stderr or result.stdout)
    for section, field, replacement in (
        ("domain", "chainId", payload["domain"]["chainId"] + 1),
        ("domain", "verifyingContract", OTHER_CONTRACT),
        ("message", signed_field, modified_value),
    ):
        variant = deepcopy(payload)
        variant[section][field] = replacement
        if verify(address, json.dumps(variant), signature, "--data").returncode == 0:
            raise SystemExit(f"Signature unexpectedly valid with modified {section}.{field}")


def integer(value, label):
    try:
        return int(value)
    except (TypeError, ValueError) as exc:
        raise SystemExit(f"{label} is not an integer: {value!r}") from exc


def order_shape(order, label):
    side = integer(order["side"], f"{label}.side")
    maker_amount = integer(order["makerAmount"], f"{label}.makerAmount")
    taker_amount = integer(order["takerAmount"], f"{label}.takerAmount")
    shares = taker_amount if side == BUY else maker_amount
    quote = maker_amount if side == BUY else taker_amount
    if shares == 0 or shares % SIZE_STEP:
        raise SystemExit(f"{label} shares are zero or not a size-step multiple")
    quote_per_tick = shares // PRICE_SCALE
    if quote_per_tick == 0 or quote % quote_per_tick:
        raise SystemExit(f"{label} quote is not exactly expressible at a whole tick")
    tick = quote // quote_per_tick
    if tick == 0 or tick >= PRICE_SCALE:
        raise SystemExit(f"{label} limit tick {tick} is outside (0, 100)")
    return shares, quote, tick


def expected_settlement(sample):
    """Recompute the fixture's MINT settlement exactly as DemoExchange does."""
    market = sample["market"]
    intent = sample["intent"]
    yes_token = integer(market["yesTokenId"], "market.yesTokenId")
    no_token = integer(market["noTokenId"], "market.noTokenId")
    fee_rate = integer(market["feeRateBps"], "market.feeRateBps")
    taker_order = intent["taker"]["order"]
    taker_token = integer(taker_order["tokenId"], "taker.tokenId")
    taker_side = integer(taker_order["side"], "taker.side")
    taker_total, _, taker_limit = order_shape(taker_order, "taker")
    if integer(taker_order["maxFeeRateBps"], "taker.maxFeeRateBps") < fee_rate:
        raise SystemExit("Taker signed maxFeeRateBps below the market fee")

    totals = {"makerQuoteAmount": 0, "takerQuoteAmount": 0, "takerFeeAmount": 0, "lockedCollateral": 0}
    filled_by_maker = 0
    for index, fill in enumerate(intent["fills"]):
        label = f"fills[{index}]"
        maker_order = fill["maker"]["order"]
        maker_token = integer(maker_order["tokenId"], f"{label}.maker.tokenId")
        maker_side = integer(maker_order["side"], f"{label}.maker.side")
        _, _, maker_limit = order_shape(maker_order, f"{label}.maker")
        shares = integer(fill["shares"], f"{label}.shares")
        yes_tick = integer(fill["yesPriceTick"], f"{label}.yesPriceTick")
        if shares == 0 or shares % SIZE_STEP or yes_tick == 0 or yes_tick >= PRICE_SCALE:
            raise SystemExit(f"{label} has invalid shares or yesPriceTick")
        if integer(fill["kind"], f"{label}.kind") != 1:
            raise SystemExit("This fixture checker expects the documented MINT kind")
        if taker_side != BUY or maker_side != BUY or taker_token == maker_token:
            raise SystemExit(f"{label} orders are not complementary MINT buy orders")
        if {taker_token, maker_token} != {yes_token, no_token}:
            raise SystemExit(f"{label} token IDs are not the market YES/NO pair")

        taker_tick = yes_tick if taker_token == yes_token else PRICE_SCALE - yes_tick
        maker_tick = yes_tick if maker_token == yes_token else PRICE_SCALE - yes_tick
        if maker_tick != maker_limit:
            raise SystemExit(f"{label} execution price does not equal maker price")
        if taker_tick > taker_limit:
            raise SystemExit(f"{label} execution price exceeds taker limit")
        if maker_tick + taker_tick != PRICE_SCALE:
            raise SystemExit(f"{label} MINT ticks do not sum to 100")

        quote_per_tick = shares // PRICE_SCALE
        taker_quote = quote_per_tick * taker_tick
        maker_quote = quote_per_tick * maker_tick
        fee = shares * fee_rate * taker_tick * (PRICE_SCALE - taker_tick) // FEE_DENOMINATOR
        totals["makerQuoteAmount"] += maker_quote
        totals["takerQuoteAmount"] += taker_quote
        totals["takerFeeAmount"] += fee
        totals["lockedCollateral"] += shares
        filled_by_maker += shares

        if maker_quote + taker_quote != shares:
            raise SystemExit(f"{label} quote allocation does not lock exactly one unit per share")
        if fee > shares * fee_rate // 40_000:
            raise SystemExit(f"{label} fee exceeds the p(1-p) <= 1/4 upper bound")

    expected = sample["expectedSettlement"]
    for field, actual in totals.items():
        wanted = integer(expected[field], f"expectedSettlement.{field}")
        if actual != wanted:
            raise SystemExit(f"expectedSettlement.{field}: fixture has {wanted}, independently computed {actual}")

    maker_status = sample["makerOrder"]
    maker_total, _, _ = order_shape(intent["fills"][0]["maker"]["order"], "maker")
    confirmed = integer(maker_status["confirmedShares"], "makerOrder.confirmedShares")
    pending = integer(maker_status["pendingShares"], "makerOrder.pendingShares")
    unmatched = integer(maker_status["unmatchedShares"], "makerOrder.unmatchedShares")
    closed = integer(maker_status["closedUnfilledShares"], "makerOrder.closedUnfilledShares")
    if confirmed != filled_by_maker:
        raise SystemExit(f"Confirmed shares {confirmed} do not equal fixture fills {filled_by_maker}")
    if unmatched + pending + confirmed + closed != maker_total:
        raise SystemExit("Maker share accounting fields do not sum to the signed order size")
    if unmatched != maker_total - confirmed - pending - closed:
        raise SystemExit("Maker unmatched remainder does not follow from signed size and fills")
    if taker_total < filled_by_maker:
        raise SystemExit("Fixture fills exceed the taker order size")
    return len(intent["fills"])


def main():
    sample = json.loads((FIXTURES / "binary-mint.json").read_text())
    intent = sample["intent"]
    orders = [intent["taker"], *(fill["maker"] for fill in intent["fills"])]
    for order in orders:
        message = {
            "types": sample["types"], "primaryType": "Order",
            "domain": dict(sample["market"]["signingDomain"]), "message": order["order"],
        }
        check(
            order["order"]["maker"], order["orderHash"], order["signature"], message,
            "maxFeeRateBps", order["order"]["maxFeeRateBps"] + 1,
        )

    fill_count = expected_settlement(sample)

    wallet = json.loads((FIXTURES / "wallet-call.json").read_text())
    data_hash = subprocess.check_output(["cast", "keccak", wallet["data"]], text=True).strip()
    if data_hash != wallet["message"]["dataHash"]:
        raise SystemExit("WalletCall payload does not match dataHash")
    message = {key: wallet[key] for key in ("types", "domain", "message")}
    message["primaryType"] = "WalletCall"
    check(wallet["owner"], wallet["authorizationHash"], wallet["signature"], message, "relayer", OTHER_CONTRACT)
    print(
        f"Verified {len(orders)} v2 orders, {fill_count} independent MINT settlement fill, "
        "maker remainder and 1 WalletCall"
    )


if __name__ == "__main__":
    main()
