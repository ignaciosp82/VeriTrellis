## ADDED Requirements

### Requirement: EVD-040 Separate shared history permissions

Shared providers SHALL enforce explicit project roles, default agents to read-only access and never infer signing or official verification authority from storage grants.

#### Scenario: EVD-040-01 Independent grants

- **WHEN** a principal requests an operation outside its roles or project
- **THEN** deny it even for an administrator or an agent without explicit write approval

#### Scenario: EVD-040-02 Publication authorization

- **WHEN** a shared snapshot contains automated facts and manual decisions
- **THEN** require Publisher and Reviewer at commit or publish nothing

#### Scenario: EVD-040-03 Unsupported guarantees

- **WHEN** transport or required provider authorization is unavailable
- **THEN** reject the operation before accessing stored facts
