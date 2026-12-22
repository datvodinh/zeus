package snapshots

import (
	"errors"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	kernel32         = windows.NewLazySystemDLL("kernel32.dll")
	getLastInputInfo = user32.NewProc("GetLastInputInfo")
	openInputDesktop = user32.NewProc("OpenInputDesktop")
	closeDesktop     = user32.NewProc("CloseDesktop")
	getTickCount     = kernel32.NewProc("GetTickCount")
)

// desktopSwitch is the right a program needs on the input desktop to switch to it; only the desktop of the signed-in
// person grants it, not the lock screen's.
const desktopSwitch = 0x0100

type lastInput struct{ size, time uint32 }

// Support is why this computer cannot take pictures: none, Windows has the screen copy.
func Support() string { return "" }

func Can() string { return "" }

// Read gives the time since the last input and whether the lock screen has the input desktop.
func Read() (Reading, error) {
	li := lastInput{size: uint32(unsafe.Sizeof(lastInput{}))}
	//nolint:gosec // G103: GetLastInputInfo fills the struct it is handed
	if r, _, err := getLastInputInfo.Call(uintptr(unsafe.Pointer(&li))); r == 0 {
		return Reading{}, errors.Join(errors.New("snapshots: no last input time"), err)
	}
	tick, _, _ := getTickCount.Call()
	idle := time.Duration(uint32(tick)-li.time) * time.Millisecond
	h, _, _ := openInputDesktop.Call(0, 0, desktopSwitch)
	if h == 0 {
		return Reading{SinceInput: idle, Locked: true}, nil
	}
	_, _, _ = closeDesktop.Call(h)
	return Reading{SinceInput: idle}, nil
}
