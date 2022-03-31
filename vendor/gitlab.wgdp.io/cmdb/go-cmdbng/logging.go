package cmdbng

import (
	"fmt"
	"log"
)

// message type
type messageType int

const (
	// The default prefix for the information messages
	InfoPrefix string = `[INFO] `
	// The default prefix for the warning messages
	WarnPrefix string = `[WARN] `
	// The default prefix for the error messages
	ErrorPrefix string = `[ERRO] `

	// Disable logger by default
	LoggerEnabledByDefault bool = false

	// Disable subscription logger by default
	SubscriptionLoggerEnabledByDefault bool = false

	// Information message type alias
	infoMsg messageType = 1

	// Warning message type alias
	warnMsg messageType = 2

	// Error message type alias
	errorMsg messageType = 3
)

// The shared logger
var logs Logger

// enableLogging controls the logging
var enableLogging bool = LoggerEnabledByDefault

// enableSubscriptionLogging controls the subscription logging
var enableSubscriptionLogging bool = SubscriptionLoggerEnabledByDefault

// SetLogger sets a custom logger
func SetLogger(logger Logger) {
	logs = logger
}

// EnableLogging enable or disable logging
func EnableLogging(enable bool) {
	enableLogging = enable
}

// Enable or disable subscription logging
func EnableSubscriptionLogging(enable bool) {
	enableSubscriptionLogging = enable
}

// Log the subscription events
func subscriptionLogger(args ...interface{}) {
	logitf(infoMsg, "Subscription:", args...)
}

// Logs a message with the provided type
func logit(t messageType, args ...interface{}) {
	if !enableLogging {
		return
	}

	switch t {
	case warnMsg:
		logs.Warn(args...)
	case errorMsg:
		logs.Error(args...)
	default:
		logs.Info(args...)
	}
}

func logitf(t messageType, format string, args ...interface{}) {
	if !enableLogging {
		return
	}

	switch t {
	case warnMsg:
		logs.Warnf(format, args...)
	case errorMsg:
		logs.Errorf(format, args...)
	default:
		logs.Infof(format, args...)
	}
}

// Logger simple interface
type Logger interface {
	Info(args ...interface{})
	Infof(format string, args ...interface{})

	Warn(args ...interface{})
	Warnf(format string, args ...interface{})

	Error(args ...interface{})
	Errorf(format string, args ...interface{})
}

// Simplelogger implements the Logger
type SimpleLogger struct{}

// Info print message with a InfoPrefix
func (*SimpleLogger) Info(args ...interface{}) {
	log.Println(fmt.Sprintf("%s", InfoPrefix), args)
}

// Warn print message with a WarnPrefix
func (*SimpleLogger) Warn(args ...interface{}) {
	log.Println(fmt.Sprintf("%s", WarnPrefix), args)
}

// Error print message with a ErrorPrefix
func (*SimpleLogger) Error(args ...interface{}) {
	log.Println(fmt.Sprintf("%s", ErrorPrefix), args)
}

// Errorf formats a string with a given format
// and adds an ErrorPrefix to the resulting message then print it
func (*SimpleLogger) Errorf(format string, args ...interface{}) {
	formatString := fmt.Sprintf("%s%s", ErrorPrefix, format)
	log.Println(fmt.Sprintf(formatString), args)
}

// Warnf formats a string with a given format
// and adds an ErrorPrefix to the resulting message then print it
func (*SimpleLogger) Warnf(format string, args ...interface{}) {
	formatString := fmt.Sprintf("%s%s", WarnPrefix, format)
	log.Println(fmt.Sprintf(formatString), args)
}

// Warnf formats a string with a given format
// and adds an ErrorPrefix to the resulting message then print it
func (*SimpleLogger) Infof(format string, args ...interface{}) {
	formatString := fmt.Sprintf("%s%s", InfoPrefix, format)
	log.Println(fmt.Sprintf(formatString), args)
}

func init() {
	// Initialize the default simple logger
	logs = &SimpleLogger{}
}
