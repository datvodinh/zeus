package capture

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
	"unsafe"
)

// darwinHost holds an unlinked shm_open object and two pipes. The fork's ends stay open here too, so every restart
// of the fork gets the same three descriptors.
type darwinHost struct {
	mem        []byte
	shm        *os.File
	outR, outW *os.File
	ctlR, ctlW *os.File
	wake       chan struct{}
}

func newHost() (host, error) {
	name, err := syscall.BytePtrFromString(fmt.Sprintf("/capture-%d-%d", os.Getpid(), time.Now().UnixNano()%1e6))
	if err != nil {
		return nil, err
	}
	// shm_open has no wrapper in syscall or x/sys on macOS; the call goes through libc's syscall(), so no cgo.
	fd, _, errno := syscall.Syscall(syscall.SYS_SHM_OPEN, uintptr(unsafe.Pointer(name)), //nolint:gosec // G103: a C string for shm_open
		uintptr(syscall.O_RDWR|syscall.O_CREAT|syscall.O_EXCL), 0o600)
	if errno != 0 {
		return nil, fmt.Errorf("shm_open: %w", errno)
	}
	_, _, _ = syscall.Syscall(syscall.SYS_SHM_UNLINK, uintptr(unsafe.Pointer(name)), 0, 0) //nolint:gosec // G103: a C string for shm_unlink
	shm := os.NewFile(fd, "segment")
	h := &darwinHost{shm: shm, wake: make(chan struct{}, 1)}
	if err := h.open(); err != nil {
		h.close()
		return nil, err
	}
	go h.readWakes()
	return h, nil
}

func (h *darwinHost) open() error {
	if err := syscall.Ftruncate(int(h.shm.Fd()), SegmentSize); err != nil {
		return fmt.Errorf("size the segment: %w", err)
	}
	mem, err := syscall.Mmap(int(h.shm.Fd()), 0, SegmentSize, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		return fmt.Errorf("map the segment: %w", err)
	}
	h.mem = mem
	if h.outR, h.outW, err = os.Pipe(); err != nil {
		return err
	}
	h.ctlR, h.ctlW, err = os.Pipe()
	return err
}

func (h *darwinHost) readWakes() {
	b := make([]byte, 64)
	for {
		if _, err := h.outR.Read(b); err != nil {
			return
		}
		select {
		case h.wake <- struct{}{}:
		default:
		}
	}
}

func (h *darwinHost) memory() []byte { return h.mem }

func (h *darwinHost) waitOutput(d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-h.wake:
	case <-t.C:
	}
}

// ringControl writes one byte; a full pipe already wakes the fork, so a write that would block is dropped.
func (h *darwinHost) ringControl() {
	_ = h.ctlW.SetWriteDeadline(time.Now().Add(time.Millisecond))
	_, _ = h.ctlW.Write([]byte{1})
}

func (h *darwinHost) command(bin string, args []string, display bool) *exec.Cmd {
	a := []string{"--shm-handle", "3", "--output-wake", "4"}
	files := []*os.File{h.shm, h.outW}
	if display {
		a = append(a, "--control-wake", "5")
		files = append(files, h.ctlR)
	}
	cmd := exec.Command(bin, append(a, args...)...)
	cmd.ExtraFiles = files
	return cmd
}

func (h *darwinHost) close() {
	if h.mem != nil {
		_ = syscall.Munmap(h.mem)
	}
	for _, f := range []*os.File{h.shm, h.outR, h.outW, h.ctlR, h.ctlW} {
		if f != nil {
			_ = f.Close()
		}
	}
}
