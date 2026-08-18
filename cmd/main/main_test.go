package main

import (
	"os"
	"io"
	"testing"
	"strings"
	"time"
)

func TestMainFn(t *testing.T) {
	os.Args = []string{
		"gameoflife",
		"../../examples/glider.txt",
		"7",
	}

	main()
}

func TestMain_WhenInputFileDoesNotExist(t *testing.T) {
	originalArgs := os.Args
	originalStdout := os.Stdout

	defer func() {
		os.Args = originalArgs
		os.Stdout = originalStdout
	}()

	os.Args = []string{
		"gameoflife",
		"../../examples/does-not-exist.txt",
		"7",
	}

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	os.Stdout = writer

	main()

	writer.Close()

	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}

	expected := "Error reading input file:"
	if !strings.Contains(string(output), expected) {
		t.Errorf(
			"expected output to contain %q, got %q",
			expected,
			string(output),
		)
	}
}

func TestMain_WhenOnlyInputFileProvided_ThenPrintInfiniteLoop(t *testing.T) {
	originalArgs := os.Args
	originalStdout := os.Stdout

	defer func() {
		os.Args = originalArgs
		os.Stdout = originalStdout
	}()

	os.Args = []string{
		"gameoflife",
		"../../examples/glider.txt",
	}

	outputReader, outputWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	os.Stdout = outputWriter

	done := make(chan struct{})

	go func() {
		main()
		close(done)
	}()

	time.Sleep(1 * time.Second)

	outputWriter.Close()

	output, err := io.ReadAll(outputReader)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(output), "Infinite Loop.") {
		t.Errorf(
			"expected output to contain %q, got %q",
			"Infinite Loop:",
			string(output),
		)
	}
}
