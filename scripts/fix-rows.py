#!/usr/bin/env python3
"""Strike numbered table rows with verdicts in the per-cell house grammar.

Rewrites a table row ``| 3 | open | note |`` into
``| ~~3~~ **verdict** | ~~open~~ | ~~note~~ |``: one strike span per cell,
the form that survives a dprint realignment (a whole-row span is fragmented
by it; docs-health lesson of 2026-11-24).

Atomic per file: the file is written only when EVERY verdict resolves to
exactly one row. One ambiguous or missing row aborts the whole file with no
write. This replaces the session tool of the 2026-11-14 passes, which matched
by row number alone and struck the first match: seven rows were over-struck
in pass 3.

Usage:
  fix-rows.py <file> <spec>              apply
  fix-rows.py --dry-run <file> <spec>    report, write NOTHING
  fix-rows.py --self-test                hermetic fixture probes

<spec> is a JSON object, given inline or as the path of a JSON file. It maps
a row number to a verdict:

  {"3": "done", "7": ["anchor text", "fixed"]}

A bare verdict requires the row number to occur on exactly ONE table row of
the file, struck or not. An anchor verdict requires exactly one row with that
number to CONTAIN the anchor text. A row whose number cell is already struck
is left as it is and reported as already struck.

Exit 0: every verdict applied, or already struck (nothing to do). Exit 1: the
arguments, the file or the spec could not be read or are malformed. Exit 2: at
least one verdict did not resolve to exactly one row; nothing was written.
"""

from __future__ import annotations

import contextlib
import io
import json
import re
import shutil
import sys
import tempfile
from pathlib import Path

NUMBER_CELL = re.compile(r"^(\d+)$")
STRUCK_NUMBER_CELL = re.compile(r"^~~(\d+)~~")
USAGE = "usage: fix-rows.py [--dry-run] <file> <spec>   |   fix-rows.py --self-test"
EXIT_OK = 0
EXIT_USAGE = 1
EXIT_UNRESOLVED = 2


def parse_row(line: str) -> tuple[int, bool] | None:
    """Return (number, struck) for a numbered table row, else None.

    Three shapes are numbered rows: ``| 3 | ...``, ``| ~~3~~ **v** | ...`` and
    the fleet's broken ``| ~~ | 3 | ...`` (the strike landed in its own cell).
    Anything else is not a numbered row.
    """
    if not line.startswith("|"):
        return None

    cells = line.split("|")[1:-1]
    if len(cells) < 2:
        return None

    first = cells[0].strip()
    struck = STRUCK_NUMBER_CELL.match(first)
    if struck:
        return int(struck.group(1)), True

    if NUMBER_CELL.match(first):
        return int(first), False

    second = cells[1].strip()
    if first == "~~" and NUMBER_CELL.match(second):
        return int(second), False

    return None


def rewrite_row(line: str, number: int, verdict: str) -> str:
    """Return the row with every cell struck and the verdict on the first cell.

    The broken shape (its number sits in the second cell) is normalized into
    the house grammar: the verdict takes the first cell and the stray number
    cell is struck like any other cell.
    """
    cells = line.split("|")[1:-1]
    cells[0] = f" ~~{number}~~ **{verdict}** "

    struck = [""]
    struck += [cell if "~~" in cell else f" ~~{cell.strip()}~~ " for cell in cells]
    struck.append("")

    return "|".join(struck)


def normalize_spec(raw: object) -> dict[int, tuple[str | None, str]] | str:
    """Return {row number: (anchor or None, verdict)}, or an error message."""
    if not isinstance(raw, dict):
        return "the spec must be a JSON object"

    verdicts: dict[int, tuple[str | None, str]] = {}

    for key, value in raw.items():
        if not isinstance(key, str) or not NUMBER_CELL.match(key):
            return f"spec key {key!r} is not a row number"
        if isinstance(value, str):
            verdicts[int(key)] = (None, value)
            continue
        if (
            isinstance(value, list)
            and len(value) == 2
            and isinstance(value[0], str)
            and isinstance(value[1], str)
        ):
            verdicts[int(key)] = (value[0], value[1])
            continue
        return f"spec value for row {key} is neither a verdict nor [anchor, verdict]"

    return verdicts


def resolve(
    lines: list[str], verdicts: dict[int, tuple[str | None, str]]
) -> tuple[dict[int, tuple[int, str]], list[int], list[str]]:
    """Map each verdict to its line index; report struck rows and errors."""
    rows: dict[int, list[tuple[int, bool]]] = {}

    for index, line in enumerate(lines):
        parsed = parse_row(line)
        if parsed is not None:
            number, struck = parsed
            rows.setdefault(number, []).append((index, struck))

    targets: dict[int, tuple[int, str]] = {}
    already: list[int] = []
    errors: list[str] = []

    for number, (anchor, verdict) in sorted(verdicts.items()):
        candidates = rows.get(number, [])
        described = (
            f"row {number} (anchor {anchor!r})"
            if anchor is not None
            else f"row {number}"
        )

        if anchor is not None:
            candidates = [row for row in candidates if anchor in lines[row[0]]]

        if len(candidates) != 1:
            errors.append(
                f"{described}: {len(candidates)} candidate rows, exactly one is required"
            )
            continue

        index, struck = candidates[0]
        if struck:
            already.append(number)
            continue

        targets[index] = (number, verdict)

    return targets, already, errors


def run(argv: list[str]) -> int:
    """Apply or preview one spec on one file; return the exit code."""
    dry_run = "--dry-run" in argv
    args = [arg for arg in argv if arg != "--dry-run"]

    if len(args) != 2:
        print(USAGE)
        return EXIT_USAGE

    path, spec_argument = Path(args[0]), args[1]

    try:
        text = path.read_text(encoding="utf-8")
    except OSError as error:
        print(f"fix-rows: cannot read {path}: {error}")
        return EXIT_USAGE

    spec_path = Path(spec_argument)
    try:
        raw = json.loads(
            spec_path.read_text(encoding="utf-8")
            if spec_path.is_file()
            else spec_argument
        )
    except (OSError, ValueError) as error:
        print(f"fix-rows: cannot read the spec: {error}")
        return EXIT_USAGE

    verdicts = normalize_spec(raw)
    if isinstance(verdicts, str):
        print(f"fix-rows: {verdicts}")
        return EXIT_USAGE

    lines = text.split("\n")
    targets, already, errors = resolve(lines, verdicts)

    for unresolved in errors:
        print(f"UNRESOLVED {unresolved}")
    if errors:
        print(f"{path}: {len(errors)} unresolved verdict(s); nothing was written")
        return EXIT_UNRESOLVED

    for index, (number, verdict) in sorted(targets.items()):
        lines[index] = rewrite_row(lines[index], number, verdict)

    if dry_run:
        print(
            f"{path}: dry run, {len(targets)} would be applied, {len(already)} already struck; nothing was written"
        )
        return EXIT_OK

    try:
        path.write_text("\n".join(lines), encoding="utf-8")
    except OSError as error:
        print(f"fix-rows: cannot write {path}: {error}")
        return EXIT_USAGE

    print(f"{path}: applied {len(targets)} verdict(s), {len(already)} already struck")
    return EXIT_OK


def self_test() -> int:
    """Run hermetic probes on a fixture file in a temporary directory."""
    fixture_directory = Path(tempfile.mkdtemp(prefix="fix-rows-selftest-"))
    fixture = fixture_directory / "report.md"
    original = """# Report

| Item | Status | Note |
| --- | --- | --- |
| 3 | open | first table |
| 4 | open | other |

## Second

| Item | Status | Note |
| --- | --- | --- |
| 3 | open | second table |
| ~~5~~ **done** | was fixed |
| ~~ | 6 | broken shape |
"""
    spec_file = fixture_directory / "spec.json"
    passed = 0

    def check(name: str, condition: bool) -> None:
        nonlocal passed
        if not condition:
            shutil.rmtree(fixture_directory, ignore_errors=True)
            print(f"SELF-TEST FAILED: {name}")
            sys.exit(1)
        passed += 1

    def attempt(argv: list[str]) -> tuple[int, str, str]:
        """Run one call on a fresh copy of the fixture; return (exit code, output, file after)."""
        fixture.write_text(original, encoding="utf-8")
        out = io.StringIO()
        with contextlib.redirect_stdout(out):
            code = run(argv)
        return code, out.getvalue(), fixture.read_text(encoding="utf-8")

    code, _, after = attempt([str(fixture), '{"3": "done"}'])
    check("a row number on two rows is refused", code == EXIT_UNRESOLVED)
    check("a refused spec leaves the file byte-identical", after == original)

    code, out, after = attempt([str(fixture), '{"3": ["second table", "done"]}'])
    rewritten = "| ~~3~~ **done** | ~~open~~ | ~~second table~~ |"
    check("an anchor resolves the right row", code == EXIT_OK and rewritten in after)
    check("the other row with that number stays", "| 3 | open | first table |" in after)
    check(
        "a cell that already carries a strike is not struck twice",
        after.count("~~3~~ **done**") == 1,
    )

    code, out, after = attempt(["--dry-run", str(fixture), '{"4": "fixed"}'])
    check("a dry run exits 0", code == EXIT_OK)
    check("a dry run writes nothing", after == original)
    check("a dry run says so", "nothing was written" in out)

    code, out, after = attempt([str(fixture), '{"5": "done again"}'])
    check(
        "an already struck row is not an error",
        code == EXIT_OK and "1 already struck" in out,
    )
    check(
        "an already struck row is untouched", "| ~~5~~ **done** | was fixed |" in after
    )

    code, _, after = attempt([str(fixture), '{"99": "done"}'])
    check(
        "a missing row number is refused", code == EXIT_UNRESOLVED and after == original
    )

    fixture.write_text(
        original.replace("| 4 | open | other |", "| 3 | open | first table too |"),
        encoding="utf-8",
    )
    captured = io.StringIO()
    with contextlib.redirect_stdout(captured):
        code = run([str(fixture), '{"3": ["first table", "done"]}'])
    check("an anchor on two rows is refused", code == EXIT_UNRESOLVED)
    check(
        "a refused anchored spec writes nothing",
        "first table too" in fixture.read_text(encoding="utf-8"),
    )

    code, _, after = attempt([str(fixture), '{"6": "fixed"}'])
    broken = "| ~~6~~ **fixed** | ~~6~~ | ~~broken shape~~ |"
    check("the broken row shape is rewritten", code == EXIT_OK and broken in after)

    spec_file.write_text('{"4": "fixed"}', encoding="utf-8")
    code, _, after = attempt([str(fixture), str(spec_file)])
    check(
        "a spec file path works like inline JSON",
        code == EXIT_OK and "| ~~4~~ **fixed** |" in after,
    )

    code, _, after = attempt([str(fixture), '{"4": "fixed", "99": "done"}'])
    check(
        "one unresolved verdict holds back the resolved one",
        code == EXIT_UNRESOLVED and after == original,
    )

    code, _, _ = attempt([str(fixture), '{"4": ["only an anchor"]}'])
    check("a malformed verdict is a usage error", code == EXIT_USAGE)
    code, _, _ = attempt([str(fixture), "not json"])
    check("unparseable JSON is a usage error", code == EXIT_USAGE)
    code, _, _ = attempt([str(fixture)])
    check("a missing argument is a usage error", code == EXIT_USAGE)

    shutil.rmtree(fixture_directory, ignore_errors=True)
    print(f"SELF-TEST OK ({passed} probes)")
    return EXIT_OK


def main() -> int:
    """Entry point."""
    argv = sys.argv[1:]
    if "--self-test" in argv:
        return self_test()
    return run(argv)


if __name__ == "__main__":
    sys.exit(main())
