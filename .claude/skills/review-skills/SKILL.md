---
name: review-skills
description: Go through this repository's skills with the user — find sloppy wording, contradictions, repetition and padding, settle them one question at a time, and rewrite. Use when the user asks to review, tighten or align the skills, or to change several of them at once.
---

# Review Skills

The user decides what the rules mean. You find the problems, ask, and write.
Change no file under `plugins/` before the user has approved the new text.
`CLAUDE.md` says how a skill is written and where a rule stands.

## Prepare

1. Make `.scratch/skill-review/` with `decisions.md`, `reports/` and `drafts/`.
   When it already exists, read `decisions.md` and go on from there.
2. Start four subagents at once, each to read every skill for one thing and write one report:
   - wording: rules that are vague or can be read in two ways;
   - contradictions: rules that cannot both be followed, within a skill or between two;
   - duplication: rules that stand in more than one place, and which skill should own each;
   - cuts: text that does not change what an agent does.

   Each finding quotes the rule with file and line, says what goes wrong, and proposes a text.
   The subagents change no skill.

## Decide

1. Turn the reports into questions, and leave out pure rewording.
   Tell the user how many there are.
2. Ask one question at a time, contradictions first.
   Quote the rules, show an example of what goes wrong, and give numbered options with the recommended one first.
3. Write each answer in `decisions.md` at once, with the user's reason.
   Later questions follow the decisions already made.

## Rewrite

1. Write the new texts as drafts, one file per skill.
   Start with one short skill, and let the user approve its tone before you write the rest.
2. Go on in groups: the common skills, then the languages, then the others.
   For each group, list only the rules that change meaning, and wait for approval.
3. Check that no draft contradicts `decisions.md` or another draft.

## Land

1. Move the approved texts into `plugins/`, and update `INDEX.md` and `README.md`.
2. When a skill gets a new name or goes away, first agree with those who load it by name.
3. Rewrite the files in `examples/` with the new skills, and run their tests.
   Show the user the diff: it is the effect of the change.
4. Deploy with `update-plugins.sh`.

## Bring the rest of the repository in line

1. Read the code, scripts, tests and documentation in this repository against the new rules.
2. Propose the clean-up to the user, the code apart from the tests, and wait for approval.
