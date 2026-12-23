---
name: prowler
description: Fetch web pages that WebFetch cannot read, such as bot-blocked or JS-rendered ones, and answer questions about them.
argument-hint: "<url> [url2...] [question]"
---

# Prowler Skill

Use this skill only when `WebFetch` fails or returns unusable content.
It opens the page in a headless browser and saves the text as markdown.

1. Resolve the script's path before you start a subagent, which does not have `${CLAUDE_SKILL_DIR}`:
   `RUN_SH="$(cd "${CLAUDE_SKILL_DIR}/../../scripts" && pwd)/run.sh"`
2. Load `prowler:distill-subagent`, and decide by its rules who does steps 3 to 5: you or a subagent.
3. Fetch every URL in one call: `path=$(bash "$RUN_SH" <url1> [url2...])`.
   When the exit code is not zero, report what stderr says and stop.
4. Read `$path` and answer the question, or write a summary of 3 to 5 sentences when there is none.
   When the page does not hold the answer, say so.
5. Delete the file: `bash -c 'rm -f "<path>"'`.
