import assert from "node:assert/strict";
import test from "node:test";
import { applyDiscount } from "./src/discount.mjs";
import { total } from "./src/cart.mjs";
import { receipt } from "./src/checkout.mjs";
import { products } from "./src/catalog.mjs";

test("discount rounds to cents", () => assert.equal(applyDiscount(9.99, 10), 8.99));
test("cart total rounds to cents", () => assert.equal(total([{ price: 0.1 }, { price: 0.2 }]), 0.3));
test("receipt shows the total", () => assert.equal(receipt([{ price: 2 }]), "Total: 2"));
test("catalog lists prices", () => assert.equal(products[0].price, 3.5));
