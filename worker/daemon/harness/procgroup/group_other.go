//go:build !linux

package procgroup

import (
	"os"
	"syscall"
)

func into(*syscall.SysProcAttr, *os.File) {}
