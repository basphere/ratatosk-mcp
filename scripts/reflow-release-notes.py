#!/usr/bin/env python3
"""Join hard-wrapped Markdown paragraphs and list items into single lines.

CHANGELOG.md is wrapped at ~78 columns. In a repository file GitHub renders a
newline inside a paragraph as a space, but in a release body it renders every
newline as a line break, so the release page shows the changelog broken at
78 columns (worse on a phone, where the screen wraps first). The release
workflow pipes the tag's CHANGELOG section through this script.

Left untouched: fenced code, tables, headings, block quotes, HTML lines,
horizontal rules, indented code, blank lines, and explicit hard breaks (a line
ending in two spaces or a backslash). Running it twice gives the same text.

Usage: reflow-release-notes.py < in.md > out.md
       reflow-release-notes.py --selftest
"""
import re
import sys

FENCE = re.compile(r"^\s*(```|~~~)")
ITEM = re.compile(r"^\s*([-*+]|\d+[.)])\s+")
ALONE = re.compile(r"^\s*(#{1,6}\s|\||>|<|([-*_])(\s*\2){2,}\s*$)")


def reflow(text):
    out, block, in_fence = [], None, False

    def flush():
        nonlocal block
        if block is not None:
            out.append(block)
            block = None

    for line in text.split("\n"):
        if FENCE.match(line):
            flush()
            out.append(line)
            in_fence = not in_fence
            continue
        if in_fence or not line.strip() or ALONE.match(line):
            flush()
            out.append(line)
            continue
        if ITEM.match(line):
            flush()
            block = line.rstrip()
        elif block is None:
            if re.match(r"^( {4,}|\t)", line):  # indented code
                out.append(line)
                continue
            block = line.rstrip()
        else:
            block += " " + line.strip()
        if line.endswith("  "):  # explicit hard break: end the block here and keep the break
            block += "  "
            flush()
        elif line.rstrip().endswith("\\"):
            flush()
    flush()
    return "\n".join(out)


def selftest():
    cases = [
        ("- **Bold start\n  continues.** More text\n  and more.\n- Next item\n",
         "- **Bold start continues.** More text and more.\n- Next item\n"),
        ("A paragraph\nwrapped twice\nhere.\n\n### Heading\nText after\na heading.\n",
         "A paragraph wrapped twice here.\n\n### Heading\nText after a heading.\n"),
        ("```\nkeep\n  this\n```\n| a | b |\n|---|---|\n| 1 | 2 |\n",
         "```\nkeep\n  this\n```\n| a | b |\n|---|---|\n| 1 | 2 |\n"),
        ("- outer\n  wrapped\n  - inner item\n    wrapped too\n",
         "- outer wrapped\n  - inner item wrapped too\n"),
        ("line with a break  \nnext line\n", "line with a break  \nnext line\n"),
        ("> quoted\n> lines\n\n    indented code\n", "> quoted\n> lines\n\n    indented code\n"),
        ("1. first\n   wrapped\n2. second\n", "1. first wrapped\n2. second\n"),
    ]
    bad = 0
    for src, want in cases:
        got = reflow(src)
        if got != want or reflow(got) != got:
            bad += 1
            print("FAIL\n--- in\n%s--- want\n%s--- got\n%s" % (src, want, got))
    print("reflow-release-notes selftest: %d cases, %d failed" % (len(cases), bad))
    return 1 if bad else 0


if __name__ == "__main__":
    if sys.argv[1:] == ["--selftest"]:
        sys.exit(selftest())
    text = sys.stdin.read()
    crlf = "\r\n" in text  # a body edited in the web UI — give it back the way it came
    done = reflow(text.replace("\r\n", "\n"))
    sys.stdout.write(done.replace("\n", "\r\n") if crlf else done)
