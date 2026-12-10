# Mission Specification: Export saved views

## 4. User Scenarios and Testing

### 4.1 Scenario A — Export the selected view

Given a saved view, when the user requests an export, then the file contains the selected view.

## 5. Functional Requirements

ID | Requirement | Status
--- | --- | ---
FR-001 | Export the selected view as a file. | Required

## 6. Non-Functional Requirements

| ID | Requirement | Threshold | Status |
| --- | --- | --- | --- |
| NFR-001 | Keep the interface responsive. | Export runs in the background. | Required |

## 7. Constraints

| ID | Constraint | Status |
| --- | --- | --- |
| C-001 | Preserve the saved view after export. | Locked |
