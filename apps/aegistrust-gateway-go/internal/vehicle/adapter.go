package vehicle

import "context"

// Slot identifies the inactive/active A-B OTA partitions. The OTA engine
// selects the inactive slot; callers cannot direct writes to the active slot.
type Slot string

const (
	SlotA Slot = "A"
	SlotB Slot = "B"
)

func (s Slot) Other() Slot {
	if s == SlotA {
		return SlotB
	}
	return SlotA
}

// Attestation is returned by the vehicle security boundary after activation.
// A file or UI flag is never sufficient to complete an OTA operation.
type Attestation struct {
	DeviceID   string `json:"device_id"`
	Slot       Slot  `json:"slot"`
	PayloadHash string `json:"payload_hash"`
	Verified   bool  `json:"verified"`
}

// Adapter is the only OTA write boundary. Implementations may be Android
// Automotive/VHAL-backed or a simulator, but must keep slot writes local.
type Adapter interface {
	CurrentSlot(context.Context) (Slot, error)
	Prepare(context.Context, Slot, string) error
	WriteChunk(context.Context, Slot, int, []byte) error
	Activate(context.Context, Slot, string) error
	Attest(context.Context, Slot, string) (Attestation, error)
}
