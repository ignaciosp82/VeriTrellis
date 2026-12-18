## Decisions

- Tag `v0.5.0-rc.1` and `v0.5.0` on the same commit (54aff44, the merge of PR #72), already checked by project CI. The pre-release review of main found one bug, fixed in PR #72 before the candidate.
- The release workflow needed three attempts because macOS arm64 jobs were not assigned a hosted runner; only the cancelled job was re-run, so all binaries come from the tagged commit.
- The pilot downloads the official archives from `ignaciosp82/VeriTrellis` with the built-in Actions token. Its branches only change `VT_VERSION`, because `verify.yml` and `ci_verify.py` match the template.
- Repeat every receipt job with the new templates: the three-platform push matrix and the Linux failure, the candidate and stable pull requests, and the GitLab merge requests on a disposable GitLab CE instance.
- Update the pilot branch chain with new commits and merges, never rewriting its history.
