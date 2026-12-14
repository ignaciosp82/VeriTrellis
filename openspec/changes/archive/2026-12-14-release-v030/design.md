## Decisions

- Build the candidate and stable tags from the same commit, already checked by project CI. Use the existing six-target release workflow and checksum manifest.
- Mirror the original Linux x64 package and manifest into the private pilot so its Actions token needs only repository-local read access. Update the pilot branch chain without rewriting its history.
- Require the candidate regression job to record a passing baseline and failed proposed revision. Require the candidate recovery job to record a failed baseline and passing proposed revision. Both must publish the evolution summary and evidence artifacts.
