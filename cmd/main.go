package easydep

import (
	"easydep/logger"
	"os"
)

func Cmd() {
	/*
	 * Start the easydep CLI
	 */
	rootCmd.AddCommand(buildCmd, healthCheck, cmdHelp)

	if err := rootCmd.Execute(); err != nil {
		logger.Fatal("An error occured", err)
		os.Exit(1)
	}
}

// Sample impl of easydep/pkg/kube
// func kubeConfigSample() {
//     kubeconfig := "/home/user/.kube/config"
//     namespace := "default"
//     yamlData := []byte(`
//     apiVersion: v1
//     kind: Pod
//     metadata:
//       name: sample-pod
//     spec:
//       containers:
//       - name: sample-container
//         image: nginx:latest
//     `)

//     err := DeployKubeConfig(kubeconfig, namespace, yamlData)
//     if err != nil {
//         fmt.Printf("Deployment failed: %v\n", err)
//     } else {
//         fmt.Println("Deployment succeeded!")
//     }
// }
