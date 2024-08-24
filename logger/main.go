package logger

import (
	"fmt"
	"os"
	"time"

	"github.com/fatih/color"
)

var (
	logFile, _ = os.OpenFile("log.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
)

// Success logs a success message. Use this when an operation has completed successfully.
func Success(msg string) {
	color.Green("SUCCESS: %s", msg)
	fmt.Fprintf(logFile, "[%s] [SUCCESS] %s\n", time.Now().Format(time.RFC3339), msg)
}

// Error logs an error message along with the error. Use this when an operation has failed and you have an error to log.
func Error(msg string, err error) {
	color.Red("ERROR: %s, %v", msg, err)
	fmt.Fprintf(logFile, "[%s] [ERROR] %s, %v\n", time.Now().Format(time.RFC3339), msg, err)
}

// Info logs an informational message. Use this for general information that may be useful, but is not critical or an error.
func Info(msg string) {
	color.Blue("INFO: %s", msg)
	fmt.Fprintf(logFile, "[%s] [INFO] %s\n", time.Now().Format(time.RFC3339), msg)
}

// Warning logs a warning message. Use this when something unexpected happened, but it's not necessarily an error.
func Warning(msg string) {
	color.Yellow("WARNING: %s", msg)
	fmt.Fprintf(logFile, "[%s] [WARNING] %s\n", time.Now().Format(time.RFC3339), msg)
}

// Debug logs a debug message. Use this for detailed information that may be useful during development or debugging.
func Debug(msg string) {
	color.Cyan("DEBUG: %s", msg)
	fmt.Fprintf(logFile, "[%s] [DEBUG] %s\n", time.Now().Format(time.RFC3339), msg)
}

// Trace logs a trace message. Use this for very detailed logs that trace the program execution.
func Trace(msg string) {
	color.Magenta("TRACE: %s", msg)
	fmt.Fprintf(logFile, "[%s] [TRACE] %s\n", time.Now().Format(time.RFC3339), msg)
}

// Fatal logs a fatal error message along with the error. Use this when a severe error occurred that prevents the program from continuing.
func Fatal(msg string, err error) {
	color.Red("FATAL: %s, %v", msg, err)
	fmt.Fprintf(logFile, "[%s] [FATAL] %s, %v\n", time.Now().Format(time.RFC3339), msg, err)
}
