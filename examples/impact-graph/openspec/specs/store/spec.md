# Store

## Purpose

Price items consistently across discounts, carts, checkout and the catalog.

## Requirements

### Requirement: STO-001 Round discounted prices

Discounted prices SHALL be rounded to cents.

#### Scenario: STO-001-01 Round a discounted price

- **GIVEN** a price of 9.99 and a 10% discount
- **WHEN** the discount is applied
- **THEN** the price is 8.99

### Requirement: STO-002 Total the cart

The cart total SHALL be rounded to cents.

#### Scenario: STO-002-01 Round the cart total

- **GIVEN** items priced 0.1 and 0.2
- **WHEN** the cart is totalled
- **THEN** the total is 0.3

### Requirement: STO-003 Print the receipt

The receipt SHALL show the cart total.

#### Scenario: STO-003-01 Show the total on the receipt

- **GIVEN** one item priced 2
- **WHEN** the receipt is printed
- **THEN** it reads "Total: 2"

### Requirement: STO-004 List the catalog

The catalog SHALL list each product with its price.

#### Scenario: STO-004-01 List a product price

- **GIVEN** the default catalog
- **WHEN** it is listed
- **THEN** tea costs 3.5
