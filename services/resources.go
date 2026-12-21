// provides functions related to system resource management
package services

import (
	"database/sql"
	"fmt"
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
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
	
	percentSystem, _ := cpu.Percent(time.Second, false)
	percent := percentSystem[0]

	return frequency, percent
}

// get the total and used memory amount (in bytes) to compare
func ResourceConsumptionMemory() (float64) {
	memory, _ := mem.VirtualMemory()

	return memory.UsedPercent
}

// get the total and used disk amount (in bytes) to compare
func ResourceConsumptionDisk() (float64) {
	var path string
	if runtime.GOOS == "windows" {
		path = `C:\`
	} else {
		path = "/"
	}

	disk, _ := disk.Usage(path)

	return disk.UsedPercent
}

// log system consumption to database
func ResourceMonitor(db *sql.DB) error {
	_, cpuPercent := ResourceConsumptionCPU()
	memPercent := ResourceConsumptionMemory()
	diskPercent := ResourceConsumptionDisk()

	_, err := db.Exec(fmt.Sprintf("INSERT INTO resource_monitor (cpu_percent, mem_percent, disk_percent) VALUES (%.2f, %.2f, %.2f);", cpuPercent, memPercent, diskPercent))
	if err != nil {
		return err
	}

	return nil
}