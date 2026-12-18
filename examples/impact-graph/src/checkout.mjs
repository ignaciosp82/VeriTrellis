import { total } from "./cart.mjs";

export const checkoutAllowed = (amount) => amount > 0;
export const receipt = (items) => `Total: ${total(items)}`;
