//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	kernel32                    = syscall.NewLazyDLL("kernel32.dll")
	procSetThreadExecutionState = kernel32.NewProc("SetThreadExecutionState")
	procGetSystemPowerStatus    = kernel32.NewProc("GetSystemPowerStatus")
	procCreateMutexW            = kernel32.NewProc("CreateMutexW")
)

// SetThreadExecutionState flags (winbase.h).
const (
	esContinuous     = 0x80000000
	esSystemRequired = 0x00000001
	esDisplayReq     = 0x00000002
)

const errorAlreadyExists = 183

// systemPowerStatus mirrors SYSTEM_POWER_STATUS.
type systemPowerStatus struct {
	ACLineStatus        byte
	BatteryFlag         byte
	BatteryLifePercent  byte
	SystemStatusFlag    byte
	BatteryLifeTime     uint32
	BatteryFullLifeTime uint32
}

// setExecutionState asks Windows to keep the system (and optionally the
// display) awake. ES_CONTINUOUS makes it stick until the next call on the
// same OS thread, so callers must runtime.LockOSThread.
func setExecutionState(hold, display bool) error {
	flags := uintptr(esContinuous)
	if hold {
		flags |= esSystemRequired
		if display {
			flags |= esDisplayReq
		}
	}
	r, _, err := procSetThreadExecutionState.Call(flags)
	if r == 0 {
		return fmt.Errorf("SetThreadExecutionState: %w", err)
	}
	return nil
}

// powerSource reads whether we are on AC or battery.
func powerSource() (PowerSource, int) {
	var s systemPowerStatus
	r, _, _ := procGetSystemPowerStatus.Call(uintptr(unsafe.Pointer(&s)))
	if r == 0 {
		return PowerUnknown, -1
	}
	pct := int(s.BatteryLifePercent)
	if pct == 255 {
		pct = -1
	}
	switch s.ACLineStatus {
	case 1:
		return PowerAC, pct
	case 0:
		return PowerBattery, pct
	default:
		return PowerUnknown, pct
	}
}

// singleInstance holds a named mutex for the life of the process; it reports
// false when another nosleep is already running in this session.
func singleInstance(name string) (bool, error) {
	p, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return false, err
	}
	h, _, callErr := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(p)))
	if h == 0 {
		return false, fmt.Errorf("CreateMutexW: %w", callErr)
	}
	if errno, ok := callErr.(syscall.Errno); ok && errno == errorAlreadyExists {
		return false, nil
	}
	return true, nil // handle intentionally kept open until exit
}
