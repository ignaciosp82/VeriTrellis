import { round } from "./money.mjs";

export function applyDiscount(price, percent) {
  if (percent < 0) throw new RangeError("discount must not be negative");
  return round(price * (1 - percent / 100));
}
