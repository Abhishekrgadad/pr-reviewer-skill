# PR Reviewer Skill

An AI coding assistant can use this skill to review a GitHub or Bitbucket pull request or a local Git branch. It compares the change with a branch you confirm, reads the relevant merged code, and writes an evidence-backed review in chat. A local review uses the assistant's existing Git and terminal access. There is no separate service or API key to configure.

## Install in Any Tool

Clone this repository or download it from GitHub. From the root of the repository you want to review, copy the entire skill folder:

```sh
mkdir -p .agents/skills
cp -R /path/to/pr-reviewer-skill/skills/pr-review .agents/skills/
```

Open Codex in the target repository and enter:

> $pr-review Review my current branch. Ask me which branch to compare against. Show the findings in chat.

You can also provide a PR URL and the comparison branch:

> $pr-review Review https://github.com/OWNER/REPO/pull/123 against main. Show the findings in chat.

For use across repositories, copy the folder into `~/.agents/skills/`. For another assistant, open or attach the [skill folder](skills/pr-review/) and ask it to follow [SKILL.md](skills/pr-review/SKILL.md). Git history, focused test execution, and remote PR access depend on the assistant's available tools and permissions.

## What a review covers

- **Structure and repository context.** Maps changes to declarations using available syntax or symbol tools and follows callers, tests, and related implementations on the pinned revisions.
- **Backward compatibility.** Checks whether changes to public interfaces, response fields, errors, or events affect existing consumers.
- **Production reliability.** Traces relevant failure paths, including cancellation, retries, cleanup, and partial writes.
- **Evidence and verification.** Labels claims as **Test confirmed**, **Supported by code**, or **Needs verification**. Runs focused checks in isolation when the environment permits and reports the commands and outcomes.
- **Comment approval.** Shows the proposed text and target in chat and waits for explicit approval before posting. A live write requires the assistant to have provider access.

## Included files

| File | Purpose |
| --- | --- |
| [SKILL.md](skills/pr-review/SKILL.md) | The workflow and review rules used by the assistant. |
| [Go AST helper](skills/pr-review/scripts/go-ast.go) | Optional Go standard-library tool that maps pinned source to declaration names and line ranges. |
| [Benchmark guide](skills/pr-review/references/evaluation.md) | Labeled cases and a protocol for measuring correct findings, false positives, missed issues, and review time. |

The skill currently retrieves context with Git and language tools. The benchmark guide defines how to measure model accuracy.
