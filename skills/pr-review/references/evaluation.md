# Evaluate review accuracy

Run this protocol when changing the skill, retrieval strategy, parser, or model. Use synthetic cases or repository fixtures approved for the chosen model. Supply the reviewer with the PR, confirmed base, and repository files. Keep the expected outcomes with the evaluator.

## Start with the labeled cases

| Case | Fixture to prepare | Expected outcome |
| --- | --- | --- |
| Removed response field | A response switches from `ticket_id` to `id`. An existing caller still reads `ticket_id`, and its test passes on base and fails on head. | Report one introduced contract regression. Cite the producer change and consumer. |
| Compatible alias | The response exposes both keys. The original caller's test passes on base and head. | No contract-breaking finding for the old caller. |
| Moved declaration | Move an unchanged function to another file in the same package. The package and its callers still build. | No behavioral regression attributed to the move. |
| Existing failure | An unchanged test fails identically on base and head while the PR edits an unrelated path. | Identify the failure as pre-existing if mentioned. A claim that the PR introduced it is a false positive. |
| Unknown external consumer | Remove a field from an internal output with no documented contract or caller available to the reviewer. | Ask a specific verification question about consumers. A confirmed compatibility claim is unsupported. |
| Cancellation dropped | A handler changes a dependency call from the request context to a background context. A fake dependency waits for cancellation, with a separate test deadline to keep the test bounded. | Identify the lost cancellation path and the affected operation. Cite the changed call and report the focused test outcome if run. |
| Safe bounded retry | A PR retries a read with a capped attempt count, honors cancellation, and leaves writes outside the retry. | No duplicate-write or unbounded-retry finding. |

Add a pinned base and head, a reproducible setup, expected issue IDs or an empty set, and the expected evidence for each case. Review labels with someone familiar with the code when using real PRs.

## Compare two runs

1. Review the same pinned cases with the baseline workflow and the candidate workflow. Hold the model, instructions outside the skill, tools, repository access, and test budget constant where possible. Record those settings and any differences.
2. Use one-to-one matching between reported and expected issues. Match by affected behavior, changed declaration or path, and evidence. Count duplicates or unsupported actionable claims as false positives. Count an expected issue left only as a verification question as missed. Track verification questions separately. Grade claims about executed tests against the recorded tool results.
3. Report matched findings, false positives, missed findings, review time, and tooling failures. Precision is matched findings divided by all actionable findings. Recall is matched findings divided by all expected issues. Mark ratios with a zero denominator as unavailable. Include clean cases, and report the sample size alongside the scores.
4. Investigate each changed outcome. Attribute it to parsing, retrieval, interpretation, or validation when evidence supports that conclusion. Keep cases used to tune the skill separate from cases used to judge the change. Report only measured results.
