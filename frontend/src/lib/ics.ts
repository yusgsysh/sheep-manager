import { addDays } from "./format";

export interface BreedingCalendarEvent {
  id: string;
  sheepCode: string;
  sheepName?: string | null;
  dueDate: string;
  matingDate: string;
  gestationDays: number;
  url?: string;
}

/** Escape text per RFC 5545 so commas and semicolons stay part of the value. */
function escapeText(value: string): string {
  return value
    .replace(/\\/g, "\\\\")
    .replace(/;/g, "\\;")
    .replace(/,/g, "\\,")
    .replace(/\r?\n/g, "\\n");
}

function dateValue(value: string): string {
  return value.replaceAll("-", "");
}

function utcStamp(date: Date): string {
  return date.toISOString().replace(/[-:]/g, "").replace(/\.\d{3}Z$/, "Z");
}

/** RFC 5545 folds content lines at 75 octets; continuation starts with a space. */
function foldLine(line: string): string {
  const encoder = new TextEncoder();
  if (encoder.encode(line).length <= 75) return line;
  let folded = "";
  let current = "";
  let currentBytes = 0;
  for (const char of line) {
    const charBytes = encoder.encode(char).length;
    const limit = folded ? 74 : 75;
    if (currentBytes + charBytes > limit) {
      folded += `${current}\r\n `;
      current = "";
      currentBytes = 0;
    }
    current += char;
    currentBytes += charBytes;
  }
  return folded + current;
}

export function buildBreedingIcs(event: BreedingCalendarEvent, now = new Date()): string {
  const summary = `预产 · ${event.sheepCode}${event.sheepName ? ` ${event.sheepName}` : ""}`;
  const details = [
    `配种日期：${event.matingDate}`,
    `妊娠天数：${event.gestationDays} 天`,
    event.url ? `记录：${event.url}` : "",
  ]
    .filter(Boolean)
    .join("\n");

  const lines = [
    "BEGIN:VCALENDAR",
    "VERSION:2.0",
    "PRODID:-//Sheep Manager//Breeding Calendar//ZH",
    "CALSCALE:GREGORIAN",
    "METHOD:PUBLISH",
    "BEGIN:VEVENT",
    `UID:breeding-${event.id}@sheep-manager`,
    `DTSTAMP:${utcStamp(now)}`,
    `DTSTART;VALUE=DATE:${dateValue(event.dueDate)}`,
    `DTEND;VALUE=DATE:${dateValue(addDays(event.dueDate, 1))}`,
    `SUMMARY:${escapeText(summary)}`,
    `DESCRIPTION:${escapeText(details)}`,
    event.url ? `URL:${event.url}` : "",
    "TRANSP:TRANSPARENT",
    "END:VEVENT",
    "END:VCALENDAR",
  ].filter(Boolean);

  return `${lines.map(foldLine).join("\r\n")}\r\n`;
}

/**
 * Hands the calendar file to the browser. iOS Safari recognises the
 * `text/calendar` type and offers to add the event; other platforms download
 * the file and open it with the default calendar app.
 */
export function downloadIcs(filename: string, content: string): void {
  const blob = new Blob([content], { type: "text/calendar" });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  link.rel = "noopener";
  document.body.appendChild(link);
  link.click();
  link.remove();
  window.setTimeout(() => URL.revokeObjectURL(url), 10_000);
}
