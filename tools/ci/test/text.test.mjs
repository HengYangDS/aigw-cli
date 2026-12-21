import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import fs from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import test from "node:test";

const repository = path.resolve(import.meta.dirname, "../../..");

async function fixture(t) {
  const root = await fs.realpath(await fs.mkdtemp(path.join(os.tmpdir(), "aigw-text-checks-")));
  t.after(() => fs.rm(root, { recursive: true, force: true }));
  for (const relative of [".config/checks/markdownlint-cli2/.markdownlint-cli2.yaml"]) {
    const destination = path.join(root, relative);
    await fs.mkdir(path.dirname(destination), { recursive: true });
    await fs.copyFile(path.join(repository, relative), destination);
  }
  return root;
}

function run(
  root,
  module,
  files,
  input = JSON.stringify(files),
  timeout = 15_000,
  arguments_ = [],
) {
  const result = spawnSync(
    process.execPath,
    [path.isAbsolute(module) ? module : path.join(repository, "tools/ci", module), ...arguments_],
    { cwd: root, input, encoding: "utf8", timeout },
  );
  assert.equal(result.error, undefined);
  return {
    status: result.status,
    stdout: result.stdout,
    stderr: result.stderr,
    output: result.stdout + result.stderr,
  };
}

test("Markdown lint admits the canonical containers Prettier writes", async (t) => {
  const root = await fixture(t);
  const cases = {
    "tasks.md": "# Tasks\n\n- [ ] First.\n\n- [ ] Second.\n",
    "wrapped.md":
      "# Tasks\n\n- [ ] First action\n      and its evidence.\n\n- [ ] Second action.\n",
    "nested.md": "# Document\n\n- Parent.\n  - First.\n\n  - Second.\n- Next.\n",
    "quoted.md": "# Document\n\n> - First.\n>\n> - Second.\n",
    "paragraphs.md": "# Document\n\n- First paragraph.\n\n  Second paragraph.\n\n- Next item.\n",
    "literal.md":
      "# Document\n\n<!-- prettier-ignore -->\n```markdown\n- First.\n\n\n- Second.\n```\n",
    "blocks.md":
      "\n#   Document\nText.\n\n\n## Details\n\nRead the declaration\nand its evidence.\n\n- Command.\n  ```sh\n  aigw status\n  ```\n- Next.\n",
    "table.md": "# Document\n\n- Properties:\n  | Field |\n  | ----- |\n  | Value |\n- Next.\n",
    "width.md":
      '# Width\n\nKeep this deliberately long authored paragraph unchanged rather than rewrapping it to the configured presentation target width of one hundred columns.\n\n```js\nconst providers = ["primary-provider-one", "secondary-provider-two", "manual-provider-three"];\n```\n',
    "frontmatter.md": "---\nsubject: aigw:test\nrole: test\n---\n# Document\n\nText.\n",
    // Prettier alternates the marker of an adjacent list and chooses emphasis markers.
    "adjacent.md": "# Document\n\n- First list.\n\n* Second list.\n",
    "emphasis.md": "# Document\n\nAn *emphasized* word and intra*word*emphasis.\n",
  };
  // The options come from the file ETHOS reads, so the two cannot disagree.
  const declared = Object.fromEntries(
    (await fs.readFile(path.join(repository, ".config/checks/prettier/prettier.toml"), "utf8"))
      .split("\n")
      .map((line) => line.trim())
      .filter((line) => /^[a-z]+ = /.test(line))
      .map((line) => {
        const [name, value] = line.split(" = ");
        return [name, value.startsWith('"') ? value.slice(1, -1) : Number(value)];
      }),
  );
  const { format } = await import("../../../node_modules/prettier/index.mjs");
  for (const [name, content] of Object.entries(cases)) {
    const canonical = await format(content, { filepath: name, ...declared });
    await fs.writeFile(path.join(root, name), canonical);
  }
  const files = Object.keys(cases);
  const before = await Promise.all(files.map((name) => fs.readFile(path.join(root, name), "utf8")));
  const checked = run(root, "markdown/lint.mjs", files);
  assert.equal(checked.status, 0, checked.output);
  assert.equal(checked.stderr, "", checked.output);
  assert.ok(checked.stdout.includes("markdown-lint  ok"), checked.output);
  const after = await Promise.all(files.map((name) => fs.readFile(path.join(root, name), "utf8")));
  assert.deepEqual(after, before);
});

test("Markdown uses declared engine packages without the CLI or parent fallback", async (t) => {
  const root = await fixture(t);
  const module = path.join(root, "tools/ci/markdown/lint.mjs");
  const document = path.join(root, "document.md");
  const content = "# Document\n\n## Details\n";
  await fs.mkdir(path.dirname(module), { recursive: true });
  await fs.copyFile(path.join(repository, "tools/ci/markdown/lint.mjs"), module);
  await fs.copyFile(
    path.join(repository, "tools/ci/presentation.mjs"),
    path.join(root, "tools/ci/presentation.mjs"),
  );
  await fs.writeFile(document, content);
  const dependencies = path.join(root, "node_modules");
  await fs.mkdir(dependencies);
  for (const name of ["markdownlint", "js-yaml"]) {
    await fs.symlink(
      path.join(repository, "node_modules", name),
      path.join(dependencies, name),
      "junction",
    );
  }
  let result = run(root, module, [document]);
  assert.equal(result.status, 0, result.output);
  assert.ok(result.output.includes("checked 1"), result.output);
  await fs.unlink(path.join(dependencies, "markdownlint"));
  result = run(root, module, [document]);
  assert.notEqual(result.status, 0, result.output);
  assert.ok(result.output.includes("ENOENT"), result.output);
  assert.equal(await fs.readFile(document, "utf8"), content);
});

test("Markdown enforces native document structure without inline suppression", async (t) => {
  const root = await fixture(t);
  for (const [name, content, rule] of [
    ["document", "# Document\n\n## First\n\n```sh\naigw status\n```\n", ""],
    [
      "OpenSpec",
      "## ADDED Requirements\n\n### Requirement: First\n\n#### Scenario: Accepted\n\n- Expected.\n\n### Requirement: Second\n\n#### Scenario: Accepted\n\n- Expected.\n",
      "",
    ],
    ["heading progression", "# Document\n\n### Details\n", "MD001"],
    [
      "inline suppression",
      "<!-- markdownlint-disable MD001 -->\n# Document\n\n### Details\n",
      "MD001",
    ],
    ["sibling uniqueness", "# Document\n\n## Details\n\nText.\n\n## Details\n", "MD024"],
    ["single title", "# First\n\nText.\n\n# Second\n", "MD025"],
    ["heading punctuation", "# Document\n\n## Details:\n", "MD026"],
    ["question heading", "# Document\n\n## Which backend should I use?\n", ""],
    ["semantic heading", "# Document\n\n**Details**\n\nText.\n", "MD036"],
    ["emphasized sentence", "# Document\n\n**Keep the original configuration.**\n", ""],
    [
      "OpenSpec labels",
      "## Goals / Non-Goals\n\n**Goals:**\n\n- Preserve ownership.\n\n**Non-Goals:**\n\n- Change client state.\n",
      "",
    ],
    ["fence language", "# Document\n\n```\naigw status\n```\n", "MD040"],
    ["repeated blank lines", "# Document\n\n\nText.\n", "MD012"],
    ["missing heading separator", "# Document\nText.\n", "MD022"],
    [
      "missing frontmatter separator",
      "---\nsubject: aigw:test\nrole: test\n---\n# Document\n\nText.\n",
      "MD022",
    ],
    ["missing fence separator", "# Document\n\nText.\n```sh\naigw status\n```\n", "MD031"],
    ["missing list separator", "# Document\n\nText.\n- Item.\n", "MD032"],
    [
      "tight wrapped tasks",
      "# Tasks\n\n- [ ] First action\n      and its verification.\n- [ ] Second action.\n",
      "",
    ],
    ["isolated task separator", "# Tasks\n\n- [ ] First.\n- [ ] Second.\n\n- [ ] Third.\n", ""],
    ["loose single-paragraph list", "# Document\n\n1. First.\n\n2. Second.\n", ""],
    [
      "nested single-paragraph list",
      "# Document\n\n- Parent.\n  - First.\n\n  - Second.\n- Next parent.\n",
      "",
    ],
    ["quoted single-paragraph list", "# Document\n\n> - First.\n>\n> - Second.\n", ""],
    [
      "multi-paragraph list",
      "# Document\n\n- First paragraph.\n\n  Second paragraph.\n\n- Next item.\n",
      "",
    ],
    [
      "list with fenced example",
      "# Document\n\n- Command.\n\n  ```sh\n  aigw status\n\n\n  aigw check\n  ```\n\n- Next item.\n",
      "",
    ],
    ["list-looking code", "# Document\n\n```markdown\n- First.\n\n- Second.\n```\n", ""],
    ["independent lists", "# Document\n\n- First.\n\nParagraph.\n\n- Second.\n", ""],
    [
      "structural rule cannot be disabled inline",
      "# Document\n\n<!-- markdownlint-disable MD040 -->\n```\naigw status\n```\n",
      "MD040",
    ],
    ["missing table separator", "# Document\n\nText.\n| Field |\n| ----- |\n| Value |\n", ""],
    ["separator style", "# Document\n\nText.\n\n***\n\nText.\n", "MD035"],
    ["table columns", "# Document\n\n| First | Second |\n| ----- | ------ |\n| Value |\n", "MD056"],
    [
      "table alignment",
      "# Document\n\n| First | Second |\n| ----- | ------ |\n| Value  | Result |\n",
      "MD060",
    ],
  ]) {
    await t.test(name, async () => {
      const file = path.join(root, "document.md");
      await fs.writeFile(file, content);
      const result = run(root, "markdown/lint.mjs", [file]);
      assert.equal(result.status === 0, rule === "", result.output);
      assert.ok(result.output.includes(rule || "checked 1 Markdown files"), result.output);
      assert.equal(await fs.readFile(file, "utf8"), content);
    });
  }
});

test("Markdown rejects warnings and missing native inputs", async (t) => {
  for (const [name, policy, diagnostic] of [
    ["warning", "MD001: warning\n", "MD001"],
    ["missing policy", "", "ENOENT"],
    ["missing dependency", "MD001: true\n", "ENOENT"],
  ]) {
    await t.test(name, async (t) => {
      const root = await fixture(t);
      const policyPath = path.join(
        root,
        ".config/checks/markdownlint-cli2/.markdownlint-cli2.yaml",
      );
      if (policy)
        await fs.writeFile(
          policyPath,
          "config:\n" +
            policy
              .split("\n")
              .map((line) => (line ? "  " + line : ""))
              .join("\n"),
        );
      else await fs.rm(policyPath);
      const file = path.join(root, "document.md");
      const content = "# Document\n\n### Details\n";
      await fs.writeFile(file, content);
      let module = "markdown/lint.mjs";
      if (name === "missing dependency") {
        module = path.join(root, "tools/ci/markdown/lint.mjs");
        await fs.mkdir(path.dirname(module), { recursive: true });
        await fs.copyFile(path.join(repository, "tools/ci/markdown/lint.mjs"), module);
        await fs.copyFile(
          path.join(repository, "tools/ci/presentation.mjs"),
          path.join(root, "tools/ci/presentation.mjs"),
        );
      }
      const result = run(root, module, [file]);
      assert.notEqual(result.status, 0, result.output);
      assert.ok(result.output.includes(diagnostic), result.output);
      if (name === "warning") {
        assert.equal(result.stderr, "", result.output);
        assert.ok(result.stdout.includes("markdown-lint  failed"), result.output);
      }
      assert.equal(await fs.readFile(file, "utf8"), content);
    });
  }
});

test("native text checkers consume the complete pipe without changing source", async (t) => {
  const root = await fixture(t);
  const file = path.join(root, "document.md");
  const content = "# Document\n\n```text\nA --> B\n```\n";
  await fs.writeFile(file, content);
  const encoded = JSON.stringify([file]);
  const input = encoded.slice(0, 1) + " \n".repeat(1 << 19) + encoded.slice(1);
  const result = run(root, "markdown/lint.mjs", [file], input);
  assert.equal(result.status, 0, result.output);
  assert.ok(result.output.includes("checked 1"), result.output);
  assert.equal(await fs.readFile(file, "utf8"), content);
});
