# Evidence portability

Verify once and reuse the evidence in another CI job or on another machine. The
first job runs the approved checks and exports a signed bundle. A second job on
the same commit imports the bundle into a fresh database and evaluates the
quality gate without running the tests again.

## One-time setup

1. Create a key pair outside the repository:

   ```sh
   vt evidence keygen --output ci.key
   ```

2. Store the content of `ci.key` as the CI secret `VT_EVIDENCE_SIGNING_KEY`
   and delete the file.
3. Add the printed public key and a project identity to `veritrellis.toml`,
   then commit it. `vt init` already writes `id` for new projects.

   ```toml
   [project]
   name = "discount"
   root = "."
   id = "6f1c2a4e-8b3d-4c7a-9e21-5d0f3b8a7c64"

   [evidence.trust]
   match = "strict"

   [evidence.trust.keys]
   ci = "ed25519:<public key from vt evidence keygen>"
   ```

Use `match = "portable"` if evidence from Linux CI should also count on Windows
or macOS workstations. See [evidence portability](../../docs/configuration.md#evidence-portability).

## GitHub Actions

Install `vt` in each job as in the [JavaScript CI example](../downstream-js/)
and keep both jobs on the same runner image when `match = "strict"`.

```yaml
jobs:
  verify:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      # Install vt and the test toolchain here.
      - run: |
          vt init
          vt requirements import --apply
          vt verify --all --dry-run --format json > plan.json
          vt verify --all --approve "$(jq -r .approval plan.json)"
          vt evidence export --output evidence.zip
        env:
          VT_EVIDENCE_SIGNING_KEY: ${{ secrets.VT_EVIDENCE_SIGNING_KEY }}
      - uses: actions/upload-artifact@v4
        with:
          name: vt-evidence
          path: evidence.zip

  gate:
    needs: verify
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      # Install vt and the same test toolchain here.
      - uses: actions/download-artifact@v4
        with:
          name: vt-evidence
      - run: |
          vt init
          vt requirements import --apply
          vt evidence import evidence.zip
          vt gate --policy release.toml
```

The import job never needs the signing key. A bundle from a fork, another
project or an unlisted key is rejected before anything is written.

## Developer machines

Download the `vt-evidence` artifact, check out the same commit and run
`vt evidence import evidence.zip`. `vt history <requirement>` marks each record
as `imported from ci@<bundle>`. Under `strict` the records stay historical on a
machine with another platform or test executable.
