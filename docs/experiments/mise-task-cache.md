# mise task-cache experiment: documentation-only change

This page is an intentionally documentation-only change used to observe how the
CI task cache behaves when a pull request changes no source or build inputs.

## Background

The `binaries:gate` task runs the Specs, Sources, and Binaries gates. Its declared
sources include the shared task input group, SQL files, Go module manifests, and
the relevant mise task/configuration files. Documentation files are not listed
as task sources or in the shared input group.

The baseline CI run for PR #335 completed the gate successfully but reported:

```text
WARN task binaries:gate: .../go.sum changed while the task ran; not caching
```

The related mise investigation is tracked in
[jdx/mise#16735](https://github.com/jdx/mise/issues/16735). The baseline run is
available at
[GitHub Actions job 151035098674](https://github.com/orglang/go-engine/actions/runs/151035098674/job/151035098674).

## What to observe in this experiment

This pull request adds only this Markdown file. It does not change application
code, generated files, Go module manifests, SQL, mise configuration, or task
definitions.

When reviewing the CI run, distinguish these outcomes:

- A task-cache hit or miss describes whether a matching cached artifact was
  available for that run. A miss alone does not show that this documentation
  change invalidated the task.
- A post-run `changed while the task ran; not caching` warning describes source
  mutation detected during task execution. Check which path is reported.
- The workflow configuration may prevent saving task-cache entries from pull
  requests, so the absence of a newly saved entry is not evidence that the
  documentation file became a task input.

The purpose is to collect a clean documentation-only observation, not to claim
that a cache hit is guaranteed or to change CI behavior.
