package easydep

/*
 *
 * - verify kubctl and docker installation logic
 * - make it platform dependent
 * - store it in files, only run when required or told by user
 * - check dep versions
 */

import (
	logger "easydep/logger"
	"os"
	"os/exec"
)

func check_deps() (message string, status int) {
	/*
	 *
	 * Check if Docker and kubectl are installed, current dependencies for easydep
	 *
	 * Args:
	 *
	 *
	 * Returns:
	 * 	message: string
	 * 	status: int (0 for success, -1 for Docker not installed, -2 for kubectl not installed)
	 *
	 */

	logger.Info("Checking dependencies are installed or not ...")

	// Check if Docker is installed
	_, err := exec.LookPath("docker")
	if err != nil {
		logger.Error("Docker is not installed. Please install Docker before using easydep.", err)
		return "Docker not installed. Installing docker", -1
	}

	// Check if kubectl is installed
	_, err = exec.LookPath("kubectl")
	if err != nil {
		logger.Error("kubectl is not installed. Please install kubectl before using easydep.", err)
		return "Docker not installed. Installing docker", -2
	}

	logger.Success("All deps present")

	return "All dependencies are installed", 0
}

func install_deps(dep int) {
	/*
	 *
	 * Install Docker or kubectl based on the dep value
	 *
	 * Args:
	 * 	dep: int (-1 for Docker, -2 for kubectl)
	 *
	 * Returns:
	 *
	 */

	if dep == -1 {
		// Install Docker
		logger.Debug("Running command to install Docker, from get.docker.com")
		cmd := exec.Command("sh", "-c", "curl -fsSL https://get.docker.com -o get-docker.sh && sh get-docker.sh")
		err := cmd.Run()
		if err != nil {
			logger.Fatal("Failed to install Docker", err)
			os.Exit(-1)
		}
	}

	if dep == -2 {
		// Install kubectl
		logger.Debug("Running command to install kubectl, from kubernetes.io")
		cmd := exec.Command("sh", "-c", "curl -LO https://storage.googleapis.com/kubernetes-release/release/$(curl -s https://storage.googleapis.com/kubernetes-release/release/stable.txt)/bin/linux/amd64/kubectl && chmod +x ./kubectl && sudo mv ./kubectl /usr/local/bin/kubectl")
		err := cmd.Run()
		if err != nil {
			logger.Fatal("Failed to install kubectl", err)
			os.Exit(-1)
		}
	}
}
