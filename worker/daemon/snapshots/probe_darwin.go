package snapshots

import (
	"errors"
	"sync"
	"time"

	"github.com/ebitengine/purego"
)

const (
	combinedSessionState = 0
	anyInputEventType    = ^uint32(0)
	utf8Encoding         = 0x08000100
)

var cg struct {
	once         sync.Once
	err          error
	sinceInput   func(state int32, event uint32) float64
	session      func() uintptr
	preflight    func() bool
	request      func() bool
	makeString   func(alloc uintptr, s string, enc uint32) uintptr
	dictValue    func(dict, key uintptr) uintptr
	boolValue    func(uintptr) bool
	release      func(uintptr)
	hasPreflight bool
}

func load() error {
	cg.once.Do(func() {
		g, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_NOW)
		if err != nil {
			cg.err = err
			return
		}
		f, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_NOW)
		if err != nil {
			cg.err = err
			return
		}
		purego.RegisterLibFunc(&cg.sinceInput, g, "CGEventSourceSecondsSinceLastEventType")
		purego.RegisterLibFunc(&cg.session, g, "CGSessionCopyCurrentDictionary")
		if sym, _ := purego.Dlsym(g, "CGPreflightScreenCaptureAccess"); sym != 0 {
			purego.RegisterLibFunc(&cg.preflight, g, "CGPreflightScreenCaptureAccess")
			purego.RegisterLibFunc(&cg.request, g, "CGRequestScreenCaptureAccess")
			cg.hasPreflight = true
		}
		purego.RegisterLibFunc(&cg.makeString, f, "CFStringCreateWithCString")
		purego.RegisterLibFunc(&cg.dictValue, f, "CFDictionaryGetValue")
		purego.RegisterLibFunc(&cg.boolValue, f, "CFBooleanGetValue")
		purego.RegisterLibFunc(&cg.release, f, "CFRelease")
	})
	return cg.err
}

// Support is why this computer cannot take pictures: none at start; Screen Recording is asked for when they are on.
func Support() string { return "" }

var asked sync.Once

// Can says permission until the person has allowed Screen Recording to the daemon. It asks once per run, which
// shows macOS's own dialog; asking again would only repeat it.
func Can() string {
	if load() != nil || !cg.hasPreflight || cg.preflight() {
		return ""
	}
	asked.Do(func() { cg.request() })
	return "permission"
}

// Read gives the time since the last input of the whole session and whether the screen is locked. A session macOS
// does not describe, such as one over ssh, cannot be told, so it takes no picture.
func Read() (Reading, error) {
	if err := load(); err != nil {
		return Reading{}, err
	}
	dict := cg.session()
	if dict == 0 {
		return Reading{}, errors.New("snapshots: no login session")
	}
	defer cg.release(dict)
	key := cg.makeString(0, "CGSSessionScreenIsLocked", utf8Encoding)
	defer cg.release(key)
	v := cg.dictValue(dict, key)
	return Reading{
		SinceInput: time.Duration(cg.sinceInput(combinedSessionState, anyInputEventType) * float64(time.Second)),
		Locked:     v != 0 && cg.boolValue(v),
	}, nil
}
