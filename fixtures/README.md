# Test Fixtures

This directory contains base64-encoded `LedgerCloseMeta` XDR blobs recorded
from real Stellar ledgers. They are the ground truth for hash-join and parsing
tests.

## Format

Each fixture is a `.b64` file containing a base64-encoded XDR blob — one line,
no newline padding. The filename encodes the network and ledger sequence:

```
<network>_<ledger_seq>[_<description>].b64
```

Examples:
- `testnet_1234567.b64`
- `testnet_1234568_contract_create.b64`
- `testnet_1234569_eviction.b64`

## Index

| File | Network | Ledger | Protocol | Description |
|------|---------|--------|----------|-------------|
| *(none yet)* | — | — | — | Fixtures are added as the test suite grows. |

## Recording a fixture

```bash
statemap fixture record --ledger <seq> --network testnet --out fixtures/testnet_<seq>.b64
```

Or manually using `curl`:

```bash
curl -s -X POST https://soroban-testnet.stellar.org \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"getLedgers","params":{"startLedger":<seq>,"limit":1},"id":1}' \
  | jq -r '.result.ledgers[0].ledgerMetaXDR' \
  > fixtures/testnet_<seq>.b64
```

## Size limit

Do not commit fixtures larger than 1 MB. For large ledgers, extract and record
only the relevant subset of changes.

## What to look for

| Scenario | What to record |
|---|---|
| `ContractData` created | Any ledger with a Soroban transaction that writes new storage |
| TTL extended | A ledger with an `ExtendFootprintTTLOp` |
| Entry evicted (Protocol 23+) | A ledger where `evictedKeys` is non-empty |
| Entry restored | A ledger with a `RestoreFootprintOp` |
| Contract code upload | A ledger with a `UploadContractWasmOp` |
| Protocol boundary | The first ledger of a new protocol version |
