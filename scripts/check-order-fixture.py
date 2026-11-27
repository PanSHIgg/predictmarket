"""Verify the offline EIP-712 and settlement handoff sample with Linux Cast."""

import json
import subprocess
from pathlib import Path

FIXTURE = Path(__file__).resolve().parents[1] / "spec/fixtures/binary-mint.json"


def verify(address, message, signature, mode):
    return subprocess.run(
        ["cast", "wallet", "verify", mode, "--address", address, message, signature],
        check=False, capture_output=True, text=True,
    )


def main():
    sample = json.loads(FIXTURE.read_text())
    intent = sample["intent"]
    orders = [intent["taker"], *(fill["maker"] for fill in intent["fills"])]
    for order in orders:
        message = {
            "types": sample["types"], "primaryType": "Order",
            "domain": dict(sample["market"]["signingDomain"]), "message": order["order"],
        }
        address, signature = order["order"]["maker"], order["signature"]
        for mode, payload in (("--data", json.dumps(message)), ("--no-hash", order["orderHash"])):
            result = verify(address, payload, signature, mode)
            if result.returncode != 0:
                raise SystemExit(result.stderr or result.stdout)
        message["domain"]["chainId"] += 1
        if verify(address, json.dumps(message), signature, "--data").returncode == 0:
            raise SystemExit("Signature unexpectedly valid on a different chain")
    print(f"Verified {len(orders)} order hashes, signatures, and cross-chain rejection")


if __name__ == "__main__":
    main()
