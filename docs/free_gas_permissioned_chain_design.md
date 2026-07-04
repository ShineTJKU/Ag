# AegisDrive Free Gas Permissioned Chain Design

## Scope

AegisDrive uses a private permissioned Besu/QBFT consortium chain for OTA anchor, evidence anchor, governance visibility, and audit-trace workloads.

This chain is not a public cryptocurrency network. Gas does not map to real-world currency or user billing.

## Design Decision

AegisDrive uses a free gas network design:

- `--min-gas-price=0` on all Besu nodes
- `zeroBaseFee=true` when London or later hard forks are enabled
- transaction submission uses zero-fee settings
- transactions still execute normally, produce real receipts, and are mined into real blocks

The goal is to prevent operational outages where Evidence anchor or OTA anchor stops working only because a signer account runs out of balance.

## Required Properties

Even in free gas mode:

- anchor transactions must still be real on-chain transactions
- `ANCHORED` must still require a real `tx_hash`
- `ANCHORED` must still require a real `block_number`
- no fake `tx_hash` or hardcoded `block_number` is allowed
- no fallback may label failed real transactions as fake success

## Why Free Gas Fits This System

This is a permissioned consortium chain:

- RPC access is controlled
- signer keys are controlled
- chain membership is controlled
- application access is controlled by RBAC and service authorization
- operator actions are audited

Because the environment is permissioned, abuse resistance should not depend on gas cost. It should depend on:

- RPC isolation
- reverse proxy boundaries
- RBAC
- authorized signers
- rate limiting
- audit logs
- consortium admission control

## Runtime Requirements

For `platform-cloudchain` and `platform-qbft`:

1. All Besu nodes must start with `--min-gas-price=0`.
2. Genesis must enable `zeroBaseFee=true` when London or later is active.
3. Genesis should use a large `gasLimit` suitable for contract deployment and audit workloads.
4. If needed, `contractSizeLimit` may be raised for local/private deployments.
5. Chain data volumes must be reset after genesis changes.
6. Contracts must be redeployed after chain reset, because prior addresses are no longer valid on the new chain.

## Cloud API Transaction Rules

Cloud API real anchor paths must submit zero-fee transactions:

- legacy tx: `gasPrice=0`
- or EIP-1559 fields compatible with zero base fee

Anchor success is determined only from a real receipt:

- receipt status success
- real `tx_hash`
- real `block_number`

## Validation Checklist

The runtime is considered correct only when:

- `eth_gasPrice` returns zero
- QBFT validators are healthy
- RPC is reachable
- OTA anchor succeeds with a real receipt
- Evidence anchor succeeds with a real receipt
- `Upfront cost exceeds account balance` no longer appears for normal anchor flow

## Non-Goals

This design does not make the chain public-facing or trustless.

It does not remove the need for:

- signer key management
- admission control
- service authentication
- runtime monitoring
- auditability
