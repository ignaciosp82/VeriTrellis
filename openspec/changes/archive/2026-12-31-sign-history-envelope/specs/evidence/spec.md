## ADDED Requirements

### Requirement: EVD-042 Authenticate history manifests

A signed history envelope SHALL bind its version, project, source and snapshot commits, run, attempt, CI origin, signer, scope, configuration, mappings, context, results and artifact digests.

#### Scenario: EVD-042-01 Authenticate the complete manifest

- **WHEN** a signed envelope differs from the independently expected manifest or uses an unknown signer or unsupported version
- **THEN** reject it before activation

#### Scenario: EVD-042-02 Preserve evidence bundles

- **WHEN** a version one evidence ZIP is previewed or imported
- **THEN** retain bundle interoperability and reject unknown signers without echoing their supplied key
