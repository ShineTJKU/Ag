package config

import "testing"

func TestLoadDefaultsAndValidation(t *testing.T) {
	env := map[string]string{
		"AEGIS_GATEWAY_ID":       "gw-01",
		"AEGIS_VEHICLE_ID":       "vehicle-01",
		"AEGIS_TRUST_ANCHOR_PEM": "anchor",
	}
	getenv := func(k string) string { return env[k] }
	cfg, err := Load(getenv)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.ListenAddr != "127.0.0.1:8090" {
		t.Fatalf("default listen addr wrong: %s", cfg.ListenAddr)
	}
	if cfg.VehicleBackend != "simulator" {
		t.Fatalf("default backend wrong: %s", cfg.VehicleBackend)
	}
	if cfg.DemoTruth {
		t.Fatal("DemoTruth must default false (fail closed)")
	}
}

func TestLoadMissingMandatoryFailsClosed(t *testing.T) {
	getenv := func(string) string { return "" }
	if _, err := Load(getenv); err == nil {
		t.Fatal("missing mandatory config must fail closed")
	}
}

func TestOVBBackendRequiresBridgeURL(t *testing.T) {
	env := map[string]string{
		"AEGIS_GATEWAY_ID": "gw-01", "AEGIS_VEHICLE_ID": "v-1",
		"AEGIS_TRUST_ANCHOR_PEM": "a", "AEGIS_VEHICLE_BACKEND": "ovb",
	}
	getenv := func(k string) string { return env[k] }
	if _, err := Load(getenv); err == nil {
		t.Fatal("ovb backend without bridge URL must fail closed")
	}
	env["AEGIS_OVB_BRIDGE_URL"] = "http://ovb:9301"
	if _, err := Load(getenv); err != nil {
		t.Fatalf("ovb backend with bridge URL should load: %v", err)
	}
}
