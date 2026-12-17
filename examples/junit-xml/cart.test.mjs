import assert from 'node:assert/strict';
import { describe, test } from 'node:test';
import { applyCoupon, total } from './cart.mjs';

describe('cart', () => {
  test('adds item prices', () => {
    assert.equal(total([20, 30]), 50);
  });

  test('applies a percentage coupon', () => {
    assert.equal(applyCoupon(50, 10), 45);
  });
});
