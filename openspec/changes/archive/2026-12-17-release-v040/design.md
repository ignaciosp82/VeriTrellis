## Decisions

- Tag `v0.4.0-rc.1` and `v0.4.0` on the same commit (22e8faa), already checked by project CI. A later main commit that only changed `ROADMAP.md` waits for the next release, so the stable binaries are the ones the pilot validated.
- The pilot is public, so it downloads the official archives and checksum manifest from `ignaciosp82/VeriTrellis` with the built-in Actions token, as the template does, instead of mirroring them.
- Copy `verify.yml` and `ci_verify.py` from `examples/downstream-js` into the pilot before repeating the jobs, so the receipts describe the reviewed template. The evolution branches keep pushes disabled so only pull request runs count there.
- Repeat every receipt job with the new templates: the three-platform push matrix and the Linux failure, the candidate and stable pull requests, and the GitLab merge requests on a disposable GitLab CE instance.
- Update the pilot branch chain with new commits and merges, never rewriting its history.
