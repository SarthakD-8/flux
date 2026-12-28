
package system

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
)

func PrintInfo() {
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)

	fmt.Println("====================================")
	fmt.Println("           FLUX SYSTEM INFO")
	fmt.Println("====================================")

	fmt.Printf("Operating System : %s\n", runtime.GOOS)
	fmt.Printf("Architecture     : %s\n", runtime.GOARCH)
	fmt.Printf("Go Version       : %s\n", runtime.Version())
	fmt.Printf("CPU Cores        : %d\n", runtime.NumCPU())
	fmt.Printf("Process ID       : %d\n", os.Getpid())

	fmt.Printf("Allocated Memory : %.2f MB\n",
		float64(memory.Alloc)/1024/1024)

	if info, ok := debug.ReadBuildInfo(); ok {
		fmt.Printf("Module           : %s\n", info.Main.Path)
	}

	fmt.Println("====================================")
}
