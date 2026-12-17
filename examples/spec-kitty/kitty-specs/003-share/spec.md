# Mission Specification: Share a saved view

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Share a view with a teammate (Priority: P1)

A reader sends a link that opens the same saved view for a teammate.

**Acceptance Scenarios**:

1. **Given** a saved view, **When** the reader copies its link, **Then** the link opens the same view.
2. **Given** a shared link, **When** the view was deleted, **Then** the teammate sees a clear message.

---

### Edge Cases

- A link to a private view asks the teammate to sign in.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status |
| --- | --- | --- | --- | --- |
| FR-001 | Copy a view link | As a reader, I want to copy a link to a saved view so that a teammate can open it. | High | Open |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
| --- | --- | --- | --- | --- | --- |
| NFR-001 | Fast link | A shared link opens the view within one second. | Performance | Medium | Open |

### Constraints

| ID | Constraint | Status |
| --- | --- | --- |
| C-001 | Links never embed the view contents. | Locked |

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Every copied link opens the same view in automated tests.

### Adoption Outcomes

- **SC-002**: Readers share a view without leaving the page.
