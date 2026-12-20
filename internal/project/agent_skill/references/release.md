# Gates, badges, reports and evidence in CI

Read this when you set up CI or a release, publish results, or move evidence between machines. None of these commands runs tests: they read the evidence recorded by `vt verify` or imported from a bundle. Run them in a clean checkout and write their output outside it.

## Quality gate

Commit a policy and evaluate it after verification.

```toml
[quality_gates]
minimum_verified_percentage = 100
maximum_regressions = 0
```

`vt gate --policy release.toml --base <revision> --format json` exits 0 when every rule passes or is waived, 1 on a confirmed unwaived violation, 2 when evidence or the comparison base is missing, and 3 on a command error. `maximum_regressions` needs an explicit `--base` recorded in the same database. Save the JSON and block promotion on any nonzero exit.

Each rule allows one exception with an owner, a reason and an expiry:

```toml
[[exceptions]]
rule = "maximum_regressions"
owner = "release-team"
reason = "Known failure tracked in issue 123"
expires = 2027-01-31T00:00:00Z
```

Never add or extend an exception without the person's explicit decision.

## Release candidates

Check out the candidate and run `vt release verify --base <previous tag> --target <candidate tag> --format json` after its evidence is recorded or imported. It resolves both tags to commits, applies the policy given with `--policy` (unset rules default to 100 percent and zero regressions) and lists regressions, failures and missing evidence with links to the evidence at the candidate. It exits 0 for APPROVED, 1 for REJECTED, 2 for INCOMPLETE and 3 on a command error. Missing evidence always keeps the release INCOMPLETE. It never tags, publishes or signs: leave those steps and the approval to the person.

## Reports and badges

```sh
vt report --base HEAD^ --format html > ../publication/report.html
vt badges --base HEAD^ --policy release.toml --output ../publication/badges --report-url ../report.html
```

`vt report` also writes Markdown (default) and JSON. `--pilots <file>` adds pilot results to the HTML report. `vt badges --format svg|json|all` writes SVG files, Shields endpoint JSON and a README with the links. `--output` must be a new directory.

## Signed evidence bundles

Move evidence from CI to other machines of the same project:

1. The person runs `vt evidence keygen --output ci.key` outside the repository, stores the file content as a CI secret such as `VT_EVIDENCE_SIGNING_KEY` and deletes the local copy. Never read, print or commit that file.
2. Commit the printed public key under `[evidence.trust.keys]`, and a stable `project.id` under `[project]`. `[evidence.trust].match` is `strict` by default; `portable` lets CI evidence from another platform count.
3. In CI, after verification: `vt evidence export --output evidence.zip`. `--revision` selects another commit and `--key-env` another variable name.
4. Elsewhere, on the same commit after `vt requirements import --apply`: `vt evidence import --dry-run evidence.zip`, then `vt evidence import evidence.zip`.

```sh
# Job 1: verify and export.
vt verify --all --dry-run --format json > plan.json
vt verify --all --approve "$(jq -r .approval plan.json)"
vt evidence export --output evidence.zip

# Job 2: same commit, fresh checkout.
vt init
vt requirements import --apply
vt evidence import evidence.zip
vt gate --policy release.toml
```

In CI the approval digest comes from the plan of a reviewed, committed configuration. Outside CI, approval still needs the person.
