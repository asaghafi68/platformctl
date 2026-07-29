package cmd

import (
	"fmt"
	"os"
)

func Execute() {

	if len(os.Args) < 2 {
		fmt.Println("Usage: platformctl cluster-info")
		return
	}

	switch os.Args[1] {

	case "cluster-info":

		clusterInfo()

	default:
		fmt.Println("Unknown command")
	}
}
