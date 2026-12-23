package apart

import "golang.org/x/sys/windows"

func alive(pid int) bool {
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return false
	}
	defer func() { _ = windows.CloseHandle(h) }()
	got, _ := windows.WaitForSingleObject(h, 0)
	return got == uint32(windows.WAIT_TIMEOUT)
}

// leads: there are no sessions of this kind.
func leads(int) bool { return true }

func self(pid int) Proc {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return Proc{}
	}
	defer func() { _ = windows.CloseHandle(h) }()
	return Proc{PID: pid, ID: started(h)}
}
