# advent-of-code

My [Advent of Code](https://adventofcode.com) solutions, in whichever languages I feel like:

- Go — `go/<year>/day<n>/`
- JS — `js/<year>/`
- Python — coming

## Inputs

Puzzle inputs live in `inputs/<year>/day<n>.txt`. The folder is gitignored, because
Advent of Code asks people not to publish their inputs.

## Go

Run everything from the `go/` folder:

```bash
go run . 2024 7                  # run 2024 day 7 on my input
go run . 2024 7 example.txt      # run it on another file (e.g. the example from the puzzle)
go run . new 2026 1              # create go/2026/day1/main.go and download the input
go run . new                     # same, for today's puzzle (during December)
```

`go run ./2024/day7` also works, from any folder. Solutions read their input through
`aoc/util` (`util.ReadMultiLinesFile()`, `util.ReadInput()` and so on), which finds the right
file from the solution's folder.

Downloading inputs needs the `session` cookie from adventofcode.com, either in the
`AOC_SESSION` environment variable or saved to `inputs/.session`. Set `AOC_USER_AGENT`
to something with your contact details, as the site asks automated tools to do.
