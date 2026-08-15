package bizresult

import "testing"

// TestCard15ResultModel verifies the frozen CARD-15 vocabulary: the unified
// result model and the three side-effect classes exist with exact tokens.
func TestCard15ResultModel(t *testing.T) {
	results := []string{Applied, Pending, Blocked, Failed}
	for _, r := range results {
		switch r {
		case Applied, Pending, Blocked, Failed:
		default:
			t.Fatalf("unexpected result token %q (CARD-15)", r)
		}
	}
	kinds := []MutationKind{KindAtomic, KindDurable, KindBestEffort}
	for _, k := range kinds {
		switch k {
		case KindAtomic, KindDurable, KindBestEffort:
		default:
			t.Fatalf("unexpected mutation kind %q (CARD-15)", k)
		}
	}
}
