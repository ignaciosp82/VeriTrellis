import { round } from "./money.mjs";

export const formatAmount = (amount) => `${round(amount)} EUR`;
