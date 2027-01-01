package sync

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
	"unsafe"
)

var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	ntdll    = syscall.NewLazyDLL("ntdll.dll")

	procCreateJobObject           = kernel32.NewProc("CreateJobObjectW")
	procAssignProcessToJobObject  = kernel32.NewProc("AssignProcessToJobObject")
	procTerminateJobObject        = kernel32.NewProc("TerminateJobObject")
	procQueryInformationJobObject = kernel32.NewProc("QueryInformationJobObject")
	procNtResumeProcess           = ntdll.NewProc("NtResumeProcess")
)

const (
	createSuspended             = 0x00000004 // CREATE_SUSPENDED
	jobBasicAccountingInfoClass = 1          // JobObjectBasicAccountingInformation
	terminatedExitCode          = 1
)

// jobAccounting は、JOBOBJECT_BASIC_ACCOUNTING_INFORMATION。
type jobAccounting struct {
	totalUserTime, totalKernelTime        int64
	periodUserTime, periodKernelTime      int64
	pageFaults, total, active, terminated uint32
}

// processTree は、起動したプロセスと、その子孫。ジョブオブジェクトでまとめる。
type processTree struct {
	job     syscall.Handle
	process *os.Process
}

// startTree は、cmd を起動する。子孫が漏れないように、止めた状態で起動し、ジョブに入れてから動かす。
func startTree(cmd *exec.Cmd) (*processTree, error) {
	job, _, err := procCreateJobObject.Call(0, 0)
	if job == 0 {
		return nil, os.NewSyscallError("CreateJobObject", err)
	}
	t := &processTree{job: syscall.Handle(job)}
	// 端末の Ctrl+C は mvksync だけが受け取り、go コマンドは stop で止める。
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createSuspended | syscall.CREATE_NEW_PROCESS_GROUP}
	if err := cmd.Start(); err != nil {
		t.close()
		return nil, err
	}
	t.process = cmd.Process
	if err := t.adopt(); err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait() // 強制終了したので、必ずエラーになる
		t.close()
		return nil, err
	}
	return t, nil
}

// adopt は、止まっているプロセスをジョブに入れて動かす。
func (t *processTree) adopt() error {
	var callErr error
	err := t.process.WithHandle(func(process uintptr) {
		if ok, _, err := procAssignProcessToJobObject.Call(uintptr(t.job), process); ok == 0 {
			callErr = os.NewSyscallError("AssignProcessToJobObject", err)
			return
		}
		// 戻り値は NTSTATUS（32ビット）で、負の値が失敗を示す。
		if status, _, _ := procNtResumeProcess.Call(process); int32(status) < 0 {
			callErr = fmt.Errorf("NtResumeProcess: NTSTATUS 0x%08X", uint32(status))
		}
	})
	return errors.Join(err, callErr)
}

// stop は、プロセスをすべて止め、終わるまで待つ。
func (t *processTree) stop() {
	if ok, _, _ := procTerminateJobObject.Call(uintptr(t.job), terminatedExitCode); ok == 0 {
		_ = t.process.Kill() // 少なくとも go コマンドは止める
	}
	for deadline := time.Now().Add(stopLimit); time.Now().Before(deadline); time.Sleep(stopInterval) {
		var info jobAccounting
		ok, _, _ := procQueryInformationJobObject.Call(uintptr(t.job), jobBasicAccountingInfoClass,
			uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info), 0)
		if ok != 0 && info.active == 0 {
			return
		}
	}
}

// close は、ジョブのハンドルを閉じる。動いているプロセスは止めない。
func (t *processTree) close() { _ = syscall.CloseHandle(t.job) }
