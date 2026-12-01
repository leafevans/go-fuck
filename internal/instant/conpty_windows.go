//go:build windows

package instant

import (
	"fmt"
	"os"
	"os/exec"
	"sync"
	"syscall"

	"github.com/charmbracelet/x/conpty"
	"golang.org/x/sys/windows"
)

const waitInfinite = 0xFFFFFFFF

// Resolve lazily so older Windows installations can fall back without ConPTY.
var kernel32DLL = syscall.NewLazyDLL("kernel32.dll")

func conPTYAvailable() bool {
	for _, name := range []string{"CreatePseudoConsole", "ResizePseudoConsole", "ClosePseudoConsole", "InitializeProcThreadAttributeList", "DeleteProcThreadAttributeList", "UpdateProcThreadAttribute"} {
		if err := kernel32DLL.NewProc(name).Find(); err != nil {
			return false
		}
	}
	return true
}

// coordinate is the COORD structure of the Windows console API.
type coordinate struct{ X, Y int16 }

// conPTY adapts the library's console/process setup to the session coordinator.
// Adapter-owned os.Files keep IO independent of the library console lifetime.
type conPTY struct {
	console *conpty.ConPty
	in, out *os.File
	process syscall.Handle
	mu      sync.Mutex // serializes the complete Resize and Close operations
	closed  bool
}

func startConPTY(commandLine string, size coordinate) (*conPTY, error) {
	// Parse only to find the executable. CmdLine below must remain byte-for-byte
	// unchanged: cmd.exe and PowerShell do not share Go's argument quoting rules.
	args, err := windows.DecomposeCommandLine(commandLine)
	if err != nil {
		return nil, err
	}
	if len(args) == 0 || args[0] == "" {
		return nil, fmt.Errorf("empty logged shell command")
	}
	executable, err := exec.LookPath(args[0])
	if err != nil {
		return nil, err
	}

	// Own pipe creation so all four handles can be reclaimed if setup fails.
	// Transfer only slave ends to the library. In pinned x/conpty v0.2.0 the
	// master slots are used solely by its IO/accessors/Close, never Spawn. Zero
	// master slots prevent a hidden reader from retaining the output pipe if
	// our read fails; closing our os.File then really disconnects the reader.
	// We never use library IO; CloseHandle(0) errors from library Close are
	// intentionally ignored. Re-audit this ownership contract on upgrades.
	var inputRead, inputWrite, outputRead, outputWrite syscall.Handle
	if err := syscall.CreatePipe(&inputRead, &inputWrite, nil, 0); err != nil {
		return nil, fmt.Errorf("create the input pipe: %w", err)
	}
	if err := syscall.CreatePipe(&outputRead, &outputWrite, nil, 0); err != nil {
		closeHandles(inputRead, inputWrite)
		return nil, fmt.Errorf("create the output pipe: %w", err)
	}
	console, err := conpty.NewWithPipes(uintptr(inputRead), 0, 0, uintptr(outputWrite), int(size.X), int(size.Y), 0)
	if err != nil {
		// x/conpty v0.2.0 does not return its partial object: failures in
		// attribute-list allocation/update leak its hidden HPCON (and possibly
		// attribute list). We can reclaim the supplied pipes, but cannot repair
		// that upstream constructor limitation through its public API.
		closeHandles(inputRead, inputWrite, outputRead, outputWrite)
		return nil, err
	}
	c := &conPTY{
		console: console,
		in:      os.NewFile(uintptr(inputWrite), "conpty-input"),
		out:     os.NewFile(uintptr(outputRead), "conpty-output"),
	}
	_, process, err := console.Spawn(executable, nil, &syscall.ProcAttr{Sys: &syscall.SysProcAttr{CmdLine: commandLine}})
	if err != nil {
		c.in.Close()
		c.out.Close()
		c.closeConsole()
		return nil, err
	}
	c.process = syscall.Handle(process)
	return c, nil
}

func (c *conPTY) wait() shellExit {
	if _, err := syscall.WaitForSingleObject(c.process, waitInfinite); err != nil {
		return shellExit{1, fmt.Errorf("wait for the logged shell: %w", err)}
	}
	var code uint32
	if err := syscall.GetExitCodeProcess(c.process, &code); err != nil {
		return shellExit{1, fmt.Errorf("get the logged shell exit code: %w", err)}
	}
	return shellExit{code: int(code)}
}

func (c *conPTY) resize(size coordinate) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return fmt.Errorf("ResizePseudoConsole failed: the pseudo console is closed")
	}
	return c.console.Resize(int(size.X), int(size.Y))
}

// Called concurrently with output draining; it must not close our master files.
func (c *conPTY) closeConsole() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return
	}
	c.closed = true
	_ = c.console.Close()
}

func closeHandles(handles ...syscall.Handle) {
	for _, handle := range handles {
		if handle != 0 {
			_ = syscall.CloseHandle(handle)
		}
	}
}
