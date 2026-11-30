/**
 * @file Reading puzzle input. A day at `js/<year>/day<n>.js` reads `inputs/<year>/day<n>.txt`.
 */

import { readFileSync } from "node:fs";
import { basename, dirname, extname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

/**
 * The root of the repository (the folder that holds `go/`, `js/` and `inputs/`).
 * Worked out from where this file lives, so it doesn't depend on the current folder.
 *
 * @type {string}
 */
export const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");

/**
 * The path of the input file for the day that is running.
 *
 * The day comes from the script Node was started with (`process.argv[1]`): the folder
 * gives the year and the file name gives the day, so it works from any folder.
 * Set `AOC_INPUT` to a file path to read that file instead, for example the
 * example input from the puzzle text.
 *
 * @returns {string} The absolute path, e.g. `<repo>/inputs/2026/day1.txt`.
 */
export function inputPath() {
  if (process.env.AOC_INPUT) return process.env.AOC_INPUT;
  const script = resolve(process.argv[1]);
  const day = basename(script, extname(script));
  const year = basename(dirname(script));
  return join(repoRoot, "inputs", year, `${day}.txt`);
}

/**
 * The whole input as one string.
 *
 * @returns {string} The file's contents, without the trailing newline.
 * @throws {Error} If the input file doesn't exist.
 */
export function readInput() {
  return readFileSync(inputPath(), "utf8").replace(/\n+$/, "");
}

/**
 * The input split into lines.
 *
 * @returns {string[]} One string per line. Blank lines in the middle are kept as `""`.
 * @throws {Error} If the input file doesn't exist.
 */
export function readLines() {
  return readInput().split("\n");
}

/**
 * Every integer in a string, including negative ones.
 *
 * @param {string} text The text to search.
 * @returns {number[]} The integers in the order they appear, or `[]` if there are none.
 * @example
 * ints("x=-3, y=14"); // [-3, 14]
 */
export function ints(text) {
  return (text.match(/-?\d+/g) ?? []).map(Number);
}
