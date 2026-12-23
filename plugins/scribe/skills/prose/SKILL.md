---
name: prose
description: Rules for all text an agent writes — chat replies, markdown files, code comments, docstrings. Load at the start of every session.
---

# Prose Skill

## Content

- Start with the answer or the conclusion.
- State each fact once, in the place it belongs.
  Write no recap, and never add the opposite of what the text already says.
- Leave out what the reader can already see in a heading, an example or the code beside the text.
- Cut every sentence that would not change what the reader does.
- Cut words that add emphasis without meaning, such as "actually", "really", "fully", "just" and "simply".

## Details that go out of date

- Write no detail that the reader can look up and that changes on its own, such as a count or a list of current callers:
  the text goes wrong and nothing warns you.
  Say where to look it up, such as a command, a directory or a group.
- Name a function or file exactly, in backticks, so that a search finds the sentence after a rename.
- Two kinds of text may hold such details:
  a report of one measured run, and the definition of a closed set whose size is fixed on purpose.

## Line breaks

These rules cover text in files: markdown, comments and docstrings. They do not cover chat replies.

- Write one sentence per line.
  Break also after a semicolon, or after a comma before "and", "but" or "or",
  when the words that follow have their own subject and verb.
- Split a long sentence over several lines, also at a colon or another comma, but never in the middle of a phrase.
  When it has no such place to break, write shorter sentences.
- Keep each line under 120 characters of text, not counting indentation, a comment marker or a list marker.
- Never fill lines to a fixed width: one changed word would then move the text on every line below it in the diff.
- A line may be longer when a URL, a code span or an identifier alone passes the limit.
- Keep a heading, a table cell and a blockquote on one line, whatever its length.
- Break with a plain newline, never with trailing spaces or a backslash.

## Markdown

- Give a heading only to a section a reader may want to find or skip.
  Write a text of a few paragraphs without headings.
- Don't skip heading levels.
- Put metadata in a generated `.md` file in a fenced `yaml` block.
  Use `---` frontmatter only in files the platform parses, such as `SKILL.md`: previewers hide it.
