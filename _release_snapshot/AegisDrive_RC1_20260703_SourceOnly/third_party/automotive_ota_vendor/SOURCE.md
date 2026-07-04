# Source

- Project name: CagriCatik Automotive-OTA
- Source URL: https://github.com/CagriCatik/OTA
- Clone date: 2026-06-26
- License: MIT
- Commit hash: b543e34504f99508e8f6301015bb121883d58afa

## Use in AegisDrive

AegisDrive extracts and adapts the vehicle-side OTA runtime mechanisms from this
reference: OTA state machine, A/B partition model, SHA256 hash verification,
rollback logic, and install precondition checks. These are wrapped as a vendor
subset under `third_party/automotive_ota_vendor/`.

AegisDrive does NOT use this reference for Cloud orchestration, Gateway
authorization, governance, or blockchain/chain logic. OTA authorization remains
a Gateway decision based on Cloud profile and active grants.
