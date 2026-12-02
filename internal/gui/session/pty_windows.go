package session

import (
	"os"
	"slices"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"golang.org/x/sys/windows"
)

var kernel32 = windows.NewLazySystemDLL("kernel32.dll")
var createPseudoConsole = kernel32.NewProc("CreatePseudoConsole")
var updateThreadAttributes = kernel32.NewProc("UpdateProcThreadAttribute")

type windowsTerminal struct {
	in, out   *os.File
	console   windows.Handle
	job       windows.Handle
	process   windows.Handle
	closeOnce sync.Once
	consoleMu sync.Mutex
}

func terminalSupported() bool {
	return createPseudoConsole.Find() == nil && updateThreadAttributes.Find() == nil
}

func startTerminal(path string, args []string, dir string, cols, rows uint16) (process, error) {
	if !terminalSupported() {
		return nil, ErrUnavailable
	}
	app, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	argv := append([]string{path}, args...)
	for i, arg := range argv {
		argv[i] = syscall.EscapeArg(arg)
	}
	commandLine, err := windows.UTF16PtrFromString(strings.Join(argv, " "))
	if err != nil {
		return nil, err
	}
	folder, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return nil, err
	}

	environment := slices.DeleteFunc(drivers.WithoutClaudeSession(os.Environ()), func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		return strings.EqualFold(key, "TERM")
	})
	environment = append(environment, "TERM=xterm-256color")
	// CreateProcess requires a sorted, double-NUL-terminated environment block.
	slices.SortFunc(environment, func(a, b string) int {
		left, _, _ := strings.Cut(a, "=")
		right, _, _ := strings.Cut(b, "=")
		return strings.Compare(strings.ToUpper(left), strings.ToUpper(right))
	})
	var envBlock []uint16
	for _, entry := range environment {
		encoded, err := windows.UTF16FromString(entry)
		if err != nil {
			return nil, err
		}
		envBlock = append(envBlock, encoded...)
	}
	if len(envBlock) == 0 {
		envBlock = append(envBlock, 0)
	}
	envBlock = append(envBlock, 0)

	stdin, in, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer stdin.Close()
	out, stdout, err := os.Pipe()
	if err != nil {
		in.Close()
		return nil, err
	}
	defer stdout.Close()
	success := false
	defer func() {
		if !success {
			in.Close()
			out.Close()
		}
	}()

	var console windows.Handle
	size := windows.Coord{X: int16(cols), Y: int16(rows)}
	if err := windows.CreatePseudoConsole(size, windows.Handle(stdin.Fd()), windows.Handle(stdout.Fd()), 0, &console); err != nil {
		return nil, err
	}
	defer func() {
		if !success {
			windows.ClosePseudoConsole(console)
		}
	}()

	attrs, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		return nil, err
	}
	defer attrs.Delete()
	// The Windows API requires the opaque HPCON by value (not a Go pointer).
	ok, _, callErr := updateThreadAttributes.Call(uintptr(unsafe.Pointer(attrs.List())), 0,
		windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE, uintptr(console), unsafe.Sizeof(console), 0, 0)
	if ok == 0 {
		return nil, callErr
	}
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		if !success {
			windows.CloseHandle(job)
		}
	}()
	limits := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits))); err != nil {
		return nil, err
	}

	var info windows.ProcessInformation
	startup := windows.StartupInfoEx{ProcThreadAttributeList: attrs.List()}
	startup.Cb = uint32(unsafe.Sizeof(startup))
	// With zero standard handles, ConPTY supplies its console handles even
	// when the parent has redirected stdin, stdout, or stderr.
	startup.Flags = windows.STARTF_USESTDHANDLES
	// Assign the process to a job before it can launch children.
	flags := uint32(windows.EXTENDED_STARTUPINFO_PRESENT | windows.CREATE_SUSPENDED | windows.CREATE_UNICODE_ENVIRONMENT)
	if err := windows.CreateProcess(app, commandLine, nil, nil, false, flags, &envBlock[0], folder, &startup.StartupInfo, &info); err != nil {
		return nil, err
	}
	defer windows.CloseHandle(info.Thread)
	defer func() {
		if !success {
			_ = windows.TerminateProcess(info.Process, 1)
			windows.CloseHandle(info.Process)
		}
	}()
	if err := windows.AssignProcessToJobObject(job, info.Process); err != nil {
		return nil, err
	}
	if _, err := windows.ResumeThread(info.Thread); err != nil {
		return nil, err
	}
	success = true
	return &windowsTerminal{in: in, out: out, console: console, job: job, process: info.Process}, nil
}

func (p *windowsTerminal) Read(data []byte) (int, error) {
	n, err := p.out.Read(data)
	if err != nil {
		p.out.Close()
	}
	return n, err
}

func (p *windowsTerminal) Write(data []byte) (int, error) { return p.in.Write(data) }

func (p *windowsTerminal) Resize(cols, rows uint16) error {
	p.consoleMu.Lock()
	defer p.consoleMu.Unlock()
	if p.console == 0 {
		return ErrUnavailable
	}
	return windows.ResizePseudoConsole(p.console, windows.Coord{X: int16(cols), Y: int16(rows)})
}

func (p *windowsTerminal) Wait() error {
	_, err := windows.WaitForSingleObject(p.process, windows.INFINITE)
	windows.CloseHandle(p.process)
	return err
}

func (p *windowsTerminal) Close() error {
	p.closeOnce.Do(func() {
		_ = windows.TerminateJobObject(p.job, 1)
		windows.CloseHandle(p.job)
		p.consoleMu.Lock()
		defer p.consoleMu.Unlock()
		windows.ClosePseudoConsole(p.console)
		p.console = 0
		p.in.Close()
	})
	return nil
}
