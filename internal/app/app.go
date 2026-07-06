package app

import (
	"fmt"

	"github.com/preetham-linux/open-platform-framework/internal/version"
)

func Run() {
	fmt.Println("======================================================")
	fmt.Println(version.Name)
	fmt.Println("======================================================")
	fmt.Printf("Version : %s\n", version.Version)
	fmt.Println("Framework initialized successfully.")
	fmt.Println("======================================================")
}
