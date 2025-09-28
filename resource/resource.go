package resource

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

// getTotalRAMGB tries to determine total RAM in GB across different OSes
func getTotalRAMGB() (float64, error) {
	switch runtime.GOOS {
	case "linux":
		data, err := os.ReadFile("/proc/meminfo")
		if err != nil {
			return 0, err
		}
		lines := strings.Split(string(data), "\n")
		for _, ln := range lines {
			if strings.HasPrefix(ln, "MemTotal:") {
				fields := strings.Fields(ln)
				if len(fields) >= 2 {
					kb, err := strconv.ParseFloat(fields[1], 64)
					if err != nil {
						return 0, err
					}
					return kb / 1024.0 / 1024.0, nil
				}
			}
		}
		return 0, fmt.Errorf("MemTotal not found in /proc/meminfo")

	case "darwin": // macOS
		out, err := exec.Command("sysctl", "-n", "hw.memsize").Output()
		if err != nil {
			return 0, err
		}
		bytes, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
		if err != nil {
			return 0, err
		}
		return bytes / (1024.0 * 1024.0 * 1024.0), nil

	case "windows":
		// with WMIC command
		out, err := exec.Command("wmic", "computersystem", "get", "TotalPhysicalMemory").Output()
		if err != nil {
			// fallback: PowerShell
			out, err = exec.Command("powershell", "-Command", "(Get-CimInstance Win32_ComputerSystem).TotalPhysicalMemory").Output()
			if err != nil {
				return 0, err
			}
		}
		lines := strings.Fields(string(out))
		for _, field := range lines {
			if num, err := strconv.ParseFloat(field, 64); err == nil {
				return num / (1024.0 * 1024.0 * 1024.0), nil
			}
		}
		return 0, fmt.Errorf("failed to parse RAM from Windows command output")

	default:
		return 0, fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}

func ResourceReport(refVCPU int, refRAMGB float64) (map[string]interface{}, error) {
	hostVCPU := runtime.NumCPU()
	hostRAM, err := getTotalRAMGB()
	if err != nil {
		// return partial report but don't fail
		return map[string]interface{}{
			"host_vcpu":   hostVCPU,
			"vcpu_scale":  float64(hostVCPU) / float64(refVCPU),
			"host_ram_gb": nil,
			"ram_scale":   nil,
			"ref_vcpu":    refVCPU,
			"ref_ram_gb":  refRAMGB,
			"note":        "RAM detection failed: " + err.Error(),
		}, nil
	}
	return map[string]interface{}{
		"host_vcpu":   hostVCPU,
		"vcpu_scale":  float64(hostVCPU) / float64(refVCPU),
		"host_ram_gb": hostRAM,
		"ram_scale":   hostRAM / refRAMGB,
		"ref_vcpu":    refVCPU,
		"ref_ram_gb":  refRAMGB,
	}, nil
}
