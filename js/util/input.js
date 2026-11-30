import { readFileSync } from "node:fs";
import { basename, dirname, extname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

// The root of the repository (the folder that holds go/, js/ and inputs/).
// Worked out from where this file lives, so it doesn't depend on the current folder.
export const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");

// The input file for the day that is running.
//
// A solution at js/<year>/day<n>.js reads inputs/<year>/day<n>.txt.
// The day comes from the script Node was started with (process.argv[1]), so it works
// from any folder. Set AOC_INPUT to a file path to read that file instead
// (handy for the example input from the puzzle text).
export function inputPath() {
  if (process.env.AOC_INPUT) return process.env.AOC_INPUT;
  const script = resolve(process.argv[1]);
  const day = basename(script, extname(script));
  const year = basename(dirname(script));
  return join(repoRoot, "inputs", year, `${day}.txt`);
}

// The whole input as one string, without the trailing newline.
export function readInput() {
  return readFileSync(inputPath(), "utf8").replace(/\n+$/, "");
}

// The input as an array of lines.
export function readLines() {
  return readInput().split("\n");
}

// Every integer in a string, including negative ones: ints("x=-3, y=14") → [-3, 14]
export function ints(text) {
  return (text.match(/-?\d+/g) ?? []).map(Number);
}
