package logger

import (
	"fmt"
	"os"
)

func Error(msg string, args ...any) {
	fmt.Fprintf(os.Stderr, "ERROR: %s", msg)
	if len(args) > 0 {
		fmt.Fprintf(os.Stderr, " %v", args)
	}
	fmt.Fprintf(os.Stderr, "\n")
}

func Warn(msg string, args ...any) {
	fmt.Fprintf(os.Stderr, "WARN: %s", msg)
	if len(args) > 0 {
		fmt.Fprintf(os.Stderr, " %v", args)
	}
	fmt.Fprintf(os.Stderr, "\n")
}

func Info(msg string, args ...any) {
	fmt.Printf("INFO: %s", msg)
	if len(args) > 0 {
		fmt.Printf(" %v", args)
	}
	fmt.Printf("\n")
}

func Debug(msg string, args ...any) {
	fmt.Printf("DEBUG: %s", msg)
	if len(args) > 0 {
		fmt.Printf(" %v", args)
	}
	fmt.Printf("\n")
}
