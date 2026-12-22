# discounts Specification

## Purpose

Apply discounts to a price.

## Requirements

### Requirement: DSC-001 Apply a discount

The shop SHALL subtract a nonnegative discount from the price.

#### Scenario: DSC-001-01 Detect changes to the discount rule

- **GIVEN** the discount function and its unit tests
- **WHEN** a mutation testing tool changes the function
- **THEN** the unit tests detect at least 80% of the scored mutants
