# Automotive-OTA reference

This folder records the open-source basis used by AegisDrive's vehicle-side OTA
runtime.

The integration is inspired by CagriCatik Automotive-OTA's security-oriented OTA
prototype: A/B partition switching, delta/chunk delivery concepts, hash checks,
and rollback boundaries.

AegisDrive does not use this reference as Cloud, Gateway, governance, or chain
logic. OTA authorization remains a Gateway decision based on Cloud profile and
active grants.
