package easydep

import "easydep/logger"

func check_health() {
	/*
	 * check health of the easydep CLI
	 */

	// check version
	check_version()

	// check config
	check_config()

	// check dependencies
	check_deps()
}

func check_version() {
	/*
	 * check version of the easydep CLI
	 */

	// check version
	logger.Warning("No version check implemented yet")
}

func check_config() {
	/*
	 * check configuration of the easydep CLI
	 */

	// check config
	logger.Trace("File Not Found")
	logger.Warning("No configuration check implemented yet")
}
