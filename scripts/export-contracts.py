"""Export build ABIs and, optionally, a validated manifest from a local DeployDemo broadcast."""

import argparse
import json
import os
import re
import shutil
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
ZERO_ADDRESS = "0x" + "0" * 40

# Runtime contract surface consumed by the backend, frontend, keepers and local voter automation.
# Deployment-only UMA internals (Finder/Store/whitelists/Registry/slashing library) are recorded
# in deployment.json but their ABIs are not needed by those consumers.
CONTRACTS = (
    "ConditionalTokens",
    "NegRiskAdapter",
    "WrappedCollateral",
    "MockUSD",
    "BinaryMarketRegistry",
    "FixedEventRegistry",
    "MarketUmaCtfAdapter",
    "NegRiskEventOperator",
    "DemoExchange",
    "SmartAccountFactory",
    "SmartAccount",
    "OptimisticOracleV2",
    "VotingV2",
    "VotingToken",
)

SINGLETON_DEPLOYMENTS = (
    "ConditionalTokens",
    "MockUSD",
    "NegRiskAdapter",
    "Finder",
    "Registry",
    "VotingToken",
    "IdentifierWhitelist",
    "AddressWhitelist",
    "Store",
    "FixedSlashSlashingLibrary",
    "VotingV2",
    "OptimisticOracleV2",
    "NegRiskEventOperator",
    "BinaryMarketRegistry",
    "FixedEventRegistry",
    "SmartAccountFactory",
)


def executable(name):
    found = shutil.which(name)
    if found:
        return found
    fallback = Path("/root/.foundry/bin") / name
    return str(fallback) if fallback.exists() else name


CAST = executable("cast")


def read_json(path):
    return json.loads(path.read_text(encoding="utf-8"))


def write_json(path, value):
    path.write_text(json.dumps(value, indent=2) + "\n", encoding="utf-8")


def first_address(value):
    match = re.search(r"0x[0-9a-fA-F]{40}", value)
    if not match:
        raise ValueError(f"Expected an address in Cast output: {value!r}")
    return match.group(0)


def first_uint(value):
    match = re.search(r"\d+", value)
    if not match:
        raise ValueError(f"Expected a decimal integer in Cast output: {value!r}")
    return int(match.group(0))


def cast_call(rpc_url, contract, signature, *args):
    output = subprocess.check_output(
        [CAST, "call", "--rpc-url", rpc_url, contract, signature, *map(str, args)], text=True,
    ).strip()
    return output


def chain_address(rpc_url, contract, signature, *args):
    return first_address(cast_call(rpc_url, contract, signature, *args))


def chain_uint(rpc_url, contract, signature, *args):
    return first_uint(cast_call(rpc_url, contract, signature, *args))


def chain_bool(rpc_url, contract, signature, *args):
    return cast_call(rpc_url, contract, signature, *args).strip().lower() in ("true", "1")


def normalize_address(value, label):
    if not isinstance(value, str) or not re.fullmatch(r"0x[0-9a-fA-F]{40}", value):
        raise ValueError(f"Invalid {label} address: {value!r}")
    return value.lower()


def same_address(left, right):
    return str(left).lower() == str(right).lower()


def require(condition, message):
    if not condition:
        raise ValueError(message)


def local_manifest(broadcast, rpc_url, deployer, uma_admin):
    if str(broadcast.get("chain")) != "31337" or broadcast.get("pending"):
        raise ValueError("Expected a finished DeployDemo broadcast on chain 31337")

    receipts = {r["transactionHash"].lower(): r for r in broadcast["receipts"]}
    deployed_at_block = min(int(str(r["blockNumber"]), 0) for r in broadcast["receipts"])
    deployments = {}
    for txn in broadcast["transactions"]:
        receipt = receipts.get((txn.get("hash") or "").lower())
        if not receipt or int(str(receipt.get("status", "0")), 0) != 1:
            raise ValueError(f"Missing or failed receipt for {txn.get('contractName')}")
        if txn["transactionType"] == "CREATE":
            name, address = txn.get("contractName"), txn.get("contractAddress")
            if not name or not address:
                raise ValueError(f"Unclassified contract creation in broadcast transaction {txn.get('hash')}")
            receipt_address = receipt.get("contractAddress")
            if not receipt_address or receipt_address.lower() != address.lower():
                raise ValueError(f"Mismatched creation receipt for {name}")
            deployments.setdefault(name, []).append(address)

    def created(name):
        try:
            (address,) = deployments[name]
        except (KeyError, ValueError) as exc:
            raise ValueError(f"Expected exactly one {name} deployment") from exc
        return address

    for name in SINGLETON_DEPLOYMENTS:
        created(name)
    for name in ("DemoExchange", "MarketUmaCtfAdapter"):
        if len(deployments.get(name, [])) != 2:
            raise ValueError(f"Expected exactly two {name} deployments")

    deployer = normalize_address(deployer, "deployer")
    uma_admin = normalize_address(uma_admin, "uma admin")
    require(deployer != uma_admin, "Deployer and umaAdmin must be distinct")
    ctf = created("ConditionalTokens")
    usd = created("MockUSD")
    finder = created("Finder")
    uma_registry = created("Registry")
    voting_token = created("VotingToken")
    identifier_whitelist = created("IdentifierWhitelist")
    collateral_whitelist = created("AddressWhitelist")
    neg_risk_adapter = created("NegRiskAdapter")
    neg_risk_operator = created("NegRiskEventOperator")
    binary_registry = created("BinaryMarketRegistry")
    fixed_registry = created("FixedEventRegistry")
    factory = created("SmartAccountFactory")
    oo = created("OptimisticOracleV2")
    voting = created("VotingV2")
    store = created("Store")

    wrapped = broadcast["returns"]["wrappedCollateral"]["value"]
    if not isinstance(wrapped, str) or len(wrapped) != 42 or not wrapped.startswith("0x") or not int(wrapped, 16):
        raise ValueError("Missing wrapped collateral from DeployDemo return value")

    # Do not trust deployment order for duplicated contracts. Classify them by chain-visible immutables.
    binary_exchange = neg_risk_exchange = None
    for exchange in deployments["DemoExchange"]:
        adapter = chain_address(rpc_url, exchange, "negRiskAdapter()(address)")
        registry = chain_address(rpc_url, exchange, "marketRegistry()(address)")
        position_collateral = chain_address(rpc_url, exchange, "positionCollateral()(address)")
        if same_address(adapter, ZERO_ADDRESS):
            require(binary_exchange is None, "More than one exchange has a zero NegRisk adapter immutable")
            require(same_address(registry, binary_registry), "Binary exchange does not point at BinaryMarketRegistry")
            require(same_address(position_collateral, usd), "Binary position collateral is not MockUSD")
            binary_exchange = exchange
        else:
            require(same_address(adapter, neg_risk_adapter), "Exchange references an unknown NegRisk adapter")
            require(neg_risk_exchange is None, "More than one exchange references the NegRisk adapter")
            require(same_address(registry, fixed_registry), "NegRisk exchange does not point at FixedEventRegistry")
            require(same_address(position_collateral, wrapped), "NegRisk position collateral is not WrappedCollateral")
            neg_risk_exchange = exchange
    require(binary_exchange and neg_risk_exchange, "Could not classify both exchange profiles on-chain")

    binary_uma = neg_risk_uma = None
    for adapter in deployments["MarketUmaCtfAdapter"]:
        target = chain_address(rpc_url, adapter, "ctf()(address)")
        oracle = chain_address(rpc_url, adapter, "optimisticOracle()(address)")
        negative_risk = chain_bool(rpc_url, adapter, "negativeRisk()(bool)")
        require(same_address(oracle, oo), "MarketUmaCtfAdapter references an unexpected OptimisticOracleV2")
        if same_address(target, ctf):
            require(binary_uma is None and not negative_risk, "Unexpected binary UMA adapter profile")
            binary_uma = adapter
        elif same_address(target, neg_risk_operator):
            require(neg_risk_uma is None and negative_risk, "Unexpected NegRisk UMA adapter profile")
            neg_risk_uma = adapter
        else:
            raise ValueError(f"MarketUmaCtfAdapter {adapter} targets unexpected CTF/operator {target}")
    require(binary_uma and neg_risk_uma, "Could not classify both market UMA profiles on-chain")

    require(same_address(chain_address(rpc_url, binary_registry, "umaCtfAdapter()(address)"), binary_uma),
            "Binary registry does not reference the binary UmaCtfAdapter")
    require(same_address(chain_address(rpc_url, binary_registry, "ctf()(address)"), ctf),
            "Binary registry CTF mismatch")
    require(same_address(chain_address(rpc_url, binary_registry, "collateral()(address)"), usd),
            "Binary registry collateral mismatch")
    require(same_address(chain_address(rpc_url, binary_registry, "negRiskAdapter()(address)"), ZERO_ADDRESS),
            "Binary registry unexpectedly exposes a NegRisk adapter")

    require(same_address(chain_address(rpc_url, fixed_registry, "umaCtfAdapter()(address)"), neg_risk_uma),
            "Fixed-event registry does not reference the NegRisk UmaCtfAdapter")
    require(same_address(chain_address(rpc_url, fixed_registry, "negRiskAdapter()(address)"), neg_risk_adapter),
            "Fixed-event registry NegRisk adapter mismatch")
    require(same_address(chain_address(rpc_url, fixed_registry, "negRiskOperator()(address)"), neg_risk_operator),
            "Fixed-event registry NegRisk operator mismatch")
    require(same_address(chain_address(rpc_url, fixed_registry, "ctf()(address)"), ctf),
            "Fixed-event registry CTF mismatch")
    require(same_address(chain_address(rpc_url, fixed_registry, "collateral()(address)"), usd),
            "Fixed-event registry collateral mismatch")

    require(same_address(chain_address(rpc_url, neg_risk_adapter, "ctf()(address)"), ctf),
            "NegRisk adapter CTF mismatch")
    require(same_address(chain_address(rpc_url, neg_risk_adapter, "col()(address)"), usd),
            "NegRisk adapter collateral mismatch")
    require(same_address(chain_address(rpc_url, neg_risk_adapter, "wcol()(address)"), wrapped),
            "NegRisk adapter wrapped collateral mismatch")
    require(same_address(chain_address(rpc_url, neg_risk_operator, "nrAdapter()(address)"), neg_risk_adapter),
            "NegRisk operator adapter mismatch")
    require(same_address(chain_address(rpc_url, neg_risk_operator, "oracle()(address)"), neg_risk_uma),
            "NegRisk operator oracle mismatch")
    require(same_address(chain_address(rpc_url, neg_risk_operator, "registry()(address)"), fixed_registry),
            "NegRisk operator registry mismatch")
    require(same_address(chain_address(rpc_url, factory, "binaryExchange()(address)"), binary_exchange),
            "Smart-account factory binary exchange mismatch")
    require(same_address(chain_address(rpc_url, factory, "negRiskExchange()(address)"), neg_risk_exchange),
            "Smart-account factory NegRisk exchange mismatch")

    # Production-shaped local permission matrix. umaAdmin is the local stand-in for UMA governance / the
    # Polymarket operational multisig boundary; the deployment EOA must retain no durable oracle privilege.
    require(same_address(chain_address(rpc_url, finder, "owner()(address)"), uma_admin), "Finder owner mismatch")
    require(same_address(chain_address(rpc_url, voting, "owner()(address)"), uma_admin), "VotingV2 owner mismatch")
    require(same_address(chain_address(rpc_url, identifier_whitelist, "owner()(address)"), uma_admin),
            "IdentifierWhitelist owner mismatch")
    require(same_address(chain_address(rpc_url, collateral_whitelist, "owner()(address)"), uma_admin),
            "CollateralWhitelist owner mismatch")
    require(same_address(chain_address(rpc_url, uma_registry, "getMember(uint256)(address)", 0), uma_admin),
            "UMA Registry owner mismatch")
    require(same_address(chain_address(rpc_url, store, "getMember(uint256)(address)", 0), uma_admin),
            "Store owner mismatch")
    require(same_address(chain_address(rpc_url, store, "getMember(uint256)(address)", 1), uma_admin),
            "Store withdrawer mismatch")
    require(same_address(chain_address(rpc_url, voting_token, "getMember(uint256)(address)", 0), uma_admin),
            "VotingToken owner mismatch")
    require(not chain_bool(rpc_url, uma_registry, "holdsRole(uint256,address)(bool)", 1, deployer),
            "Deployer retained UMA Registry ContractCreator")
    require(not chain_bool(rpc_url, voting_token, "holdsRole(uint256,address)(bool)", 1, deployer),
            "Deployer retained VotingToken minter")
    require(chain_bool(rpc_url, voting_token, "holdsRole(uint256,address)(bool)", 1, voting),
            "VotingV2 is not the VotingToken emission minter")
    require(chain_uint(rpc_url, voting_token, "balanceOf(address)(uint256)", deployer) == 0,
            "Deployer retained unstaked voting tokens")
    require(chain_uint(rpc_url, voting_token, "totalSupply()(uint256)") == 300 * 10**18,
            "Initial VotingToken supply is not exactly the three-voter stake")
    require(chain_uint(rpc_url, voting, "cumulativeStake()(uint256)") == 300 * 10**18,
            "VotingV2 cumulative stake mismatch")
    require(chain_uint(rpc_url, voting, "gat()(uint128)") == 150 * 10**18, "VotingV2 GAT mismatch")
    require(chain_uint(rpc_url, voting, "spat()(uint64)") == 5 * 10**17, "VotingV2 SPAT mismatch")

    require(same_address(chain_address(rpc_url, binary_uma, "emergencyAdmin()(address)"), uma_admin),
            "Binary UMA adapter emergency admin mismatch")
    require(same_address(chain_address(rpc_url, neg_risk_uma, "emergencyAdmin()(address)"), ZERO_ADDRESS),
            "NegRisk UMA adapter has per-option emergency authority")
    require(same_address(chain_address(rpc_url, neg_risk_operator, "emergencyAdmin()(address)"), uma_admin),
            "NegRisk operator emergency admin mismatch")
    require(not chain_bool(rpc_url, neg_risk_adapter, "isAdmin(address)(bool)", deployer),
            "Deployer retained NegRisk adapter admin")

    reward = chain_uint(rpc_url, binary_registry, "reward()(uint256)")
    proposal_bond = chain_uint(rpc_url, binary_registry, "proposalBond()(uint256)")
    liveness = chain_uint(rpc_url, binary_registry, "liveness()(uint256)")
    require(reward == chain_uint(rpc_url, fixed_registry, "reward()(uint256)"), "Registry reward mismatch")
    require(proposal_bond == chain_uint(rpc_url, fixed_registry, "proposalBond()(uint256)"),
            "Registry proposal bond mismatch")
    require(liveness == chain_uint(rpc_url, fixed_registry, "liveness()(uint256)"), "Registry liveness mismatch")
    final_fee = chain_uint(rpc_url, store, "finalFees(address)(uint256)", usd)
    round_id = chain_uint(rpc_url, voting, "getCurrentRoundId()(uint32)")
    round_end = chain_uint(rpc_url, voting, "getRoundEndTime(uint256)(uint256)", round_id)
    next_round_end = chain_uint(rpc_url, voting, "getRoundEndTime(uint256)(uint256)", round_id + 1)
    require(next_round_end > round_end and (next_round_end - round_end) % 2 == 0,
            "Could not derive VotingV2 phase length")
    phase_length = (next_round_end - round_end) // 2
    neg_risk_delay = chain_uint(rpc_url, neg_risk_operator, "DELAY_PERIOD()(uint256)")
    neg_risk_emergency_delay = chain_uint(rpc_url, neg_risk_operator, "EMERGENCY_SAFETY_PERIOD()(uint256)")
    require(neg_risk_delay > 0 and neg_risk_emergency_delay >= 2 * 86_400, "Unsafe NegRisk finalization delays")

    return {
        "chainId": 31337,
        "deployedAtBlock": deployed_at_block,
        "smartAccountFactory": factory,
        "uma": {
            "finder": created("Finder"),
            "registry": created("Registry"),
            "votingToken": created("VotingToken"),
            "identifierWhitelist": created("IdentifierWhitelist"),
            "collateralWhitelist": created("AddressWhitelist"),
            "store": store,
            "slashingLibrary": created("FixedSlashSlashingLibrary"),
            "voting": voting,
            "optimisticOracle": oo,
            "parameters": {
                "reward": str(reward),
                "proposalBond": str(proposal_bond),
                "finalFee": str(final_fee),
                "livenessSeconds": liveness,
                "votingPhaseSeconds": phase_length,
                "negRiskDelaySeconds": neg_risk_delay,
                "negRiskEmergencyDelaySeconds": neg_risk_emergency_delay,
            },
        },
        "profiles": {
            "BINARY": {
                "exchange": binary_exchange,
                "ctf": ctf,
                "tradeCollateral": usd,
                "positionCollateral": usd,
                "registry": binary_registry,
                "umaCtfAdapter": binary_uma,
            },
            "NEG_RISK": {
                "exchange": neg_risk_exchange,
                "ctf": ctf,
                "tradeCollateral": usd,
                "positionCollateral": wrapped,
                "registry": fixed_registry,
                "umaCtfAdapter": neg_risk_uma,
                "negRiskAdapter": neg_risk_adapter,
                "negRiskOperator": neg_risk_operator,
            },
        },
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--broadcast", type=Path, help="DeployDemo.s.sol/31337/run-latest.json")
    parser.add_argument(
        "--rpc-url",
        default=os.environ.get("RPC_URL") or os.environ.get("ETH_RPC_URL"),
        help="live local chain RPC used for immutable cross-checks (or RPC_URL/ETH_RPC_URL)",
    )
    parser.add_argument("--output", type=Path, default=ROOT / ".local" / "contracts")
    parser.add_argument("--deployer", help="DeployDemo deployer account for permission-matrix validation")
    parser.add_argument("--uma-admin", help="DeployDemo umaAdmin account for permission-matrix validation")
    args = parser.parse_args()
    if args.broadcast and not args.rpc_url:
        raise SystemExit("--rpc-url (or RPC_URL/ETH_RPC_URL) is required with --broadcast")
    if args.broadcast and (not args.deployer or not args.uma_admin):
        raise SystemExit("--deployer and --uma-admin are required with --broadcast")
    try:
        manifest = (
            local_manifest(read_json(args.broadcast), args.rpc_url, args.deployer, args.uma_admin)
            if args.broadcast else None
        )
        abis = {
            name: read_json(ROOT / "contracts" / "out" / f"{name}.sol" / f"{name}.json")["abi"]
            for name in CONTRACTS
        }
    except (ValueError, KeyError, TypeError, OSError, subprocess.CalledProcessError) as exc:
        raise SystemExit(f"Unable to export contract artifacts: {exc}") from exc

    abi_dir = args.output / "abi"
    abi_dir.mkdir(parents=True, exist_ok=True)
    for stale_abi in abi_dir.glob("*.json"):
        stale_abi.unlink()
    for name, abi in abis.items():
        write_json(abi_dir / f"{name}.json", abi)

    deployment = args.output / "deployment.json"
    stale_note = ""
    if manifest is not None:
        write_json(deployment, manifest)
    elif deployment.exists():
        deployment.unlink()
        stale_note = "; removed stale deployment.json"
    print(f"Exported {len(abis)} ABIs{' and validated local deployment manifest' if manifest else ''} to {args.output}{stale_note}")


if __name__ == "__main__":
    main()
