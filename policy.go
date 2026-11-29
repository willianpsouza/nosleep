package main

// PowerSource is where the machine is drawing power from right now.
type PowerSource int

const (
	PowerUnknown PowerSource = iota
	PowerAC
	PowerBattery
)

func (p PowerSource) String() string {
	switch p {
	case PowerAC:
		return "tomada"
	case PowerBattery:
		return "bateria"
	default:
		return "desconhecida"
	}
}

// Policy decides whether we should be holding the "system required" request.
type Policy struct {
	// ACOnly releases the hold while running on battery, so the laptop can
	// still sleep (and not drain) when unplugged.
	ACOnly bool
}

// ShouldHold reports whether sleep must be blocked for the given power source.
// An unknown source is treated as AC: failing open (staying awake) is the safe
// choice for a machine that is meant to keep serving SSH.
func (p Policy) ShouldHold(src PowerSource) bool {
	if !p.ACOnly {
		return true
	}
	return src != PowerBattery
}
