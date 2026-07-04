# Cross Domain Consistency Checker

Cross-domain consistency lives in the Gateway risk core and correlates OTA, DigitalKey, V2X, and SignalFabric inputs.

## Implemented Checks

- OTA installed but active slot not switched
- High-speed unlock request
- Road hazard high while speed continues rising
- OTA success report with mismatched package hash
- OTA installed signal without update-agent install record

## Intent

These checks produce evidence and risk findings. They do not grant exceptions around Gateway policy.
