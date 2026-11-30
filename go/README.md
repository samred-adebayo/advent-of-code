# Go solutions

Everything here is one Go module called `aoc`. Each day is its own small program
(`package main`) in `<year>/day<n>/`, and they share helpers from `util/`.

```
go/
├── main.go        the runner: runs a day, or creates a new one
├── util/          shared helpers (reading input, grids, maths)
├── 2015/day1/
└── 2024/day1/ … day25/
```

## Everyday use

Run these from this `go/` folder:

```bash
go run . new                 # start today's puzzle (only works in December)
go run . new 2026 1          # start a specific day
go run . 2026 1              # run it on my input
go run . 2026 1 example.txt  # run it on another file
```

## How `main.go` works

`main.go` is a normal Go program in the root of the module, so `go run .` runs it. It
reads the arguments and does one of two things.

### 1. Running a day: `go run . 2026 1`

1. `run()` sees two numbers and calls `yearAndDay()` to check them (the year must be
   2015 or later, the day 1–25).
2. `solve()` checks that `2026/day1/` exists, then runs `go run .` **inside that folder**
   as a child process (`exec.Command`). The day's output goes straight to your terminal.
3. If you passed a file (`example.txt`), `solve()` turns it into a full path and gives it
   to the child as the `AOC_INPUT` environment variable.

So the runner doesn't contain any puzzle code; it starts the day's own program for you.

### 2. Starting a day: `go run . new 2026 1`

1. `run()` sees `new`. With no year and day after it, `yearAndDay()` uses today's date
   in US Eastern time, since that's when puzzles unlock (midnight EST). Outside December
   it stops and asks you to pass them.
2. `scaffold()` creates `2026/day1/main.go` from `dayTemplate` (the code near the top of
   `main.go`), unless the file already exists, so it never overwrites your work.
3. If `../inputs/2026/day1.txt` doesn't exist yet, `download()` gets it from
   `https://adventofcode.com/2026/day/1/input`, sending your session cookie. If that
   fails (no cookie, puzzle not unlocked yet, cookie expired) it says why and where to
   save the input yourself. The day's folder is still created.

Change `dayTemplate` if you want every new day to start differently.

### How the download works

There's no official API. Every puzzle's input is a plain page at
`https://adventofcode.com/<year>/day/<day>/input`, which is what your browser opens when
you click "get your puzzle input". The site picks *your* input by looking at your
`session` cookie, so without the cookie you get a "please log in" page instead.

`download()` does what the browser does:

1. Builds the URL from the year and day.
2. Attaches your cookie: `req.AddCookie(&http.Cookie{Name: "session", Value: session})`.
3. Sets a `User-Agent` header so the site knows which tool is asking (from
   `AOC_USER_AGENT`, if you set it).
4. Sends the request. Any status other than `200 OK` is an error: the puzzle isn't
   unlocked yet, the cookie has expired, or that day doesn't exist (2025 only had 12).
5. Saves the response body, which is the plain input text, to `inputs/<year>/day<n>.txt`.

Because it's someone else's server, it downloads each input only once: `scaffold()`
skips the request when the file is already there.

You can do the same thing by hand:

```bash
curl -s --cookie "session=$(cat ../inputs/.session)" https://adventofcode.com/2015/day/1/input
```

## How a day finds its input

Inside a day you call `util.ReadMultiLinesFile()` (a slice of lines), `util.ReadInput()`
(the whole file as one string) and so on. They all go through `util.InputPath()`:

1. If `AOC_INPUT` is set, use that file. This is how `go run . 2026 1 example.txt` works.
2. Otherwise, look at the call stack (`runtime.Callers`) to find the source file that
   called the helper, e.g. `.../go/2026/day1/main.go`. Its folder gives the year
   (`2026`) and day (`day1`).
3. Read `<repo>/inputs/2026/day1.txt`. `util.RepoRoot()` finds the repo from where
   `util/get-input.go` lives on disk, not from the folder you're in.

Go records source file paths when it compiles, which is why this works from any folder,
and why `go run ./2026/day1` works too.

## The session cookie

Your input is different from everyone else's, so downloading it means proving who you
are. Advent of Code has no API key; the site knows you by the `session` cookie your
browser gets when you log in.

To get it:

1. Log in at <https://adventofcode.com>.
2. Open the developer tools (`Cmd+Option+I` in Chrome, Edge, Arc and Firefox; in Safari,
   turn on the Develop menu in Settings → Advanced first).
3. Go to the **Application** tab (**Storage** in Firefox and Safari) → **Cookies** →
   `https://adventofcode.com`.
4. Copy the **value** of the cookie named `session`, a long string of letters and numbers.

Then save it in one of two places:

```bash
pbpaste > ../inputs/.session         # after copying it; inputs/ is gitignored
```

or put `export AOC_SESSION=...` in your shell config.

Keep it private: anyone with it can use your account as you. It lasts about a month,
so if downloads start failing with `400` or `500`, copy a fresh one. The site asks
scripts to identify themselves, so you can also set `AOC_USER_AGENT` to something like
`github.com/<you>/advent-of-code`.
