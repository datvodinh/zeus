package procgroup

import (
	"os"
	"syscall"
)

func into(attr *syscall.SysProcAttr, group *os.File) {
	attr.UseCgroupFD, attr.CgroupFD = true, int(group.Fd())
}
