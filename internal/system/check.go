package system

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

// Memeriksa keberadaan file atau direktori
func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Memeriksa ketersediaan kernel module
func moduleAvailable(name string) bool {
	if pathExists("/sys/module/" + name) {
		return true
	}

	err := exec.Command("modinfo", name).Run()
	return err == nil
}

// Pengecekan kompatibilitas awal
func Check() bool {
	fmt.Println("================================")
	fmt.Println(" DroidEngine Compatibility Check")
	fmt.Println("================================")

	passed := 0
	total := 0

	check := func(name string, result bool) {
		total++

		if result {
			fmt.Printf("[PASS] %s\n", name)
			passed++
		} else {
			fmt.Printf("[FAIL] %s\n", name)
		}
	}

	check("Linux Operating System",
		runtime.GOOS == "linux")

	check("64-bit Architecture",
		runtime.GOARCH == "amd64")

	check("Cgroups v2",
		pathExists("/sys/fs/cgroup/cgroup.controllers"))

	check("Android Binder Module",
		moduleAvailable("binder_linux"))

	check("OverlayFS Module",
		moduleAvailable("overlay"))

	fmt.Println("--------------------------------")
	fmt.Printf("Result: %d/%d checks passed\n", passed, total)

	if passed == total {
		fmt.Println("Preliminary compatibility check passed.")
	} else {
		fmt.Println("System requires further configuration.")
	}

	fmt.Println("================================")

	return passed == total
}
