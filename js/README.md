# JS solutions

Plain Node.js 26, no dependencies and nothing to install. Each day is one script at
`<year>/day<n>.js`, and they share helpers from `util/`.

```
js/
├── main.js        the runner: runs a day, or creates a new one
├── package.json   ES modules, main.js as the entry point, and the Node version
├── util/input.js  reading input
└── 2026/
    ├── day1.js
    └── day2.js …
```

## Node version

`package.json` pins Node 26 in `devEngines`. Vite+ reads that and uses Node 26 inside
`js/` (downloading it if needed), whatever your global default is. To move to a newer
version later: `vp env pin <version> --target dev-engines --force`.

## Types without installing anything

`main.js` and `util/` are typed with JSDoc comments (`@param`, `@returns` and so on), so
any editor running the TypeScript language server (Zed, Neovim with `ts_ls` or `vtsls`)
shows descriptions and types on hover.

Every new day starts with `// @ts-check` on its first line. That turns on type checking
for that file, so mistakes like calling a string method on the `number[]` from `ints()`
get underlined. It works with no `jsconfig.json`, `package.json` dependencies or
`node_modules`, because the days only use plain JS and `util/`, and the types come from
the JSDoc there.

The one catch: Node's own APIs (`node:fs`, `process`, …) have no types without installing
`@types/node`, so using them in a day shows an error. Keep Node APIs in `util/`, where
they aren't type-checked.

## Everyday use

Run these from this `js/` folder:

```bash
node . new                 # start today's puzzle (only works in December)
node . new 2026 1          # start a specific day
node . 2026 1              # run it on my input
node . 2026 1 example.txt  # run it on another file
```

`node .` means "run the package in this folder", and `package.json` says that's
`main.js`. You can also run a day directly from any folder: `node 2026/day1.js`.

## How `main.js` works

It works the same way as the Go runner (see `go/README.md`).

### 1. Running a day: `node . 2026 1`

1. `main()` sees two numbers and calls `yearAndDay()` to check them (the year must be
   2015 or later, the day 1–25).
2. `solve()` checks that `2026/day1.js` exists, then starts it as a separate Node
   process (`spawnSync`) with its output going straight to your terminal.
3. If you passed a file (`example.txt`), `solve()` turns it into a full path and gives it
   to the day as the `AOC_INPUT` environment variable.

### 2. Starting a day: `node . new 2026 1`

1. `main()` sees `new`. With no year and day after it, `yearAndDay()` uses today's date
   in US Eastern time, since puzzles unlock at midnight there. Outside December it stops
   and asks you to pass them.
2. `scaffold()` creates `2026/day1.js` from `dayTemplate` (near the top of
   `main.js`), unless the file already exists, so it never overwrites your work.
3. If `../inputs/2026/day1.txt` doesn't exist yet, `download()` fetches it, sending your
   session cookie. If that fails, it says why and where to save the input yourself. The
   day's file is still created.

Change `dayTemplate` if you want every new day to start differently.

### How the download works

There's no official API. Each input is a plain page at
`https://adventofcode.com/<year>/day/<day>/input`, and the site picks *your* input from
your `session` cookie. `download()` calls `fetch()` on that URL with the cookie and a
`User-Agent` header, and saves the text to `inputs/<year>/day<n>.txt`. Any status other
than `200 OK` is an error: not unlocked yet, cookie expired, or a day that doesn't exist.

It downloads each input only once, and the Go and JS runners save to the same
`inputs/` folder, so a day you started in Go already has its input for JS.

How to get the session cookie is in `go/README.md` under "The session cookie".

## How a day finds its input

`util/input.js` has:

- `readInput()`: the whole input as one string
- `readLines()`: the input as an array of lines
- `ints(text)`: every integer in a string, e.g. `ints("x=-3, y=14")` gives `[-3, 14]`

They read from `inputPath()`:

1. If `AOC_INPUT` is set, use that file. This is how `node . 2026 1 example.txt` works.
2. Otherwise, take the script Node was started with (`process.argv[1]`, e.g.
   `.../js/2026/day1.js`). Its folder gives the year and its file name the day.
3. Read `<repo>/inputs/2026/day1.txt`. `repoRoot` is found from where `util/input.js`
   lives on disk, not from the folder you're in.
