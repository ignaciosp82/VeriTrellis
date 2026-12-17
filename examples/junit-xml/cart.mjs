export function total(prices) {
  return prices.reduce((sum, price) => sum + price, 0);
}

export function applyCoupon(amount, percent) {
  return amount - (amount * percent) / 100;
}
