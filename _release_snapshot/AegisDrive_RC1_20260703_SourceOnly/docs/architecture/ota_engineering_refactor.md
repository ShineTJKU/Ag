# OTA Engineering Refactor

Automotive-OTA was used only as an engineering architecture reference. No upstream source code was imported into AegisDrive.

## Current Flow

Cloud OTA Campaign Manager -> Vehicle Digital Twin OTA Agent -> Gateway `verify-install` decision -> ECU inactive slot staging -> activation or rollback -> install report -> evidence state

## Enforced Rules

- Revoked campaign rejects
- Expired campaign rejects
- Rollback target version rejects
- Delta base version mismatch rejects
- Missing package hash rejects
- Gateway reject prevents writes to the inactive slot

## Status

- Campaign API: IMPLEMENTED
- OTA agent local closed-loop simulation: IMPLEMENTED
- Live native gateway HTTP execution: PARTIAL
