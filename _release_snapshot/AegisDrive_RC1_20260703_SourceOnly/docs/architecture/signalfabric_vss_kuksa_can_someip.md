# SignalFabric VSS KUKSA CAN SOME/IP

SignalFabric is the signal source and protocol adaptation layer. It is not a safety judge.

## Implemented

- Local VSS signal catalog and snapshot store
- Signal update API and latest snapshot API
- CSV replay with demo files
- CAN-to-VSS decoder for demo IDs
- Gateway context mapper from signal snapshot

## Partial

- KUKSA integration is scaffolded with compose and adapter files but not validated against a live databroker in this step
- CAN vcan runtime depends on Linux vcan support and is skipped when unavailable

## Planned

- SOME/IP remains a stub. HTTP endpoints are not presented as SOME/IP transport.
