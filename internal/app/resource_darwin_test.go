package app

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

// The status bar's figure comes from the system, not the Go runtime.
func TestDarwinFootprintIsRead(t *testing.T) {
	const subprocessEnv = "UGITGO_DARWIN_FOOTPRINT_SUBPROCESS"
	if os.Getenv(subprocessEnv) != "1" {
		executable, err := os.Executable()
		if err != nil {
			t.Fatalf("resolve test executable: %v", err)
		}
		cmd := exec.Command(
			executable,
			"-test.run=^TestDarwinFootprintIsRead$",
			"-test.count=1",
			"-test.v",
		)
		cmd.Env = append(os.Environ(), subprocessEnv+"=1")
		output, runErr := cmd.CombinedOutput()
		text := "\n" + string(output)
		ran := strings.Contains(text, "\n=== RUN   TestDarwinFootprintIsRead\n")
		passed := strings.Contains(text, "\n--- PASS: TestDarwinFootprintIsRead (")
		if runErr != nil || !ran || !passed {
			t.Fatalf("footprint subprocess failed: %v (ran=%t, passed=%t)", runErr, ran, passed)
		}
		return
	}

	held := privateMemoryOfSelf()
	if held < 1<<20 || held > 1<<40 {
		t.Fatalf("footprint = %d", held)
	}
	const size = 200 << 20
	block := make([]byte, size)
	page := os.Getpagesize()
	for i := 0; i < len(block); i += page {
		block[i] = 1
	}
	grown := privateMemoryOfSelf()
	runtime.KeepAlive(block)
	if grown < held+size/2 {
		t.Fatalf("footprint went from %d to %d after touching %d bytes", held, grown, size)
	}
}

// The graphics driver's memory is read from the same measurement and stays
// within the footprint.
func TestDarwinGraphicsMemoryIsApart(t *testing.T) {
	footprint, graphics := selfMemory()
	if footprint == 0 || graphics > footprint {
		t.Fatalf("footprint = %d, graphics = %d", footprint, graphics)
	}
}
