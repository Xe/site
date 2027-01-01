import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { test } from "node:test";

// XML 1.0 Char production: HT, LF, CR, and the allowed Unicode ranges.
// Forbidden characters are invalid even inside an RSS CDATA section.
function invalidXMLCharacters(text) {
  const errors = [];
  for (const [index, line] of text.split("\n").entries()) {
    let column = 1;
    for (const char of line) {
      const cp = char.codePointAt(0);
      if (
        cp !== 0x9 &&
        cp !== 0xa &&
        cp !== 0xd &&
        !(cp >= 0x20 && cp <= 0xd7ff) &&
        !(cp >= 0xe000 && cp <= 0xfffd) &&
        !(cp >= 0x10000 && cp <= 0x10ffff)
      ) {
        errors.push(
          `${index + 1}:${column}: U+${cp.toString(16).toUpperCase().padStart(4, "0")}`,
        );
      }
      column++;
    }
  }
  return errors;
}

function* contentFiles(dir) {
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const filename = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      yield* contentFiles(filename);
    } else if (entry.isFile() && /\.mdx?$/.test(entry.name)) {
      yield filename;
    }
  }
}

test("XML 1.0 allows whitespace and Unicode, but not vertical tabs", () => {
  assert.deepEqual(invalidXMLCharacters("hello\t\r\n世界 🐈"), []);
  assert.deepEqual(
    invalidXMLCharacters("secret file\u000b}"),
    ["1:12: U+000B"],
  );
  assert.deepEqual(invalidXMLCharacters("\u0000\u000c\ufffe\uffff"), [
    "1:1: U+0000",
    "1:2: U+000C",
    "1:3: U+FFFE",
    "1:4: U+FFFF",
  ]);
});

test("Markdown content contains no characters forbidden in RSS XML", () => {
  const root = fileURLToPath(new URL("../", import.meta.url));
  const source = path.join(root, "lume", "src");
  const decoder = new TextDecoder("utf-8", { fatal: true });
  const errors = [];
  let files = 0;

  for (const filename of contentFiles(source)) {
    files++;
    const text = decoder.decode(readFileSync(filename));
    for (const error of invalidXMLCharacters(text)) {
      errors.push(`${path.relative(root, filename)}:${error}`);
    }
  }

  assert.ok(files > 0, "No content files found");
  assert.deepEqual(errors, [], errors.join("\n"));
});
