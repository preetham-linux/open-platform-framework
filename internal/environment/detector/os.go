package detector

import (
	"bufio"
	"os"
	"runtime"
	"strings"
	"syscall"
)

type OSInfo struct {
	Name         string
	Distribution string
	Architecture string
	Hostname     string
	TotalRAMGB   uint64
	DiskTotalGB  uint64
	DiskFreeGB   uint64
}

func DetectOS() (*OSInfo, error) {

	hostname, err := os.Hostname()
	if err != nil {
		return nil, err
	}

	distribution := "Unknown"

	file, err := os.Open("/etc/os-release")
	if err == nil {
		defer file.Close()

		scanner := bufio.NewScanner(file)

		for scanner.Scan() {
			line := scanner.Text()

			if strings.HasPrefix(line, "PRETTY_NAME=") {
				distribution = strings.Trim(line[12:], "\"")
				break
			}
		}
	}

	var si syscall.Sysinfo_t
	syscall.Sysinfo(&si)

	ramGB := (si.Totalram * uint64(si.Unit)) / (1024 * 1024 * 1024)

	var stat syscall.Statfs_t
	syscall.Statfs("/", &stat)

	total := (stat.Blocks * uint64(stat.Bsize)) / (1024 * 1024 * 1024)
	free := (stat.Bavail * uint64(stat.Bsize)) / (1024 * 1024 * 1024)

	return &OSInfo{
		Name:         runtime.GOOS,
		Distribution: distribution,
		Architecture: runtime.GOARCH,
		Hostname:     hostname,
		TotalRAMGB:   ramGB,
		DiskTotalGB:  total,
		DiskFreeGB:   free,
	}, nil
}
