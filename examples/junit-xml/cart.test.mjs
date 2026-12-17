import assert from 'node:assert/strict';
import test from 'node:test';
import { applyCoupon, total } from './cart.mjs';

// Top-level tests keep classname="test" in Node's JUnit reporter. Newer Node
// releases use the suite name as classname for tests inside describe().
test('adds item prices', () => {
  assert.equal(total([20, 30]), 50);
});

test('applies a percentage coupon', () => {
  assert.equal(applyCoupon(50, 10), 45);
});
