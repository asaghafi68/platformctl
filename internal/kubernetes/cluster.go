package kubernetes

import (
	"context"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func ClusterInfo() error {

	client, err := GetClient()

	if err != nil {
		return err
	}


	nodes, err := client.CoreV1().
		Nodes().
		List(
			context.Background(),
			metav1.ListOptions{},
		)

	if err != nil {
		return err
	}


	fmt.Println("Kubernetes Cluster Information")
	fmt.Println("--------------------------------")

	fmt.Printf("Nodes: %d\n", len(nodes.Items))


	for _, node := range nodes.Items {
		fmt.Println("-", node.Name)
	}


	return nil
}
