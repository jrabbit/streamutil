package run

import (
	"log"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

func RunThat(that *exec.Cmd) {
	that.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: windows.CREATE_NEW_PROCESS_GROUP,
	}
	err2 := that.Run()
	if err2 != nil {
		log.Fatal(err2)
	}
}

func StartThat(that *exec.Cmd) {
	that.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: windows.CREATE_NEW_PROCESS_GROUP,
	}
	err := that.Start()
	if err != nil {
		log.Fatal(err)
	}
}
