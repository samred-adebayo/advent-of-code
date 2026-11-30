// Command aoc runs and scaffolds Advent of Code solutions. Run it from the go/ folder:
//
//	go run . 2024 7            run 2024 day 7 on your input
//	go run . 2024 7 example.txt  run it on another input file instead
//	go run . new 2026 1        create go/2026/day1/main.go and download the input
//	go run . new               same, for today's puzzle (during December)
//
// Downloading needs your session cookie, either in the AOC_SESSION environment
// variable or in inputs/.session (inputs/ is gitignored).
package main

import (
	"aoc/util"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const dayTemplate = `package main

import (
	"aoc/util"
	"fmt"
)

func part1(lines []string) int {
	return 0
}

func part2(lines []string) int {
	return 0
}

func main() {
	lines, err := util.ReadMultiLinesFile()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("part 1:", part1(lines))
	fmt.Println("part 2:", part2(lines))
}
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) > 0 && args[0] == "new" {
		year, day, err := yearAndDay(args[1:])
		if err != nil {
			return err
		}
		return scaffold(year, day)
	}
	if len(args) < 2 {
		return errors.New("usage: go run . <year> <day> [input file]  |  go run . new [<year> <day>]")
	}
	year, day, err := yearAndDay(args[:2])
	if err != nil {
		return err
	}
	return solve(year, day, args[2:])
}

// yearAndDay reads "<year> <day>" from args, or uses today's puzzle when args is empty.
func yearAndDay(args []string) (int, int, error) {
	if len(args) == 0 {
		// Puzzles unlock at midnight US Eastern time.
		eastern, err := time.LoadLocation("America/New_York")
		if err != nil {
			return 0, 0, err
		}
		now := time.Now().In(eastern)
		if now.Month() != time.December {
			return 0, 0, errors.New("it is not December yet: pass the year and day")
		}
		return now.Year(), now.Day(), nil
	}
	if len(args) != 2 {
		return 0, 0, errors.New("expected a year and a day, e.g. 2026 1")
	}
	year, err1 := strconv.Atoi(args[0])
	day, err2 := strconv.Atoi(args[1])
	if err1 != nil || err2 != nil || year < 2015 || day < 1 || day > 25 {
		return 0, 0, fmt.Errorf("not a valid year and day: %s %s", args[0], args[1])
	}
	return year, day, nil
}

func dayDir(year, day int) string {
	return filepath.Join(util.RepoRoot(), "go", strconv.Itoa(year), fmt.Sprintf("day%d", day))
}

func inputFile(year, day int) string {
	return filepath.Join(util.RepoRoot(), "inputs", strconv.Itoa(year), fmt.Sprintf("day%d.txt", day))
}

func solve(year, day int, extra []string) error {
	dir := dayDir(year, day)
	if _, err := os.Stat(dir); err != nil {
		return fmt.Errorf("no solution at %s (create it with: go run . new %d %d)", dir, year, day)
	}
	cmd := exec.Command("go", "run", ".")
	cmd.Dir = dir
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = os.Environ()
	if len(extra) > 0 {
		path, err := filepath.Abs(extra[0])
		if err != nil {
			return err
		}
		cmd.Env = append(cmd.Env, "AOC_INPUT="+path)
	}
	return cmd.Run()
}

func scaffold(year, day int) error {
	dir := dayDir(year, day)
	mainFile := filepath.Join(dir, "main.go")
	if _, err := os.Stat(mainFile); err == nil {
		fmt.Println("already exists:", mainFile)
	} else {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(mainFile, []byte(dayTemplate), 0o644); err != nil {
			return err
		}
		fmt.Println("created", mainFile)
	}

	input := inputFile(year, day)
	if _, err := os.Stat(input); err == nil {
		fmt.Println("input already downloaded:", input)
		return nil
	}
	if err := download(year, day, input); err != nil {
		fmt.Println("could not download the input:", err)
		fmt.Println("save it yourself to", input)
		return nil
	}
	fmt.Println("downloaded", input)
	return nil
}

func sessionCookie() string {
	if s := os.Getenv("AOC_SESSION"); s != "" {
		return strings.TrimSpace(s)
	}
	data, err := os.ReadFile(filepath.Join(util.RepoRoot(), "inputs", ".session"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func download(year, day int, dest string) error {
	session := sessionCookie()
	if session == "" {
		return errors.New("no session cookie (set AOC_SESSION or write it to inputs/.session)")
	}
	url := fmt.Sprintf("https://adventofcode.com/%d/day/%d/input", year, day)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.AddCookie(&http.Cookie{Name: "session", Value: session})
	// The AoC maintainer asks automated tools to say who they are.
	// Put your contact (e.g. your GitHub repo URL) in AOC_USER_AGENT.
	userAgent := "personal aoc runner (go)"
	if ua := os.Getenv("AOC_USER_AGENT"); ua != "" {
		userAgent = ua
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s returned %s (not unlocked yet, or the session cookie expired)", url, resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dest, body, 0o644)
}
