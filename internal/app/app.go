package app

import (
	"fmt"

	"github.com/preetham-linux/open-platform-framework/internal/doctor"
	"github.com/preetham-linux/open-platform-framework/internal/version"
)

func Run() {
	fmt.Println("======================================================")
	fmt.Println(version.Name)
	fmt.Println("======================================================")
	fmt.Printf("Version : %s\n\n", version.Version)

	if err := doctor.Run(); err != nil {
		fmt.Printf("Doctor failed: %v\n", err)
	}

	fmt.Println("\nOPF Ready")
	fmt.Println("======================================================")
}
