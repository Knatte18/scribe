---
name: handoff
description: Write a handoff document so a fresh session can continue this conversation's work.
argument-hint: "[path/to/file.md] [what will the next session focus on?]"
---

# Handoff Skill

Write a document that lets a fresh agent continue the work in this conversation.
Save it to the path in the arguments, or to `.scratch/handoff.md` under the current working directory.
Any other argument says what the next session will work on: fit the document to it.

## Content

- Let the first line tell the next agent to load `scribe:prose` and `scribe:conversation` before it reads on.
- Write what the next agent needs to act: work in flight, open pull requests, open questions, decisions and constraints.
- List the skills the next agent should load.
- Point to a spec, plan, issue, commit or diff by path or URL instead of repeating what it says.
- Leave out finished work, passing tests and timings: the commits and pull requests already tell it.
- Leave out secrets and personal data, such as API keys and passwords.

## When the file already exists

1. Write the whole new document to a new file beside the old one, before you open the old one.
   Write it from the conversation and the state of the repository:
   a draft made from the old file copies its structure and its mistakes.
2. Read the old file once, and add each fact that is still true and still open to the new one.
3. Move the new file over the old one.
