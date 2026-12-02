package system

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

// Menjalankan perintah sistem Linux
func runCommand(name string, args ...string) string {
	output, err := exec.Command(name, args...).Output()
	if err != nil {
		return "Unavailable"
	}

	return strings.TrimSpace(string(output))
}

// Menampilkan informasi sistem
func ShowInfo() {
	fmt.Println("================================")
	fmt.Println("   DroidEngine System Info")
	fmt.Println("================================")

	fmt.Println("OS           :", runtime.GOOS)
	fmt.Println("Architecture :", runtime.GOARCH)
	fmt.Println("Kernel       :", runCommand("uname", "-r"))
	fmt.Println("CPU Threads  :", runtime.NumCPU())
	fmt.Println("Cgroups      :", runCommand("stat", "-fc", "%T", "/sys/fs/cgroup"))

	fmt.Println("\n[CPU]")
	fmt.Println(runCommand("sh", "-c", "lscpu | grep 'Model name'"))

	fmt.Println("\n[Memory]")
	fmt.Println(runCommand("free", "-h"))

	fmt.Println("\n[Graphics]")
	fmt.Println(runCommand("sh", "-c", "lspci -k | grep -EA3 'VGA|3D|Display'"))

	fmt.Println("\n[Storage]")
	fmt.Println(runCommand("df", "-h", "/"))

	fmt.Println("\n[Binder Module]")
	fmt.Println(runCommand("modinfo", "-F", "filename", "binder_linux"))

	fmt.Println("================================")
}
