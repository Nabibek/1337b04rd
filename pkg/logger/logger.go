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

type colorWriter struct {
	colorCode string
	writer    *os.File
}

type StdLogger struct {
	infoLogger  *log.Logger
	errorLogger *log.Logger
	warnLogger  *log.Logger
}

func (cw *colorWriter) Write(p []byte) (n int, err error) {
	hasNewline := false
	if len(p) > 0 && p[len(p)-1] == '\n' {
		p = p[:len(p)-1]
		hasNewline = true
	}

	str := string(p)
	suffix := colorReset
	if hasNewline {
		suffix += "\n"
	}

	colored := fmt.Sprintf("%s%s%s", cw.colorCode, str, suffix)
	return cw.writer.Write([]byte(colored))
}

func NewStdLogger() *StdLogger {
	return &StdLogger{
		infoLogger:  log.New(&colorWriter{colorCode: colorGreen, writer: os.Stdout}, "[INFO] ", log.Ldate|log.Ltime|log.Lshortfile),
		errorLogger: log.New(&colorWriter{colorCode: colorRed, writer: os.Stderr}, "[ERROR] ", log.Ldate|log.Ltime|log.Lshortfile),
		warnLogger:  log.New(&colorWriter{colorCode: colorCyan, writer: os.Stdout}, "[WARN] ", log.Ldate|log.Ltime|log.Lshortfile),
	}
}

func (l *StdLogger) Info(msg string) {
	l.infoLogger.Println(msg)
}

func (l *StdLogger) Error(msg string) {
	l.errorLogger.Println(msg)
}

func (l *StdLogger) Warn(msg string) {
	l.warnLogger.Println(msg)
}
