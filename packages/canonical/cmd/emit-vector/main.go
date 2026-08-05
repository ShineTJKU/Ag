package main

import (
	"crypto/sha256"
	"fmt"

	canonical "aegisdrive/canonical"
)

func main() {
	sid, err := canonical.SchemaIDHex(canonical.TypeTrustEvent, 1)
	if err != nil { panic(err) }
	fmt.Println("schema_id =", sid)

	ev := &canonical.TrustEvent{
		SchemaVersion: 1,
		TrustEventID: "0x1111111111111111111111111111111111111111111111111111111111111111",
		TrustSubjectID: "0x2222222222222222222222222222222222222222222222222222222222222222",
		EventType: "SETTLEMENT_RESULT",
		Severity: "LOW",
		Status: "FINALIZED",
		EvidenceRoot: "0x3333333333333333333333333333333333333333333333333333333333333333",
	}
	d, payload, err := ev.Hash()
	if err != nil { panic(err) }
	fmt.Println("payload len =", len(payload))
	fmt.Println("canonical_hex =", fmt.Sprintf("%x", payload))
	fmt.Println("sha256 =", d)

	// also print the raw envelope preimage for reference
	params, _ := canonical.TrustEventParams(1)
	pre := params.Begin(payload)
	sum := sha256.Sum256(pre)
	fmt.Println("preimage_hex(domain||sid||ver||algo||len||bytes) len=", len(pre), "sum=", fmt.Sprintf("%x", sum[:]))
}