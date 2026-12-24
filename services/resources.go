// provides functions related to system resource management
// resource_monitor(cpu_percent FLOAT, mem_percent FLOAT, disk_percent FLOAT)
package services

import (
	"database/sql"
	"fmt"
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/process"
)

type ProcessInfo struct {
	PID int32 `json:"pid"`
	Name string `json:"name"`
	Cmdline string `json:"cmdline"`
}

// get complete info about the CPU
func ResourceInfoCPU() ([]cpu.InfoStat, int, int) {
	stat, _ := cpu.Info()
	logicalCores, _ := cpu.Counts(true)
	physicalCores, _ := cpu.Counts(false)

	return stat, logicalCores, physicalCores
}

// get info about all processes
func ResourceProcessList() ([]ProcessInfo, error) {
	procs, err := process.Processes()
	if err != nil {
		return nil, err
	}

	result := make([]ProcessInfo, 0, len(procs))
	for _, p := range procs {
		name, err := p.Name()
		if err != nil {
			continue // exited or require elevated privileges
		}

		cmdline, _ := p.Cmdline()
		result = append(result, ProcessInfo{
			PID: p.Pid,
			Name: name,
			Cmdline: cmdline,
		})
	}

	return result, nil
}

// get current CPU frequency and percentage utilised
func ResourceConsumptionCPU() (float64, float64) {
	frequency := cpu.ClocksPerSec
	
	percentSystem, _ := cpu.Percent(time.Second, false)
	percent := percentSystem[0]

	return frequency, percent
}

// get memory consumption in percent utilised
func ResourceConsumptionMemory() (float64) {
	memory, _ := mem.VirtualMemory()

	return memory.UsedPercent
}

// get disk consumption in percent utilised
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