# Cart

## Purpose

Keep cart totals correct for every item and coupon.

## Requirements

### Requirement: CART-001 Compute cart totals

The cart SHALL add item prices and apply percentage coupons.

#### Scenario: CART-001-01 Add item prices

- **GIVEN** items priced 20 and 30
- **WHEN** the total is computed
- **THEN** the total is 50

#### Scenario: CART-001-02 Apply a percentage coupon

- **GIVEN** a total of 50 and a 10% coupon
- **WHEN** the coupon is applied
- **THEN** the total is 45
