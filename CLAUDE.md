# Scribe

This repository holds skills that other projects load.
`README.md` says how to install and deploy them.

## How to write a skill

- Write short commands, in plain words.
- Give a short reason only where an agent could otherwise read the rule wrong.
- Put a short example in the sentence where it helps, such as "such as a count".
- Show the right form only.
  Write the wrong words only when those words are what the rule bans, such as a file named `utils`.
- Follow `prose` in the skill's own text.

## Where a rule stands

Write each rule in one skill, the widest one it holds for:

- `prose`: all text, comments and chat included.
- `conversation`: chat with the user, scratch files and file edits.
- `code-quality`: code in every language.
- `testing`: tests in every language.
- `<language>-code` and `<language>-testing`: only what is special to the language.

A rule for one project or one tool belongs in that project, never here.
