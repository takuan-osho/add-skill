package ui

import (
	"context"
	"fmt"

	"github.com/charmbracelet/huh/spinner"
)

// RunWithSpinner runs a function with a spinner.
func RunWithSpinner(ctx context.Context, title string, fn func() error) error {
	var runErr error

	action := func() {
		runErr = fn()
	}

	err := spinner.New().
		Title(title).
		Action(action).
		Run()

	if err != nil {
		return err
	}

	return runErr
}

// Printer handles formatted output.
type Printer struct{}

// NewPrinter creates a new Printer.
func NewPrinter() *Printer {
	return &Printer{}
}

// Intro prints the intro banner.
func (p *Printer) Intro() {
	fmt.Println()
	fmt.Println(Title(" add-skill "))
	fmt.Println()
}

// Outro prints the outro message.
func (p *Printer) Outro(message string) {
	fmt.Println()
	fmt.Println(message)
	fmt.Println()
}

// Step prints a step message.
func (p *Printer) Step(message string) {
	fmt.Println(Bold(message))
}

// Info prints an info message.
func (p *Printer) Info(message string) {
	fmt.Printf("  %s\n", message)
}

// Success prints a success message.
func (p *Printer) Success(message string) {
	fmt.Printf("  %s %s\n", IconSuccess, message)
}

// Error prints an error message.
func (p *Printer) Error(message string) {
	fmt.Printf("  %s %s\n", IconError, Red(message))
}

// Warn prints a warning message.
func (p *Printer) Warn(message string) {
	fmt.Printf("  %s\n", Yellow(message))
}

// Message prints a plain message.
func (p *Printer) Message(message string) {
	fmt.Printf("    %s\n", message)
}
