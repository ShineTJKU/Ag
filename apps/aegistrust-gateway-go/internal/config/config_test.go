package config

import "testing"

func TestDefaultConfigIsFailClosed(t *testing.T) {
	c := Load(func(string) string { return "" })
	if err := c.Validate(); err == nil {
		t.Fatal("empty configuration must not validate")
	}
	status := c.Readiness(false)
	if status.Ready {
		t.Fatal("empty configuration must not be ready")
	}
}

func TestExplicitConfigCanBeReadyWhenJournalIsReady(t *testing.T) {
	values := map[string]string{
		"AEGIS_GATEWAY_DATABASE_PATH":  "gateway.db",
		"AEGIS_GATEWAY_ID":             "gateway-1",
		"AEGIS_AUTHORITY_TRUST_ANCHOR": "anchor-1",
		"AEGIS_KERI_VERIFIER_URL":      "http://127.0.0.1:8600",
		"AEGIS_VEHICLE_ADAPTER":        "simulator",
		"AEGIS_GATEWAY_KEY_PROVIDER":   "file-explicit",
	}
	c := Load(func(key string) string { return values[key] })
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if !c.Readiness(true).Ready {
		t.Fatal("explicit configuration should be ready with a live journal")
	}
}
