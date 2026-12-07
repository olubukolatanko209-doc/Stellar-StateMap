# @statemap/client

TypeScript client SDK for the StateMap API.

## Install

```bash
npm install @statemap/client
```

## Usage

```ts
import { StateMapClient } from '@statemap/client';

const client = new StateMapClient('http://localhost:8080');

// Health / ingestion lag
const health = await client.health();
console.log(`ingested through ledger ${health.latest_ingested_ledger}`);

// Full inventory for a contract
const { entries } = await client.listEntries('CABC...XYZ', {
  durability: 'persistent',
  sort: 'live_until_asc',
});

// Entries expiring within 14 days (~241,920 ledgers at ~5s each)
const { entries: expiring } = await client.listExpiring(241_920, ['CABC...XYZ']);

// Contract summary
const summary = await client.contractSummary('CABC...XYZ');

// Export keys for another TTL tool
const sentinelKeys = await client.exportKeys('CABC...XYZ', 'sentinel');
fs.writeFileSync('keys.txt', sentinelKeys);
```

## TTL arithmetic

All responses include `latest_ingested_ledger`. Compute remaining TTL
client-side:

```ts
const left = entry.live_until_ledger - health.latest_ingested_ledger;
```

Ledger-count to duration conversion uses an assumed close time (5 s by
default) and is an estimate; the authoritative source is live RPC data.

## License

Apache-2.0
