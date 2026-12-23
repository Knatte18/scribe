---
name: distill-subagent
description: When to let a cheap subagent read long web pages or repository files and return only the answer. Loaded by the prowler and github-repo-explorer skills.
---

# Distill Subagent Skill

- Read the content yourself when you are a subagent started for this reading alone, or when the content is short.
- Otherwise send a subagent (`model: haiku`) to read it, so that the raw text stays out of your context.
- Give one subagent every source for a set of related questions.
  Send several, all in one message, only when each answer must rest on its own sources alone.
- Tell the subagent to return only its answer, never the raw text.
- Give the user the answer, never the raw text.
