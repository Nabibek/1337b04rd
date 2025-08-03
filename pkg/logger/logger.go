package logger

import (
	"fmt"
	"log"
	"os"
)

const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorCyan   = "\033[36m"
)

type StdLogger struct {
	infoLogger  *log.Logger
	errorLogger *log.Logger
	warnLogger  *log.Logger
}

func NewStdLogger() *StdLogger {
	return &StdLogger{
		infoLogger:  log.New(os.Stdout, "[INFO] ", log.Ldate|log.Ltime|log.Lshortfile),
		errorLogger: log.New(os.Stderr, "[ERROR] ", log.Ldate|log.Ltime|log.Lshortfile),
		warnLogger:  log.New(os.Stdout, "[WARN] ", log.Ldate|log.Ltime|log.Lshortfile),
	}
}

func (l *StdLogger) Info(msg string) {
	colored := fmt.Sprintf("%s[INFO] %s%s", colorGreen, msg, colorReset)
	l.infoLogger.Println(colored)
}

func (l *StdLogger) Error(msg string) {
	colored := fmt.Sprintf("%s[ERROR] %s%s", colorRed, msg, colorReset)
	l.errorLogger.Println(colored)
}

func (l *StdLogger) Debug(msg string) {
	colored := fmt.Sprintf("%s[DEBUG] %s%s", colorCyan, msg, colorReset)
	l.warnLogger.Println(colored)
}
