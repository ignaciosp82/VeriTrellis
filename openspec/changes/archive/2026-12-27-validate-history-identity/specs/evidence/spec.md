## MODIFIED Requirements

### Requirement: EVD-012 Preserve history relationships

The internal history model SHALL preserve project-scoped identities, original scope, selection, process observations, evidence and reviews independently of later scope membership.

#### Scenario: EVD-012-01 Restore a partial run

- **WHEN** a partial run with two selected cases and one observation is round-tripped
- **THEN** only the observed case has a result and its original evidence links survive

#### Scenario: EVD-012-02 Retain a retired criterion

- **WHEN** a later import omits a criterion and the history is restored
- **THEN** earlier evidence and reviews still refer to the original criterion version without restoring current membership

#### Scenario: EVD-012-03 Reject inconsistent links

- **WHEN** a restored graph references missing facts or attributes an observation outside its selected scope
- **THEN** validation fails without synthesizing records

#### Scenario: EVD-012-04 Reject ambiguous membership and selection

- **WHEN** a scope contains competing versions of a logical criterion or a run repeats an identical selection tuple
- **THEN** validation rejects the graph while allowing distinct criteria to select the same case
