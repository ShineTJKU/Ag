# M8 Browser QA

Using the development fixture context:

1. `/overview?fixture=1` → clicked `Open vehicles` → `/vehicles?fixture=1`.
2. `/evidence?fixture=1` → clicked `Open Vehicle360` → `/vehicles/veh-m2-bound?fixture=1`.
3. `/tasks/op-ota-0007?fixture=1` → clicked `Open Evidence` → `/evidence?fixture=1`.
4. `/vehicles/veh-m2-bound?fixture=1` → clicked `Back to Vehicles` → `/vehicles?fixture=1`.

The destination pages rendered the expected product surface and retained the QA context. The final Vehicles DOM contained the fixture-backed page; no cross-page link dropped into the unavailable production path.

Artifact: `cross-page-vehicles-desktop.png`, `cross-page-final-dom.txt`, `cross-page-routes.txt`.
