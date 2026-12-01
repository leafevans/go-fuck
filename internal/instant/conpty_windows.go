//go:build windows

package instant

import (
	"fmt"
	"os"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// kernel32 procedures used to detect ConPTY support. The typed x/sys wrappers
// resolve these symbols lazily and panic when one is missing, so probe first
// and fall back cleanly on Windows versions without ConPTY.
var kernel32DLL = windows.NewLazySystemDLL("kernel32.dll")

var conPTYProcedures = []string{
	"CreatePseudoConsole",
	"ResizePseudoConsole",
	"ClosePseudoConsole",
	"InitializeProcThreadAttributeList",
	"DeleteProcThreadAttributeList",
	"UpdateProcThreadAttribute",
}

// conPTYAvailable reports whether the ConPTY API is available.
func conPTYAvailable() bool {
	for _, name := range conPTYProcedures {
		if err := kernel32DLL.NewProc(name).Find(); err != nil {
			return false
		}
	}
	return true
}

// coordinate is the COORD structure of the Windows console API.
type coordinate = windows.Coord

// conPTY is a pseudo console with a shell process attached to it.
//
// The adapter owns the pipe ends that talk to the console and keeps the process
// handle for waiting and for terminating its own child. Every construction
// failure path closes the handles created so far.
type conPTY struct {
	hpc     windows.Handle
	in, out *os.File
	process windows.Handle

	mu     sync.Mutex // serializes the complete Resize and Close operations
	closed bool
}

// pseudoConsoleAttribute reinterprets an HPCON as the process attribute value.
//
// Most process attributes take a pointer to the value. The pseudoconsole
// attribute is different: per the Microsoft ConPTY sample, lpValue is the HPCON
// handle itself. Passing &hpc makes CreateProcess start the shell with an
// invalid pseudoconsole handle (STATUS_DLL_INIT_FAILED).
func pseudoConsoleAttribute(hpc windows.Handle) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&hpc))
}

// startConPTY starts commandLine on a new pseudo console.
func startConPTY(commandLine string, size coordinate) (*conPTY, error) {
	var inputRead, inputWrite windows.Handle
	if err := windows.CreatePipe(&inputRead, &inputWrite, nil, 0); err != nil {
		return nil, fmt.Errorf("create the input pipe: %w", err)
	}

	var outputRead, outputWrite windows.Handle
	if err := windows.CreatePipe(&outputRead, &outputWrite, nil, 0); err != nil {
		closeHandles(inputRead, inputWrite)
		return nil, fmt.Errorf("create the output pipe: %w", err)
	}

	fail := func(err error) (*conPTY, error) {
		closeHandles(inputRead, inputWrite, outputRead, outputWrite)
		return nil, err
	}

	var hpc windows.Handle
	if err := windows.CreatePseudoConsole(size, inputRead, outputWrite, 0, &hpc); err != nil {
		return fail(fmt.Errorf("create the pseudo console: %w", err))
	}

	attrs, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		windows.ClosePseudoConsole(hpc)
		return fail(fmt.Errorf("allocate the thread attribute list: %w", err))
	}

	if err := attrs.Update(
		windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE,
		pseudoConsoleAttribute(hpc),
		unsafe.Sizeof(hpc),
	); err != nil {
		attrs.Delete()
		windows.ClosePseudoConsole(hpc)
		return fail(fmt.Errorf("attach the pseudo console: %w", err))
	}

	commandLinePtr, err := windows.UTF16PtrFromString(commandLine)
	if err != nil {
		attrs.Delete()
		windows.ClosePseudoConsole(hpc)
		return fail(err)
	}

	// STARTF_USESTDHANDLES is what makes the child use the handles created by the
	// pseudo console. Without it the shell attaches to the caller's own console
	// and its output never reaches the pseudo console pipes.
	startup := windows.StartupInfoEx{
		StartupInfo: windows.StartupInfo{
			Cb:    uint32(unsafe.Sizeof(windows.StartupInfoEx{})),
			Flags: windows.STARTF_USESTDHANDLES,
		},
		ProcThreadAttributeList: attrs.List(),
	}
	var process windows.ProcessInformation
	// A nil environment inherits the caller's; the attribute list needs the
	// extended startup information flag.
	flags := uint32(windows.EXTENDED_STARTUPINFO_PRESENT)
	if err := windows.CreateProcess(nil, commandLinePtr, nil, nil, false, flags, nil, nil,
		&startup.StartupInfo, &process); err != nil {
		attrs.Delete()
		windows.ClosePseudoConsole(hpc)
		return fail(fmt.Errorf("start the logged shell: %w", err))
	}

	// The attribute list is only needed while CreateProcess starts the child.
	attrs.Delete()
	_ = windows.CloseHandle(process.Thread)

	// The pseudo console owns its copies of the pipe ends now. Keeping the
	// caller's copies open would hide EOF until the host closed them.
	closeHandles(inputRead, outputWrite)

	in := os.NewFile(uintptr(inputWrite), "conpty-input")
	out := os.NewFile(uintptr(outputRead), "conpty-output")
	if in == nil || out == nil {
		closeHandles(inputWrite, outputRead)
		_ = windows.TerminateProcess(process.Process, 1)
		windows.ClosePseudoConsole(hpc)
		return nil, fmt.Errorf("wrap the pseudo console pipes")
	}

	return &conPTY{
		hpc:     hpc,
		in:      in,
		out:     out,
		process: process.Process,
	}, nil
}

// wait waits for the logged shell and returns its exit code.
func (c *conPTY) wait() shellExit {
	if _, err := windows.WaitForSingleObject(c.process, windows.INFINITE); err != nil {
		return shellExit{1, fmt.Errorf("wait for the logged shell: %w", err)}
	}
	var code uint32
	if err := windows.GetExitCodeProcess(c.process, &code); err != nil {
		return shellExit{1, fmt.Errorf("get the logged shell exit code: %w", err)}
	}
	return shellExit{code: int(code)}
}

// resize resizes the pseudo console. It is serialized with closeConsole.
func (c *conPTY) resize(size coordinate) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return fmt.Errorf("ResizePseudoConsole failed: the pseudo console is closed")
	}
	if err := windows.ResizePseudoConsole(c.hpc, size); err != nil {
		return fmt.Errorf("ResizePseudoConsole failed: %w", err)
	}
	return nil
}

// closeConsole shuts down the pseudoconsole. It is called concurrently with the
// output draining loop and never closes the adapter-owned master pipes.
func (c *conPTY) closeConsole() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return
	}
	c.closed = true
	windows.ClosePseudoConsole(c.hpc)
}

// closeHandles closes the given handles, ignoring invalid ones.
func closeHandles(handles ...windows.Handle) {
	for _, handle := range handles {
		if handle != 0 {
			_ = windows.CloseHandle(handle)
		}
	}
}
