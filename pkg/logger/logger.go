package logger

import (
	"log"
)

type Logger interface {
	Infof(format string, v ...interface{})
	Errorf(format string, v ...interface{})
}

type StdLogger struct{}

func New() Logger {
	return &StdLogger{}
}

func (l *StdLogger) Infof(format string, v ...interface{}) {
	log.Printf("[INFO] "+format, v...)
}

func (l *StdLogger) Errorf(format string, v ...interface{}) {
	log.Printf("[ERROR] "+format, v...)
}
