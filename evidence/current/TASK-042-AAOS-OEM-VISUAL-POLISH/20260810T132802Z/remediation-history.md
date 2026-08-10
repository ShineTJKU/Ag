# Remediation history

Two bounded implementation corrections were required before the formal acceptance run:

1. The first compile exposed a name collision with an older unused `bottomDock` helper.
   The new customer-facing dock was renamed `vehicleQuickDock`; the next build passed.
2. The first immersive launch requested the insets controller before the decor view existed.
   Immersive setup was moved after `setContentView`; the next cold launch completed and the
   five runtime screenshots were captured without an app crash.

No third remediation round was required.
