package main

import (
	"fmt"
	"sync"
	"time"
)

type Logger struct {
	mu      sync.Mutex
	verbose bool
}

func NewLogger() *Logger {
	return &Logger{
		verbose: true,
	}
}

func (l *Logger) Info(format string, args ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()
	timestamp := time.Now().Format("15:04:05")
	fmt.Printf("[%s] [INFO] %s\n", timestamp, fmt.Sprintf(format, args...))
}

func (l *Logger) Success(format string, args ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()
	timestamp := time.Now().Format("15:04:05")
	fmt.Printf("[%s] [OK] %s\n", timestamp, fmt.Sprintf(format, args...))
}

func (l *Logger) Error(format string, args ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()
	timestamp := time.Now().Format("15:04:05")
	fmt.Printf("[%s] [ERROR] %s\n", timestamp, fmt.Sprintf(format, args...))
}

func (l *Logger) Warning(format string, args ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()
	timestamp := time.Now().Format("15:04:05")
	fmt.Printf("[%s] [WARN] %s\n", timestamp, fmt.Sprintf(format, args...))
}

func (l *Logger) SetVerbose(verbose bool) {
	l.verbose = verbose
}