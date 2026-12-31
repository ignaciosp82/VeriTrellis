## Why
A result signature alone leaves the run identity, CI origin and scope ambiguous (#161). Bundle rejection can also echo untrusted signer text.
## What Changes
Define an internal signed history envelope and reject invalid signer diagnostics without disclosing input.
## Impact
Existing evidence ZIP bytes and trust policies remain independent. Keyless signing and re-export (#58) stay separate.
