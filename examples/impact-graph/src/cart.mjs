import { round } from "./money.mjs";
import { checkoutAllowed } from "./checkout.mjs";

export const total = (items) => round(items.reduce((sum, item) => sum + item.price, 0));
export const canCheckout = (items) => checkoutAllowed(total(items));
