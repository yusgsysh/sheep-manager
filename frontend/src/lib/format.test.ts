import { describe, expect, test } from "bun:test";

import { addDays, daysBetween, dueLabel, formatDate, gramsToJin, jinToGrams, weekdayLabel } from "./format";

describe("calendar date helpers", () => {
  test("addDays crosses leap days and year boundaries", () => {
    expect(addDays("2024-02-28", 1)).toBe("2024-02-29");
    expect(addDays("2024-02-29", 1)).toBe("2024-03-01");
    expect(addDays("2026-12-31", 1)).toBe("2027-01-01");
    expect(addDays("2026-01-01", -1)).toBe("2025-12-31");
  });

  test("daysBetween uses calendar days", () => {
    expect(daysBetween("2026-12-01", "2027-04-27")).toBe(147);
    expect(daysBetween("2027-04-27", "2026-12-01")).toBe(-147);
    expect(daysBetween("2024-02-28", "2024-03-01")).toBe(2);
  });

  test("labels are stable and not colour-dependent", () => {
    expect(dueLabel(-2)).toBe("已逾期 2 天");
    expect(dueLabel(0)).toBe("今天预产");
    expect(dueLabel(3)).toBe("还有 3 天");
    expect(formatDate("2026-12-12T10:00:00Z")).toBe("2026-12-12");
    expect(formatDate(null)).toBe("—");
    expect(weekdayLabel("2026-12-12")).toBe("周六");
  });
});

describe("weight unit conversion", () => {
  test("converts between jin input and stored grams", () => {
    expect(jinToGrams("120.5")).toBe(60250);
    expect(jinToGrams("2")).toBe(1000);
    expect(jinToGrams("")).toBeNull();
    expect(gramsToJin(60250)).toBe("120.5");
    expect(gramsToJin(500)).toBe("1");
    expect(gramsToJin(null)).toBe("");
  });
});
