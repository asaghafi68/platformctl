package cmd

import (
	"fmt"
	"os"

	"github.com/asaghafi68/platformctl/internal/kubernetes"
)

func clusterInfo() {

	err := kubernetes.ClusterInfo()

	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
