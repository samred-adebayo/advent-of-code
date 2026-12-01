package util

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// RepoRoot is the root of the repository (the folder that holds go/, js/ and inputs/).
// It is worked out from where this file lives, so it does not depend on the current directory.
func RepoRoot() string {
	_, thisFile, _, _ := runtime.Caller(0) // <repo>/go/util/get-input.go
	return filepath.Join(filepath.Dir(thisFile), "..", "..")
}

// InputPath returns the input file for the solution that is running.
//
// A solution in <repo>/go/<year>/day<n>/ reads <repo>/inputs/<year>/day<n>.txt.
// It finds the solution's folder from the call stack, so it works whatever folder
// you run it from. Set AOC_INPUT to a file path to read that file instead
// (handy for the example input from the puzzle text).
func InputPath() (string, error) {
	if override := os.Getenv("AOC_INPUT"); override != "" {
		return override, nil
	}

	utilDir := filepath.Join(RepoRoot(), "go", "util")
	pcs := make([]uintptr, 32)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(1, pcs)])
	for {
		frame, more := frames.Next()
		dir := filepath.Dir(frame.File)
		if frame.File != "" && filepath.Clean(dir) != filepath.Clean(utilDir) {
			day := filepath.Base(dir)
			year := filepath.Base(filepath.Dir(dir))
			return filepath.Join(RepoRoot(), "inputs", year, day+".txt"), nil
		}
		if !more {
			return "", fmt.Errorf("could not work out which day is running")
		}
	}
}

// ReadInput returns the whole input file as one string, without the trailing newline.
func ReadInput() (string, error) {
	path, err := InputPath()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading input: %w", err)
	}
	return strings.TrimRight(string(data), "\n"), nil
}

// ReadOneLineFile returns the last line of the input (most one-line inputs only have one).
func ReadOneLineFile() (string, error) {
	lines, err := ReadMultiLinesFile()
	if err != nil || len(lines) == 0 {
		return "", err
	}
	return lines[len(lines)-1], nil
}

// ReadMultiLinesFile returns the input as a slice of lines.
func ReadMultiLinesFile() ([]string, error) {
	input, err := ReadInput()
	if err != nil {
		return nil, err
	}
	return strings.Split(input, "\n"), nil
}

// ReadMultiLinesIntFile returns the input as a slice of ints, one per line.
// Spaces around a number are ignored. A line that isn't a single int,
// including a blank line, is an error that says which line it was.
func ReadMultiLinesIntFile() ([]int, error) {
	lines, err := ReadMultiLinesFile()
	if err != nil {
		return nil, err
	}
	nums := make([]int, len(lines))
	for i, line := range lines {
		n, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		nums[i] = n
	}
	return nums, nil
}

// ReadMultiColumnsFile splits each line on whitespace and returns the input by column:
// result[0] is the first column, result[1] the second, and so on.
func ReadMultiColumnsFile() ([][]string, error) {
	lines, err := ReadMultiLinesFile()
	if err != nil {
		return nil, err
	}
	var columns [][]string
	for _, line := range lines {
		for i, field := range strings.Fields(line) {
			if i == len(columns) {
				columns = append(columns, nil)
			}
			columns[i] = append(columns[i], field)
		}
	}
	return columns, nil
}

// ReadMultiColumnsIntFile is ReadMultiColumnsFile with every value turned into an int.
func ReadMultiColumnsIntFile() ([][]int, error) {
	columns, err := ReadMultiColumnsFile()
	if err != nil {
		return nil, err
	}
	result := make([][]int, len(columns))
	for i, column := range columns {
		for _, value := range column {
			n, err := strconv.Atoi(value)
			if err != nil {
				return nil, fmt.Errorf("column %d: %w", i, err)
			}
			result[i] = append(result[i], n)
		}
	}
	return result, nil
}
