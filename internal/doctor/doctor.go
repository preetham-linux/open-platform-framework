package doctor

import (
	"fmt"

	"github.com/preetham-linux/open-platform-framework/internal/environment/detector"
)

func Run() error {

	info, err := detector.DetectOS()
	if err != nil {
		return err
	}

	fmt.Println("========== Environment Report ==========")
	fmt.Printf("Operating System : %s\n", info.Name)
	fmt.Printf("Distribution     : %s\n", info.Distribution)
	fmt.Printf("Architecture     : %s\n", info.Architecture)
	fmt.Printf("Hostname         : %s\n", info.Hostname)
	fmt.Printf("Memory           : %d GB\n", info.TotalRAMGB)
	fmt.Printf("Disk Total       : %d GB\n", info.DiskTotalGB)
	fmt.Printf("Disk Free        : %d GB\n", info.DiskFreeGB)
	fmt.Println("========================================")

	return nil
}
