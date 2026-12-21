// provides functions related to system resource management
package services

import (
	"runtime"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/disk"
)

func ResourceInfoCPU() ([]cpu.InfoStat, int, int) {
	stat, _ := cpu.Info()
	logicalCores, _ := cpu.Counts(true)
	physicalCores, _ := cpu.Counts(false)

	return stat, logicalCores, physicalCores
}

// get the current CPU frequency and percentage utilised
func ResourceConsumptionCPU() (float64, float64) {
	frequency := cpu.ClocksPerSec
	
	percentSystem, _ := cpu.Percent(0, false)
	percent := percentSystem[0]

	return frequency, percent
}

// get the total and used memory amount (in bytes) to compare
func ResourceConsumptionMemory() (int, int) {
	memory, _ := mem.VirtualMemory()

	return int(memory.Total), int(memory.Used)
}

// get the total and used disk amount (in bytes) to compare
func ResourceConsumptionDisk() (int, int) {
	var path string
	if runtime.GOOS == "windows" {
		path = `C:\`
	} else {
		path = "/"
	}

	disk, _ := disk.Usage(path)

	return int(disk.Total), int(disk.Used)
}