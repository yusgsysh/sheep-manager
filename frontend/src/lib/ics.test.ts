import { describe, expect, test } from "bun:test";

import { buildBreedingIcs } from "./ics";

const encoder = new TextEncoder();

describe("buildBreedingIcs", () => {
  test("writes an all-day VEVENT and escapes reserved text", () => {
    const ics = buildBreedingIcs(
      {
        id: "rec-1",
        sheepCode: "SHEEP-001",
        sheepName: "A,B;C",
        dueDate: "2027-04-27",
        matingDate: "2026-12-01",
        gestationDays: 147,
      },
      new Date("2026-12-12T00:00:00Z"),
    );

    expect(ics.startsWith("BEGIN:VCALENDAR\r\n")).toBe(true);
    expect(ics.endsWith("\r\n")).toBe(true);
    expect(ics).toContain("DTSTAMP:20261212T000000Z");
    expect(ics).toContain("DTSTART;VALUE=DATE:20270427");
    expect(ics).toContain("DTEND;VALUE=DATE:20270428");
    expect(ics).toContain("SUMMARY:预产 · SHEEP-001 A\\,B\\;C");
    expect(ics).toContain("UID:breeding-rec-1@sheep-manager");
  });

  test("folds every physical line to 75 octets or fewer", () => {
    const ics = buildBreedingIcs({
      id: "rec-2",
      sheepCode: "SHEEP-002",
      sheepName: "很长的羊只名称".repeat(12),
      dueDate: "2027-04-27",
      matingDate: "2026-12-01",
      gestationDays: 147,
    });
    const lines = ics.split("\r\n");
    for (const line of lines) {
      expect(encoder.encode(line).length).toBeLessThanOrEqual(75);
    }
  });
});
