/**
 * @file Runs and scaffolds Advent of Code solutions. Run it from the `js/` folder:
 *
 * ```
 * node . 2024 1               run 2024 day 1 on your input
 * node . 2024 1 example.txt   run it on another input file instead
 * node . new 2026 1           create js/2026/day1.js and download the input
 * node . new                  same, for today's puzzle (during December)
 * ```
 *
 * Downloading needs your session cookie, either in the `AOC_SESSION` environment
 * variable or in `inputs/.session` (`inputs/` is gitignored). See README.md.
 */

import { spawnSync } from "node:child_process";
import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { repoRoot } from "./util/input.js";

/**
 * A puzzle's year and day, e.g. `[2026, 1]`.
 *
 * @typedef {[year: number, day: number]} YearDay
 */

/**
 * The code every new day starts with. Change it to change what `node . new` creates.
 *
 * @type {string}
 */
const dayTemplate = `// @ts-check
import { readLines } from "../util/input.js";

/**
 * @param {string[]} lines
 * @returns {number}
 */
function part1(lines) {
  return 0;
}

/**
 * @param {string[]} lines
 * @returns {number}
 */
function part2(lines) {
  return 0;
}

const lines = readLines();
console.log("part 1:", part1(lines));
console.log("part 2:", part2(lines));
`;

/** @type {string} */
const usage = "usage: node . <year> <day> [input file]  |  node . new [<year> <day>]";

/**
 * Reads the command-line arguments and either runs a day or creates one.
 *
 * @param {string[]} args The arguments after `node .`, e.g. `["2026", "1"]` or `["new"]`.
 * @returns {Promise<void>}
 * @throws {Error} If the arguments aren't valid.
 */
async function main(args) {
  if (args[0] === "new") {
    const [year, day] = yearAndDay(args.slice(1));
    await scaffold(year, day);
    return;
  }
  if (args.length < 2) throw new Error(usage);
  const [year, day] = yearAndDay(args.slice(0, 2));
  solve(year, day, args[2]);
}

/**
 * Reads `<year> <day>` from the arguments, or uses today's puzzle when there are none.
 *
 * @param {string[]} args Either empty, or a year and a day, e.g. `["2026", "1"]`.
 * @returns {YearDay}
 * @throws {Error} If the year or day isn't valid, or `args` is empty outside December.
 */
function yearAndDay(args) {
  if (args.length === 0) {
    // Puzzles unlock at midnight US Eastern time.
    const parts = Object.fromEntries(
      new Intl.DateTimeFormat("en-US", {
        timeZone: "America/New_York",
        year: "numeric",
        month: "numeric",
        day: "numeric",
      })
        .formatToParts(new Date())
        .map((p) => [p.type, Number(p.value)]),
    );
    if (parts.month !== 12) throw new Error("it is not December yet: pass the year and day");
    return [parts.year, parts.day];
  }
  if (args.length !== 2) throw new Error("expected a year and a day, e.g. 2026 1");
  const [year, day] = args.map(Number);
  if (!Number.isInteger(year) || !Number.isInteger(day) || year < 2015 || day < 1 || day > 25) {
    throw new Error(`not a valid year and day: ${args.join(" ")}`);
  }
  return [year, day];
}

/**
 * Where a day's solution lives.
 *
 * @param {number} year
 * @param {number} day
 * @returns {string} The absolute path, e.g. `<repo>/js/2026/day1.js`.
 */
const dayFile = (year, day) => join(repoRoot, "js", String(year), `day${day}.js`);

/**
 * Where a day's input lives.
 *
 * @param {number} year
 * @param {number} day
 * @returns {string} The absolute path, e.g. `<repo>/inputs/2026/day1.txt`.
 */
const inputFile = (year, day) => join(repoRoot, "inputs", String(year), `day${day}.txt`);

/**
 * Runs a day's solution as its own Node process, with its output going straight to the
 * terminal. Sets `process.exitCode` to the day's exit code.
 *
 * @param {number} year
 * @param {number} day
 * @param {string} [otherInput] A file to read instead of the day's input, passed to the
 *   day as `AOC_INPUT`.
 * @returns {void}
 * @throws {Error} If the day's file doesn't exist.
 */
function solve(year, day, otherInput) {
  const script = dayFile(year, day);
  if (!existsSync(script)) {
    throw new Error(`no solution at ${script} (create it with: node . new ${year} ${day})`);
  }
  const env = { ...process.env };
  if (otherInput) env.AOC_INPUT = resolve(otherInput);
  const result = spawnSync(process.execPath, [script], { stdio: "inherit", env });
  process.exitCode = result.status ?? 1;
}

/**
 * Creates a day's file from the template and downloads its input. Never overwrites a
 * file that already exists, and only downloads an input that isn't saved yet.
 * A failed download is reported, not thrown, so the day's file is still created.
 *
 * @param {number} year
 * @param {number} day
 * @returns {Promise<void>}
 */
async function scaffold(year, day) {
  const script = dayFile(year, day);
  if (existsSync(script)) {
    console.log("already exists:", script);
  } else {
    mkdirSync(dirname(script), { recursive: true });
    writeFileSync(script, dayTemplate);
    console.log("created", script);
  }

  const input = inputFile(year, day);
  if (existsSync(input)) {
    console.log("input already downloaded:", input);
    return;
  }
  try {
    await download(year, day, input);
    console.log("downloaded", input);
  } catch (err) {
    console.log("could not download the input:", err instanceof Error ? err.message : err);
    console.log("save it yourself to", input);
  }
}

/**
 * Your adventofcode.com session cookie, from `AOC_SESSION` or else `inputs/.session`.
 *
 * @returns {string} The cookie's value, or `""` if neither is set.
 */
function sessionCookie() {
  if (process.env.AOC_SESSION) return process.env.AOC_SESSION.trim();
  try {
    return readFileSync(join(repoRoot, "inputs", ".session"), "utf8").trim();
  } catch {
    return "";
  }
}

/**
 * Downloads a day's input from adventofcode.com, sending your session cookie.
 *
 * @param {number} year
 * @param {number} day
 * @param {string} dest Where to save the input.
 * @returns {Promise<void>}
 * @throws {Error} If there's no session cookie, or the site doesn't answer `200 OK`
 *   (not unlocked yet, the cookie expired, or the day doesn't exist).
 */
async function download(year, day, dest) {
  const session = sessionCookie();
  if (!session) throw new Error("no session cookie (set AOC_SESSION or write it to inputs/.session)");
  const url = `https://adventofcode.com/${year}/day/${day}/input`;
  const response = await fetch(url, {
    headers: {
      Cookie: `session=${session}`,
      // The AoC maintainer asks automated tools to say who they are.
      // Put your contact (e.g. your GitHub repo URL) in AOC_USER_AGENT.
      "User-Agent": process.env.AOC_USER_AGENT || "personal aoc runner (js)",
    },
  });
  if (!response.ok) {
    throw new Error(
      `${url} returned ${response.status} ${response.statusText} (not unlocked yet, or the session cookie expired)`,
    );
  }
  mkdirSync(dirname(dest), { recursive: true });
  writeFileSync(dest, await response.text());
}

main(process.argv.slice(2)).catch((err) => {
  console.error("error:", err instanceof Error ? err.message : err);
  process.exitCode = 1;
});
