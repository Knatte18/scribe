---
name: prowler
description: Fetch web pages that WebFetch cannot read, such as bot-blocked or JS-rendered ones, and answer questions about them.
argument-hint: "<url> [url2...] [question]"
---

# Prowler Skill

Use this skill only when `WebFetch` fails or returns unusable content.

1. Print the scripts' directory before you start a subagent, which does not have `${CLAUDE_SKILL_DIR}`:
   `(cd "${CLAUDE_SKILL_DIR}/../../scripts" && pwd)`
   Write it out in place of `<scripts>` below: the shell keeps no variables between calls.
2. Load `prowler:distill-subagent`, and decide by its rules who does steps 3 to 5: you or a subagent.
3. Fetch every URL in one call: `bash "<scripts>/run.sh" "<url1>" ["<url2>"...]`.
   It prints the path of the file that holds the text.
   When the exit code is not zero, report what stderr says and stop.
4. Read that file and answer the question, or write a summary of 3 to 5 sentences when there is none.
   When the page does not hold the answer, say so.
   A page that could not be read still gives exit code zero:
   its part of the file starts with `# Error fetching` or says `Could not extract readable content`.
   Report that as a failed fetch, not as a missing answer.
5. Delete the file: `bash -c 'rm -f "<path>"'`.
