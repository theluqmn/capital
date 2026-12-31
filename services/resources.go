// provides functions related to system resource management
// resource_monitor(cpu_percent FLOAT, mem_percent FLOAT, disk_percent FLOAT)
package services

import (
	"database/sql"
	"fmt"
	"math"
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/process"
)

type ProcessInfo struct {
	PID     int32  `json:"pid"`
	Name    string `json:"name"`
	Cmdline string `json:"cmdline"`
}

type ResourceSnapshot struct {
	CPUFrequency float64 `json:"cpu_frequency"`
	CPUPercent   float64 `json:"cpu_percent"`
	MemPercent   float64 `json:"mem_percent"`
	DiskPercent  float64 `json:"disk_percent"`
	Timestamp    int64   `json:"timestamp"`
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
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
		return nil, fmt.Errorf("Error listing processes: %w", err)
	}

	result := make([]ProcessInfo, 0, len(procs))
	for _, p := range procs {
		name, err := p.Name()
		if err != nil {
			continue // exited or require elevated privileges
		}

		cmdline, _ := p.Cmdline()
		result = append(result, ProcessInfo{
			PID:     p.Pid,
			Name:    name,
			Cmdline: cmdline,
		})
	}

	return result, nil
}

// get current CPU frequency and percentage utilised
func ResourceConsumptionCPU() (float64, float64, error) {
	frequency := cpu.ClocksPerSec

	percentSystem, err := cpu.Percent(time.Second, false)
	if err != nil {
		return frequency, 0, fmt.Errorf("Error reading CPU usage: %w", err)
	}
	if len(percentSystem) == 0 {
		return frequency, 0, fmt.Errorf("Error reading CPU usage: empty sample")
	}

	return frequency, round2(percentSystem[0]), nil
}

// get memory consumption in percent utilised
func ResourceConsumptionMemory() (float64, error) {
	memory, err := mem.VirtualMemory()
	if err != nil {
		return 0, fmt.Errorf("Error reading memory usage: %w", err)
	}

	return round2(memory.UsedPercent), nil
}

// get disk consumption in percent utilised
func ResourceConsumptionDisk() (float64, error) {
	var path string
	if runtime.GOOS == "windows" {
		path = `C:\`
	} else {
		path = "/"
	}

	usage, err := disk.Usage(path)
	if err != nil {
		return 0, fmt.Errorf("Error reading disk usage: %w", err)
	}

	return round2(usage.UsedPercent), nil
}

// read a single rounded resource sample with a configurable CPU sample time
func ResourceSample(cpuInterval time.Duration) (ResourceSnapshot, error) {
	frequency := cpu.ClocksPerSec

	percentSystem, err := cpu.Percent(cpuInterval, false)
	if err != nil {
		return ResourceSnapshot{}, fmt.Errorf("Error reading CPU usage: %w", err)
	}
	var cpuPercent float64
	if len(percentSystem) > 0 {
		cpuPercent = round2(percentSystem[0])
	}

	memPercent, err := ResourceConsumptionMemory()
	if err != nil {
		return ResourceSnapshot{}, err
	}

	diskPercent, err := ResourceConsumptionDisk()
	if err != nil {
		return ResourceSnapshot{}, err
	}

	return ResourceSnapshot{
		CPUFrequency: frequency,
		CPUPercent:   cpuPercent,
		MemPercent:   memPercent,
		DiskPercent:  diskPercent,
		Timestamp:    time.Now().UTC().Unix(),
	}, nil
}

// log system consumption to database
func ResourceMonitor(db *sql.DB) error {
	_, cpuPercent, err := ResourceConsumptionCPU()
	if err != nil {
		return err
	}

	memPercent, err := ResourceConsumptionMemory()
	if err != nil {
		return err
	}

	diskPercent, err := ResourceConsumptionDisk()
	if err != nil {
		return err
	}

	if _, err := db.Exec(
		"INSERT INTO resource_monitor (cpu_percent, mem_percent, disk_percent) VALUES (?,?,?);",
		round2(cpuPercent), round2(memPercent), round2(diskPercent),
	); err != nil {
		return fmt.Errorf("Error recording resource monitor sample: %w", err)
	}

	return nil
}
