# Attribution Notice

This directory (`third_party/automotive_ota_vendor/`) contains code extracted
and adapted from:

  CagriCatik Automotive-OTA
  https://github.com/CagriCatik/OTA

Original source files referenced:
  - simulator/gateway/ota_agent.py   (state machine, preconditions, flash logic)
  - simulator/ecu/ecu_app.py         (A/B slot model, firmware verify, signature)
  - simulator/gateway/downloader.py  (artifact download & hash verification)

Copyright (c) 2025 CagriCatik
Licensed under the MIT License.

AegisDrive uses this work under the terms of the MIT License. The full license
text is provided in the LICENSE file in this directory.
