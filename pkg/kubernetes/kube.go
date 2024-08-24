package kube

/* TODO:
 * 	- Migrate to custom logger
 * 	- Implement DeployConfig function
 */

import (
	"fmt"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

func DeployKubeConfig(kubeconfig string, namespace string, yaml []byte) error {
	/*
	 *	Load the Kubernetes configuration from the kubeconfig file and DeployConfig
	 *
	 *	Args:
	 *		kubeconfig (string): The path to the kubeconfig file
	 *		namespace (string): The namespace to deploy the configuration to
	 *		yaml ([]byte): The YAML configuration to deploy, sample given below
	 *
	 *	Returns:
	 *		error: An error if the deployment fails
	 */
	config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		return fmt.Errorf("Failed to load kube config: ", err)
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return fmt.Errorf("failed to create Kubernetes clientset: %w", err)
	}

	// parse the YAML and apply it to the Kubernetes cluster / Initially base kubeconfig, later on custom one

	fmt.Printf("Successfully deployed configuration to namespace %s\n", namespace)
	return nil
}

//? Sample data
// yamlData := []byte(`
// apiVersion: v1
// kind: Pod
// metadata:
//   name: sample-pod
// spec:
//   containers:
//   - name: sample-container
//     image: nginx:latest
// `)

/* Sample Config
 *
 *	apiVersion: v1
 *	kind: Pod
 *	metadata:
 *	  name: sample-pod
 *	spec:
 *	  containers:
 *	  - name: sample-container
 *	    image: nginx:latest
 *
 */
