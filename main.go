package main

import (
	"fmt"
	"os"

	"github.com/asaghafi68/platformctl/internal/kubernetes"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Usage: platformctl cluster-info")
		return
	}


	switch os.Args[1] {

	case "cluster-info":

		err := kubernetes.ClusterInfo()

		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}


	default:
		fmt.Println("Unknown command")
	}

}
