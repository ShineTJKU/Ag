production-callers.md (RM2-07C Multi-ECU Target Binding — production wiring)

HTTP surface (router.go, /api/v1):
  POST /ota/ecus             -> Handlers.RegisterVehicleECU  (admin/ops; vehicle->gateway->ecus inventory)
  POST /ota/ecus/bind-target -> Handlers.BindTargetECU       (ops; Release->TargetECU via ECUTargetBindingGate)
  POST /ota/ecus/execute-sim -> Handlers.ExecuteSimulatedInstall (ops; SIMULATED_ECU_PROVIDER execution)

Gate / authority (authorityruntime):
  ECUTargetBindingGate.BindTargetECU  (fail-closed: vehicle/gateway coherence, ECU existence,
                                       hardware-profile match, from_version==current_version, replay guard;
                                       computes + persists compatibility_digest SERVER-SIDE, never trusts client)
  SimulatedECUProvider.ExecuteInstall (SIMULATED_ECU_PROVIDER: validates BOUND target is live + same
                                       release/vehicle/ECU, marks binding BOUND->EXECUTED)

Schema (migration up88):
  ota_vehicle_ecus   PK(vehicle_id, ecu_id); CHECK ecu_role IN (ecu-adas, ecu-body, ecu-ivi);
                     CHECK status IN (ACTIVE, SUSPENDED, REVOKED, EXPIRED)
  ota_target_ecus    UNIQUE(release_digest, target_vehicle, target_ecu); CHECK status IN (BOUND, UNBOUND, EXECUTED)

Upstream consumers: RM2-07D (OTAPermit issuer) reads this binding + its compatibility_digest as
the lawful release->target-ECU pre-condition. Execution later feeds the OTA governance chain
(07E/07F/07G) via the SIMULATED_ECU_PROVIDER.
