// Human frames for the repository's Node checkers: one frame per result on
// standard output, naming the command and its state first.
import { Console } from "node:console";

const frames = new Console({ stdout: process.stdout, stderr: process.stdout, colorMode: false });
const rule = "─".repeat(40);
const symbols = { ok: "✓", failed: "✗" };

// writeFrame writes the result of command in outcome: the title line, a rule,
// then one indented line per reason under the outcome's symbol.
export function writeFrame(command, outcome, reasons = []) {
  frames.log(`${command}  ${outcome}`);
  frames.log(rule);
  for (const line of reasons.flatMap((reason) => reason.split(/\r?\n/))) {
    if (line !== "") frames.log(`  ${symbols[outcome]} ${line}`);
  }
}
