"""Exercise the deployed UMA/CTF/NegRisk contracts on a disposable, loopback-only Anvil node."""

import json
import os
import re
import shutil
import socket
import subprocess
import tempfile
import time
import urllib.request
from functools import lru_cache
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
ZERO = "0x" + "0" * 64
ZERO_ADDRESS = "0x" + "0" * 40
YES_OR_NO = "0x" + b"YES_OR_NO_QUERY".hex() + "00" * (32 - len(b"YES_OR_NO_QUERY"))
ETHER = 10**18
EXPECTED_ABI_COUNT = 14

ORDER = "(uint256,address,uint256,uint8,uint256,uint256,uint256,uint16)"
RELAY = "executeRelayed(address,bytes,uint256,uint256,address,bytes)"
MATCH_ORDERS = (
    "matchOrders(bytes32,(uint256,address,uint256,uint8,uint256,uint256,uint256,uint16),bytes,"
    "((uint256,address,uint256,uint8,uint256,uint256,uint256,uint16),bytes,uint256,uint8)[])"
)
CREATE_MARKET = "createMarket(bytes32,string,string,bytes32,uint64)(bytes32,bytes32)"
CREATE_EVENT = "createEvent(bytes32,bytes32,uint64,(string,string,bytes32)[])(bytes32)"
QUESTION_TYPES = (
    "uint256", "uint256", "uint256", "uint256", "uint256", "bool",
    "bool", "bool", "bool", "address", "address", "bytes",
)
QUESTION_FIELDS = (
    "requestTimestamp", "reward", "proposalBond", "liveness", "emergencyResolutionTimestamp",
    "resolved", "paused", "reset", "refund", "rewardToken", "creator", "ancillaryData",
)


def executable(name):
    found = shutil.which(name)
    if found:
        return found
    fallback = Path("/root/.foundry/bin") / name
    return str(fallback) if fallback.exists() else name


CAST = executable("cast")
FORGE = executable("forge")
ANVIL = executable("anvil")


def cast(*args):
    return subprocess.check_output([CAST, *map(str, args)], text=True).strip()


def sign(key, digest):
    return cast("wallet", "sign", "--no-hash", "--private-key", key, digest)


def keccak_text(value):
    return cast("keccak", value)


def keccak_bytes(value):
    return cast("keccak", "0x" + value.hex())


# --- Minimal ABI encoder/decoder (standard library only) ---------------------

def split_types(text):
    if not text:
        return []
    parts = []
    depth = 0
    start = 0
    for index, char in enumerate(text):
        if char == "(":
            depth += 1
        elif char == ")":
            depth -= 1
            if depth < 0:
                raise ValueError(f"Unbalanced type list: {text}")
        elif char == "," and depth == 0:
            parts.append(text[start:index])
            start = index + 1
    if depth != 0:
        raise ValueError(f"Unbalanced type list: {text}")
    parts.append(text[start:])
    return parts


def parse_type(text):
    if text.endswith("[]"):
        return ("array", parse_type(text[:-2]))
    if text.startswith("(") and text.endswith(")"):
        return ("tuple", [parse_type(part) for part in split_types(text[1:-1])])
    if not text:
        raise ValueError("Empty ABI type")
    return (text,)


def function_parts(signature):
    open_index = signature.index("(")
    depth = 0
    close_index = None
    for index in range(open_index, len(signature)):
        if signature[index] == "(":
            depth += 1
        elif signature[index] == ")":
            depth -= 1
            if depth == 0:
                close_index = index
                break
    if close_index is None:
        raise ValueError(f"Unbalanced function signature: {signature}")
    arg_types = [parse_type(part) for part in split_types(signature[open_index + 1:close_index])]
    rest = signature[close_index + 1:]
    out_types = []
    if rest:
        if not rest.startswith("("):
            raise ValueError(f"Unexpected output suffix in function signature: {signature}")
        depth = 0
        out_close = None
        for index, char in enumerate(rest):
            if char == "(":
                depth += 1
            elif char == ")":
                depth -= 1
                if depth == 0:
                    out_close = index
                    break
        if out_close != len(rest) - 1:
            raise ValueError(f"Unexpected output signature in {signature}")
        out_types = [parse_type(part) for part in split_types(rest[1:out_close])]
    return signature[:close_index + 1], arg_types, out_types


def is_dynamic(abi_type):
    kind = abi_type[0]
    if kind in ("bytes", "string", "array"):
        return True
    if kind == "tuple":
        return any(is_dynamic(component) for component in abi_type[1])
    return False


def static_size(abi_type):
    if is_dynamic(abi_type):
        return 32
    if abi_type[0] == "tuple":
        return sum(static_size(component) for component in abi_type[1])
    return 32


def word(value):
    if not 0 <= value < 1 << 256:
        raise ValueError(f"uint256 out of range: {value}")
    return value.to_bytes(32, "big")


def signed_word(value):
    if not -(1 << 255) <= value < 1 << 255:
        raise ValueError(f"int256 out of range: {value}")
    return (value % (1 << 256)).to_bytes(32, "big")


def hex_bytes(value, size=None):
    if isinstance(value, bytes):
        raw = value
    elif isinstance(value, str) and value.startswith("0x"):
        raw = bytes.fromhex(value[2:])
    else:
        raise ValueError(f"Expected hex bytes, got {value!r}")
    if size is not None and len(raw) != size:
        raise ValueError(f"Expected {size} bytes, got {len(raw)}")
    return raw


def encode_primitive(abi_type, value):
    kind = abi_type[0]
    if kind == "address":
        raw = hex_bytes(value, 20)
        return b"\0" * 12 + raw
    if kind == "bool":
        if isinstance(value, str):
            value = value.lower() == "true"
        return word(1 if value else 0)
    if kind == "bytes32":
        return hex_bytes(value, 32)
    if kind.startswith("uint") or kind.startswith("int"):
        signed = kind.startswith("int")
        value = int(value)
        return signed_word(value) if signed else word(value)
    raise ValueError(f"Unsupported static ABI type {kind}")


def encode_dynamic(abi_type, value):
    kind = abi_type[0]
    if kind == "bytes":
        raw = hex_bytes(value)
    elif kind == "string":
        raw = str(value).encode()
    elif kind == "array":
        values = list(value)
        base = abi_type[1]
        return word(len(values)) + encode_sequence([base] * len(values), values)
    elif kind == "tuple":
        return encode_sequence(abi_type[1], list(value))
    else:
        raise ValueError(f"Unsupported dynamic ABI type {kind}")
    padding = (32 - len(raw) % 32) % 32
    return word(len(raw)) + raw + b"\0" * padding


def encode_static(abi_type, value):
    if abi_type[0] == "tuple":
        return encode_sequence(abi_type[1], list(value))
    return encode_primitive(abi_type, value)


def encode_sequence(types, values):
    if len(types) != len(values):
        raise ValueError(f"ABI value count mismatch: {len(types)} types, {len(values)} values")
    head_size = sum(32 if is_dynamic(abi_type) else static_size(abi_type) for abi_type in types)
    head = bytearray()
    tail = bytearray()
    for abi_type, value in zip(types, values):
        if is_dynamic(abi_type):
            head += word(head_size + len(tail))
            tail += encode_dynamic(abi_type, value)
        else:
            head += encode_static(abi_type, value)
    return bytes(head + tail)


@lru_cache(maxsize=None)
def selector(canonical_signature):
    digest = keccak_text(canonical_signature)
    return bytes.fromhex(digest[2:10])


def encode_call(signature, *args):
    canonical, arg_types, _ = function_parts(signature)
    return "0x" + (selector(canonical) + encode_sequence(arg_types, list(args))).hex()


def read_word(data, position):
    if position < 0 or position + 32 > len(data):
        raise ValueError("ABI data ended inside a word")
    return int.from_bytes(data[position:position + 32], "big")


def decode_primitive(abi_type, data, position):
    kind = abi_type[0]
    raw = data[position:position + 32]
    if len(raw) != 32:
        raise ValueError("ABI data ended inside a static value")
    integer = int.from_bytes(raw, "big")
    if kind == "address":
        return "0x" + raw[-20:].hex()
    if kind == "bool":
        if integer not in (0, 1):
            raise ValueError(f"Invalid ABI bool {integer}")
        return bool(integer)
    if kind == "bytes32":
        return "0x" + raw.hex()
    if kind.startswith("uint"):
        return integer
    if kind.startswith("int"):
        return integer - (1 << 256) if integer >= 1 << 255 else integer
    raise ValueError(f"Unsupported static ABI type {kind}")


def decode_static(abi_type, data, position):
    if abi_type[0] == "tuple":
        return decode_sequence(abi_type[1], data, position)
    return decode_primitive(abi_type, data, position)


def decode_dynamic(abi_type, data, position):
    kind = abi_type[0]
    if kind in ("bytes", "string"):
        length = read_word(data, position)
        start = position + 32
        end = start + length
        if end > len(data):
            raise ValueError("ABI data ended inside dynamic bytes")
        raw = data[start:end]
        return raw.decode() if kind == "string" else "0x" + raw.hex()
    if kind == "array":
        length = read_word(data, position)
        base = abi_type[1]
        return decode_sequence([base] * length, data, position + 32)
    if kind == "tuple":
        return decode_sequence(abi_type[1], data, position)
    raise ValueError(f"Unsupported dynamic ABI type {kind}")


def decode_sequence(types, data, base=0):
    values = []
    position = base
    for abi_type in types:
        if is_dynamic(abi_type):
            offset = read_word(data, position)
            values.append(decode_dynamic(abi_type, data, base + offset))
            position += 32
        else:
            values.append(decode_static(abi_type, data, position))
            position += static_size(abi_type)
    return values


def decode_result(signature, raw_hex):
    _, _, out_types = function_parts(signature)
    data = bytes.fromhex(raw_hex[2:] if raw_hex.startswith("0x") else raw_hex)
    if not out_types:
        return []
    return decode_sequence(out_types, data)


def question_data(chain, adapter, question_id):
    signature = "getQuestion(bytes32)"
    raw = chain.raw_call(adapter, signature, question_id)
    data = bytes.fromhex(raw[2:])
    types = [parse_type(item) for item in QUESTION_TYPES]
    # Solidity may encode a single dynamic struct return behind one tuple offset. Accept that
    # canonical form as well as the flattened form printed by some tooling.
    if len(data) >= 64 and read_word(data, 0) == 32:
        values = decode_sequence(types, data, 32)
    else:
        values = decode_sequence(types, data, 0)
    return dict(zip(QUESTION_FIELDS, values))


# --- Local JSON-RPC helpers ---------------------------------------------------

class Chain:
    def __init__(self, url):
        self.url = url
        self.next_id = 1

    def rpc(self, method, *params):
        payload = {"jsonrpc": "2.0", "id": self.next_id, "method": method, "params": list(params)}
        self.next_id += 1
        request = urllib.request.Request(
            self.url,
            data=json.dumps(payload).encode(),
            headers={"Content-Type": "application/json"},
            method="POST",
        )
        try:
            with urllib.request.urlopen(request, timeout=10) as response:
                body = json.loads(response.read().decode())
        except Exception as exc:
            raise RuntimeError(f"RPC {method} transport failed: {exc}") from exc
        if "error" in body:
            raise RuntimeError(f"RPC {method} failed: {body['error']}")
        return body.get("result")

    def raw_call(self, address, signature, *args, sender=None):
        data = encode_call(signature, *args)
        transaction = {"to": address, "data": data}
        if sender:
            transaction["from"] = sender
        return self.rpc("eth_call", transaction, "latest")

    def call(self, address, signature, *args, sender=None):
        return decode_result(signature, self.raw_call(address, signature, *args, sender=sender))

    def amount(self, address, signature, *args):
        return int(self.call(address, signature, *args)[0])

    def native_balance(self, address):
        return int(self.rpc("eth_getBalance", address, "latest"), 16)

    def receipt(self, transaction_hash):
        for _ in range(60):
            receipt = self.rpc("eth_getTransactionReceipt", transaction_hash)
            if receipt is not None:
                return receipt
            time.sleep(0.1)
        raise RuntimeError(f"Transaction {transaction_hash} was not mined")

    def send(self, sender, target, signature, *args, key=None):
        data = encode_call(signature, *args)
        if key:
            command = [
                CAST, "send", "--rpc-url", self.url, "--json", "--private-key", key,
                target, "--data", data,
            ]
            result = subprocess.run(command, capture_output=True, text=True, check=False)
            if result.returncode != 0:
                raise AssertionError(f"{signature} failed in cast send: {result.stderr or result.stdout}")
            try:
                transaction_hash = json.loads(result.stdout)["transactionHash"]
            except (json.JSONDecodeError, KeyError):
                match = re.search(r"0x[0-9a-fA-F]{64}", result.stdout)
                if not match:
                    raise AssertionError(f"Could not find cast transaction hash in {result.stdout!r}")
                transaction_hash = match.group(0)
        else:
            try:
                transaction = {"from": sender, "to": target, "data": data}
                estimate = int(self.rpc("eth_estimateGas", transaction), 16)
                transaction["gas"] = hex(estimate + estimate // 5)
                transaction_hash = self.rpc("eth_sendTransaction", transaction)
            except RuntimeError as exc:
                raise AssertionError(f"{signature} failed to send from {sender}: {exc}") from exc
        receipt = self.receipt(transaction_hash)
        if int(str(receipt.get("status", "0x0")), 0) != 1:
            try:
                tx = self.rpc("eth_getTransactionByHash", transaction_hash) or {}
                detail = f"; txGas={tx.get('gas')} gasUsed={receipt.get('gasUsed')}"
            except RuntimeError:
                detail = ""
            try:
                self.raw_call(target, signature, *args, sender=sender)
            except RuntimeError as exc:
                detail += f"; eth_call reproduction: {exc}"
            raise AssertionError(f"{signature} reverted in transaction {transaction_hash}{detail}")
        return receipt

    def block_timestamp(self, block_number):
        block = self.rpc("eth_getBlockByNumber", block_number, False)
        return int(block["timestamp"], 16)

    def latest_timestamp(self):
        return self.block_timestamp("latest")

    def increase_time(self, seconds):
        if seconds <= 0:
            return
        self.rpc("evm_increaseTime", hex(int(seconds)))
        self.rpc("evm_mine")

    def warp_to(self, timestamp):
        current = self.latest_timestamp()
        if timestamp <= current:
            raise ValueError(f"Cannot warp backwards from {current} to {timestamp}")
        self.rpc("evm_setNextBlockTimestamp", hex(int(timestamp)))
        self.rpc("evm_mine")


# --- Disposable Anvil startup with port ownership verification ---------------

def unused_port():
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        return sock.getsockname()[1]


def process_listens_on_port(pid, port):
    wanted = f"{port:04X}"
    inodes = set()
    for table in ("/proc/net/tcp", "/proc/net/tcp6"):
        try:
            lines = Path(table).read_text().splitlines()[1:]
        except OSError:
            continue
        for line in lines:
            fields = line.split()
            if len(fields) > 9 and fields[3] == "0A" and fields[1].rsplit(":", 1)[1].upper() == wanted:
                inodes.add(fields[9])
    if not inodes:
        return False
    try:
        fds = os.listdir(f"/proc/{pid}/fd")
    except OSError:
        return False
    for fd in fds:
        try:
            link = os.readlink(f"/proc/{pid}/fd/{fd}")
        except OSError:
            continue
        match = re.fullmatch(r"socket:\[(\d+)\]", link)
        if match and match.group(1) in inodes:
            return True
    return False


def start_anvil():
    last_error = "no attempt made"
    for attempt in range(1, 7):
        port = unused_port()
        url = f"http://127.0.0.1:{port}"
        process = subprocess.Popen(
            [ANVIL, "--silent", "--host", "127.0.0.1", "--port", str(port), "--chain-id", "31337", "--accounts", "12"],
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
        )
        chain = Chain(url)
        ready = False
        try:
            deadline = time.time() + 8
            while time.time() < deadline:
                if process.poll() is not None:
                    last_error = f"Anvil exited on port {port}"
                    break
                try:
                    chain_id = int(chain.rpc("eth_chainId"), 16)
                except RuntimeError:
                    chain_id = None
                if chain_id == 31337 and process_listens_on_port(process.pid, port):
                    ready = True
                    return process, chain
                time.sleep(0.1)
            else:
                last_error = f"Anvil did not own/respond on port {port}"
        finally:
            if not ready and process.poll() is None:
                process.terminate()
                try:
                    process.wait(timeout=3)
                except subprocess.TimeoutExpired:
                    process.kill()
                    process.wait(timeout=3)
        if attempt == 6:
            break
    raise RuntimeError(f"Could not start a verified isolated Anvil after retries: {last_error}")


# --- Deployment and oracle lifecycle ------------------------------------------

def deploy(chain, work, accounts):
    deployer, market_admin, uma_admin, operator, adapter_vault, voter_one, voter_two, voter_three = accounts[:8]
    broadcast = work / "broadcast"
    env = os.environ.copy()
    env["FOUNDRY_BROADCAST"] = str(broadcast)
    env["FOUNDRY_CACHE_PATH"] = str(work / "cache")
    env["PATH"] = str(Path(FORGE).parent) + os.pathsep + env.get("PATH", "")
    subprocess.run(
        [
            FORGE, "script", "script/DeployDemo.s.sol",
            "--sig", "run(address,address,address,address,address,address,address,address)",
            deployer, market_admin, uma_admin, operator, adapter_vault, voter_one, voter_two, voter_three,
            "--rpc-url", chain.url, "--sender", deployer, "--unlocked", "--broadcast", "--slow",
        ],
        cwd=ROOT / "contracts",
        env=env,
        check=True,
    )
    exports = work / "exports"
    subprocess.run(
        [
            "python3", str(ROOT / "scripts/export-contracts.py"),
            "--broadcast", str(broadcast / "DeployDemo.s.sol/31337/run-latest.json"),
            "--rpc-url", chain.url,
            "--deployer", deployer,
            "--uma-admin", uma_admin,
            "--output", str(exports),
        ],
        check=True,
    )
    abi_count = len(list((exports / "abi").glob("*.json")))
    if abi_count != EXPECTED_ABI_COUNT:
        raise AssertionError(f"Expected {EXPECTED_ABI_COUNT} exported ABIs, got {abi_count}")
    return json.loads((exports / "deployment.json").read_text())


def packed_vote_hash(price, salt, voter, timestamp, ancillary_data, round_id, identifier):
    packed = (
        signed_word(price)
        + signed_word(salt)
        + hex_bytes(voter, 20)
        + word(timestamp)
        + hex_bytes(ancillary_data)
        + word(round_id)
        + hex_bytes(identifier, 32)
    )
    return keccak_bytes(packed)


def propose(chain, oo, adapter, proposer, question, price):
    receipt = chain.send(
        proposer,
        oo,
        "proposePrice(address,bytes32,uint256,bytes,int256)(uint256)",
        adapter,
        YES_OR_NO,
        question["requestTimestamp"],
        question["ancillaryData"],
        price,
    )
    return chain.block_timestamp(receipt["blockNumber"])


def dispute(chain, oo, adapter, disputer, question):
    chain.send(
        disputer,
        oo,
        "disputePrice(address,bytes32,uint256,bytes)(uint256)",
        adapter,
        YES_OR_NO,
        question["requestTimestamp"],
        question["ancillaryData"],
    )


def resolve_binary_through_dispute(chain, ctx):
    question_id = ctx["binaryQuestion"]
    adapter = ctx["binaryUma"]
    oo = ctx["oo"]
    voting = ctx["voting"]
    proposer = ctx["proposer"]
    disputer = ctx["disputer"]
    voters = [ctx["voterOne"], ctx["voterTwo"]]
    relayer = ctx["relayer"]
    registry = ctx["binaryRegistry"]
    admin = ctx["admin"]
    usd = ctx["usd"]

    chain.send(proposer, usd, "approve(address,uint256)", oo, 30_000_000)
    chain.send(disputer, usd, "approve(address,uint256)", oo, 30_000_000)

    initial = question_data(chain, adapter, question_id)
    first_proposal_time = propose(chain, oo, adapter, proposer, initial, 0)
    chain.increase_time(2)
    dispute(chain, oo, adapter, disputer, initial)

    reset_question = question_data(chain, adapter, question_id)
    if not reset_question["reset"]:
        raise AssertionError("First dispute did not automatically reset the UMA question")
    if reset_question["requestTimestamp"] == initial["requestTimestamp"]:
        raise AssertionError("Reset reused the initial OO request timestamp")

    chain.increase_time(2)
    second_proposal_time = propose(chain, oo, adapter, proposer, reset_question, 0)
    chain.increase_time(2)
    dispute(chain, oo, adapter, disputer, reset_question)
    final_question = question_data(chain, adapter, question_id)
    if not final_question["refund"]:
        raise AssertionError("Second dispute did not mark the adapter reward for refund")

    ancillary = final_question["ancillaryData"]
    stamped = chain.call(oo, "stampAncillaryData(bytes,address)(bytes)", ancillary, adapter)[0]
    round_end = chain.amount(voting, "getRoundEndTime(uint256)(uint256)", 0)
    next_round_end = chain.amount(voting, "getRoundEndTime(uint256)(uint256)", 1)
    round_length = next_round_end - round_end
    phase_length = round_length // 2
    if round_length <= 0 or round_length % 2:
        raise AssertionError(f"Invalid VotingV2 round length {round_length}")

    target_round = chain.amount(voting, "getCurrentRoundId()(uint32)") + 1
    chain.warp_to(target_round * round_length + 1)
    if chain.amount(voting, "getCurrentRoundId()(uint32)") != target_round:
        raise AssertionError("Voting warp did not reach the target round")
    if chain.amount(voting, "getVotePhase()(uint8)") != 0:
        raise AssertionError("Voting warp did not reach commit phase")

    candidate_times = [first_proposal_time, second_proposal_time]
    status_input = [(YES_OR_NO, candidate, stamped) for candidate in candidate_times]
    statuses = chain.call(
        voting,
        "getPriceRequestStatuses((bytes32,uint256,bytes)[])((uint8,uint32)[])",
        status_input,
    )[0]
    print(
        f"Voting requests active in round {target_round} for proposal timestamps {candidate_times}; "
        f"stamped ancillary data is {len(bytes.fromhex(stamped[2:]))} bytes.",
        flush=True,
    )
    if any(int(status[0]) != 1 for status in statuses):
        raise AssertionError(f"At least one dispute request is not active in commit round: {statuses}")

    vote_inputs = []
    for index, proposal_time in enumerate((first_proposal_time, second_proposal_time)):
        vote_inputs.append({
            "time": proposal_time,
            "salt": 12345 + index,
            "price": ETHER,
        })
    for voter in voters:
        for vote in vote_inputs:
            commit = packed_vote_hash(
                vote["price"], vote["salt"], voter, vote["time"], stamped, target_round, YES_OR_NO,
            )
            chain.send(voter, voting, "commitVote(bytes32,uint256,bytes,bytes32)", YES_OR_NO, vote["time"], stamped, commit)

    chain.warp_to(target_round * round_length + phase_length + 1)
    if chain.amount(voting, "getVotePhase()(uint8)") != 1:
        raise AssertionError("Voting warp did not reach reveal phase")
    for voter in voters:
        for vote in vote_inputs:
            chain.send(
                voter,
                voting,
                "revealVote(bytes32,uint256,int256,bytes,int256)",
                YES_OR_NO,
                vote["time"],
                vote["price"],
                stamped,
                vote["salt"],
            )

    chain.warp_to((target_round + 1) * round_length + 1)
    chain.send(relayer, voting, "processResolvablePriceRequests()")
    chain.send(
        relayer,
        oo,
        "settle(address,bytes32,uint256,bytes)(uint256)",
        adapter,
        YES_OR_NO,
        final_question["requestTimestamp"],
        ancillary,
    )
    if not chain.call(adapter, "ready(bytes32)(bool)", question_id)[0]:
        raise AssertionError("Binary question is not ready after DVM settlement")
    chain.send(relayer, adapter, "resolve(bytes32)", question_id)

    reward = chain.amount(registry, "reward()(uint256)")
    if chain.amount(usd, "balanceOf(address)(uint256)", registry) != reward:
        raise AssertionError("Disputed resolution reward was not refunded to the binary registry")
    chain.send(admin, registry, "sweepRewardToken(address,uint256)", admin, reward)
    if chain.amount(usd, "balanceOf(address)(uint256)", registry) != 0:
        raise AssertionError("Binary registry reward sweep failed")
    print("Binary UMA dispute: propose→dispute→reset→propose→dispute→commit/reveal→settle→resolve passed.", flush=True)


def resolve_neg_risk_normally(chain, ctx):
    proposer = ctx["proposer"]
    relayer = ctx["relayer"]
    uma = ctx["negRiskUma"]
    operator_contract = ctx["negRiskOperator"]
    winner = 2
    liveness = chain.amount(ctx["fixedRegistry"], "liveness()(uint256)")

    for index, request_id in enumerate(ctx["requests"]):
        question = question_data(chain, uma, request_id)
        propose(chain, oo=ctx["oo"], adapter=uma, proposer=proposer, question=question, price=ETHER if index == winner else 0)
    chain.increase_time(liveness + 1)

    delay = chain.amount(operator_contract, "DELAY_PERIOD()(uint256)")
    for request_id, question_id in zip(ctx["requests"], ctx["questions"]):
        chain.send(relayer, uma, "resolve(bytes32)", request_id)
        if chain.amount(operator_contract, "reportedAt(bytes32)(uint256)", question_id) == 0:
            raise AssertionError("NegRisk operator did not record adapter report")
    for condition in ctx["negRiskConditions"]:
        if chain.amount(ctx["ctf"], "payoutDenominator(bytes32)(uint256)", condition) != 0:
            raise AssertionError("Staging a NegRisk report made a position redeemable")
    chain.increase_time(delay)
    chain.send(relayer, operator_contract, "finalizeEvent(bytes32)", ctx["negRiskMarket"])
    print("NegRisk UMA resolution: staged all option reports and finalized one winner atomically.", flush=True)


# --- Main exercise -------------------------------------------------------------

def exercise(chain, work):
    accounts = chain.rpc("eth_accounts")
    (
        deployer, admin, uma_admin, operator, adapter_vault, voter_one, voter_two, voter_three,
        relayer, fee_receiver, proposer,
    ) = accounts[:11]
    disputer = uma_admin
    manifest = deploy(chain, work, accounts)
    binary, neg = (manifest["profiles"][profile] for profile in ("BINARY", "NEG_RISK"))
    factory = manifest["smartAccountFactory"]
    ctf = binary["ctf"]
    usd = binary["tradeCollateral"]
    exchange = binary["exchange"]
    binary_registry = binary["registry"]
    binary_uma = binary["umaCtfAdapter"]
    neg_exchange = neg["exchange"]
    fixed_registry = neg["registry"]
    neg_uma = neg["umaCtfAdapter"]
    adapter = neg["negRiskAdapter"]
    operator_contract = neg["negRiskOperator"]
    wcol = neg["positionCollateral"]
    oo = manifest["uma"]["optimisticOracle"]
    voting = manifest["uma"]["voting"]

    def expect_equal(actual, expected, label):
        if actual != expected:
            raise AssertionError(f"{label}: expected {expected}, got {actual}")

    expect_equal(chain.call(factory, "binaryExchange()(address)")[0].lower(), exchange.lower(), "factory binary exchange")
    expect_equal(chain.call(factory, "negRiskExchange()(address)")[0].lower(), neg_exchange.lower(), "factory NegRisk exchange")
    expect_equal(chain.call(adapter, "wcol()(address)")[0].lower(), wcol.lower(), "wrapped collateral")
    if chain.call(adapter, "isAdmin(address)(bool)", deployer)[0]:
        raise AssertionError("Deployer retained NegRisk adapter admin")
    expect_equal(chain.amount(usd, "decimals()(uint8)"), 6, "MockUSD decimals")

    # Public test-vector keys, used only with this process's local Anvil.
    owner_key, bob_key = (f"0x{i:064x}" for i in (1, 2))
    owner, bob = (cast("wallet", "address", "--private-key", key) for key in (owner_key, bob_key))
    chain.rpc("anvil_setBalance", bob, hex(10**19))
    wallet = chain.call(factory, "accountAddress(address)(address)", owner)[0]
    relayer_before, operator_before = chain.native_balance(relayer), chain.native_balance(operator)
    chain.send(relayer, factory, "createAccount(address)", owner)
    expect_equal(chain.call(wallet, "owner()(address)")[0].lower(), owner.lower(), "smart account owner")

    chain.send(admin, usd, "mint(address,uint256)", admin, 100_000_000)
    for party in (wallet, bob, proposer, disputer):
        chain.send(admin, usd, "mint(address,uint256)", party, 30_000_000 if party in (proposer, disputer) else 20_000_000)

    def cash(address):
        return chain.amount(usd, "balanceOf(address)(uint256)", address)

    now = chain.latest_timestamp()
    close = now + 600
    rules = keccak_text("anvil-local-demo-rules")
    market_key = keccak_text("anvil-binary")
    chain.send(admin, usd, "approve(address,uint256)", binary_registry, 20_000_000)
    chain.send(admin, usd, "approve(address,uint256)", fixed_registry, 20_000_000)
    chain.send(
        admin,
        binary_registry,
        CREATE_MARKET,
        market_key,
        "Will the binary smoke-test event happen?",
        "https://example.com/binary-resolution",
        rules,
        close,
    )
    binary_question = chain.call(binary_registry, "marketForKey(bytes32)(bytes32)", market_key)[0]
    if binary_question == ZERO:
        raise AssertionError("Binary registry did not record the market key")
    condition, yes_id, no_id = chain.call(
        binary_registry, "getMarketIds(bytes32)(bytes32,uint256,uint256)", binary_question,
    )
    chain.send(admin, exchange, "registerMarket(bytes32,uint16,address)(bytes32)", binary_question, 500, fee_receiver)

    def relay(target, data, nonce):
        deadline = close + 1800
        digest = chain.call(
            wallet,
            "hashWalletCall(address,bytes32,uint256,uint256,address)(bytes32)",
            target,
            keccak_bytes(bytes.fromhex(data[2:])),
            nonce,
            deadline,
            relayer,
        )[0]
        args = (target, data, nonce, deadline, relayer, sign(owner_key, digest))
        chain.send(relayer, wallet, RELAY, *args)
        return args

    approval_data = encode_call("approve(address,uint256)", exchange, 20_000_000)
    replay = relay(usd, approval_data, 0)
    expect_equal(chain.amount(wallet, "relayNonce()(uint256)"), 1, "wallet relay nonce")
    try:
        chain.call(wallet, RELAY, *replay, sender=relayer)
        raise AssertionError("Sponsored approval replay unexpectedly succeeded")
    except RuntimeError:
        pass
    chain.send(bob, usd, "approve(address,uint256)", exchange, 20_000_000, key=bob_key)

    maker = (1, wallet, yes_id, 0, 6_000_000, 10_000_000, close, 500)
    taker = (2, bob, no_id, 0, 2_700_000, 6_000_000, close, 500)
    maker_hash = chain.call(exchange, f"hashOrder({ORDER})(bytes32)", maker)[0]
    taker_hash = chain.call(exchange, f"hashOrder({ORDER})(bytes32)", taker)[0]
    fill = [(maker, sign(owner_key, maker_hash), 6_000_000, 60)]
    chain.send(operator, exchange, MATCH_ORDERS, condition, taker, sign(bob_key, taker_hash), fill)

    expect_equal(chain.amount(exchange, "filledShares(bytes32)(uint256)", maker_hash), 6_000_000, "maker filled shares")
    expect_equal(chain.amount(ctf, "balanceOf(address,uint256)(uint256)", wallet, yes_id), 6_000_000, "wallet YES")
    expect_equal(cash(ctf), 6_000_000, "binary locked collateral")
    expect_equal(cash(fee_receiver), 72_000, "binary taker fee")
    if not chain.native_balance(relayer) < relayer_before:
        raise AssertionError("Relayer did not pay native gas")
    if not chain.native_balance(operator) < operator_before:
        raise AssertionError("Operator did not pay native gas")
    expect_equal(chain.native_balance(wallet), 0, "smart account native balance")
    expect_equal(cash(relayer), 0, "relayer MockUSD")
    expect_equal(cash(operator), 0, "operator MockUSD")
    print("Binary ERC-1271 MINT: 6 locked, 0.072 fee, replay rejected; relayer and operator paid native gas.", flush=True)

    event_key = keccak_text("anvil-neg-risk")
    options = [
        ("Does candidate A win?", "https://example.com/a", keccak_text("A")),
        ("Does candidate B win?", "https://example.com/b", keccak_text("B")),
        ("Does another candidate win?", "https://example.com/other", keccak_text("Other")),
    ]
    chain.send(admin, fixed_registry, CREATE_EVENT, event_key, rules, close, options)
    market = chain.call(fixed_registry, "marketForEventKey(bytes32)(bytes32)", event_key)[0]
    questions = chain.call(fixed_registry, "getQuestionIds(bytes32)(bytes32[])", market)[0]
    requests = chain.call(fixed_registry, "getRequestIds(bytes32)(bytes32[])", market)[0]
    expect_equal(len(questions), 3, "NegRisk question count")
    expect_equal(len(requests), 3, "NegRisk request count")
    conditions = [chain.call(adapter, "getConditionId(bytes32)(bytes32)", question)[0] for question in questions]
    for question in questions:
        chain.send(admin, neg_exchange, "registerMarket(bytes32,uint16,address)(bytes32)", question, 500, fee_receiver)

    chain.send(bob, usd, "approve(address,uint256)", adapter, 6_000_000, key=bob_key)
    chain.send(bob, ctf, "setApprovalForAll(address,bool)", adapter, True, key=bob_key)
    for cond in conditions[:2]:
        chain.send(bob, adapter, "splitPosition(bytes32,uint256)", cond, 3_000_000, key=bob_key)
        chain.send(bob, adapter, "mergePositions(bytes32,uint256)", cond, 1_000_000, key=bob_key)
    chain.send(bob, adapter, "convertPositions(bytes32,uint256,uint256)", market, 3, 2_000_000, key=bob_key)
    expect_equal(cash(wcol), 2_000_000, "wrapped collateral underlying")
    expect_equal(cash(bob), 15_528_000, "Bob cash after conversion")
    expect_equal(chain.amount(wcol, "balanceOf(address)(uint256)", ctf), 6_000_000, "CTF wCOL after conversion")

    seconds_to_close = close - chain.latest_timestamp()
    chain.increase_time(seconds_to_close + 1)

    ctx = {
        "binaryQuestion": binary_question,
        "binaryUma": binary_uma,
        "binaryRegistry": binary_registry,
        "fixedRegistry": fixed_registry,
        "negRiskUma": neg_uma,
        "negRiskOperator": operator_contract,
        "negRiskMarket": market,
        "negRiskConditions": conditions,
        "ctf": ctf,
        "oo": oo,
        "voting": voting,
        "proposer": proposer,
        "disputer": disputer,
        "voterOne": voter_one,
        "voterTwo": voter_two,
        "relayer": relayer,
        "admin": admin,
        "usd": usd,
        "questions": questions,
        "requests": requests,
    }
    resolve_binary_through_dispute(chain, ctx)
    resolve_neg_risk_normally(chain, ctx)

    expect_equal(chain.amount(ctf, "payoutDenominator(bytes32)(uint256)", condition), 1, "binary payout denominator")
    expect_equal(chain.amount(ctf, "payoutNumerators(bytes32,uint256)(uint256)", condition, 0), 1, "binary YES numerator")
    expect_equal(chain.amount(ctf, "payoutNumerators(bytes32,uint256)(uint256)", condition, 1), 0, "binary NO numerator")
    for index, cond in enumerate(conditions):
        expect_equal(chain.amount(ctf, "payoutDenominator(bytes32)(uint256)", cond), 1, f"NegRisk denominator {index}")
        expect_equal(chain.amount(ctf, "payoutNumerators(bytes32,uint256)(uint256)", cond, 0), int(index == 2), f"NegRisk YES {index}")
        expect_equal(chain.amount(ctf, "payoutNumerators(bytes32,uint256)(uint256)", cond, 1), int(index != 2), f"NegRisk NO {index}")

    redeem_data = encode_call("redeemPositions(address,bytes32,bytes32,uint256[])", usd, ZERO, condition, [1])
    relay(ctf, redeem_data, 1)
    chain.send(bob, adapter, "redeemPositions(bytes32,uint256[])", conditions[2], [2_000_000, 0], key=bob_key)

    expect_equal(chain.amount(wallet, "relayNonce()(uint256)"), 2, "wallet relay nonce after redemption")
    expect_equal(cash(wallet), 22_400_000, "wallet final cash")
    expect_equal(cash(bob), 17_528_000, "Bob final cash")
    expect_equal(cash(fee_receiver), 72_000, "fee receiver final cash")
    expect_equal(cash(ctf), 0, "CTF MockUSD residue")
    expect_equal(cash(wcol), 0, "wrapped collateral underlying residue")
    expect_equal(chain.amount(wcol, "balanceOf(address)(uint256)", ctf), 4_000_000, "CTF wCOL residue")
    expect_equal(cash(wallet) + cash(bob) + cash(fee_receiver), 40_000_000, "user collateral conservation")
    print(
        "Anvil smoke passed: UMA dispute voting, sponsored redemption, NegRisk split/merge/convert and atomic finalization; "
        "40 MockUSD user funds conserved.",
        flush=True,
    )


def main():
    process, chain = start_anvil()
    with tempfile.TemporaryDirectory(prefix="predictmarket-stack.") as directory:
        try:
            print(f"Testing isolated Anvil at {chain.url} (pid {process.pid})", flush=True)
            exercise(chain, Path(directory))
        finally:
            if process.poll() is None:
                process.terminate()
                try:
                    process.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    process.kill()
                    process.wait(timeout=5)


if __name__ == "__main__":
    main()
