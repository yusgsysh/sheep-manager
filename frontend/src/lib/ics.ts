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

interface AndroidCalendarBridge {
  insertCalendarEvent?: (json: string, callbackId: string) => void;
}

interface AndroidIntentResult {
  callbackId?: string;
  success?: boolean;
}

function localMidnight(date: string): number {
  const [year, month, day] = date.split("-").map(Number);
  return new Date(year, month - 1, day).getTime();
}

/**
 * Opens the calendar editor. Inside an Android APK built with the HTML/JS
 * bridge, the native editor is used. Everywhere else, the .ics download is the
 * portable fallback.
 */
export function addBreedingEventToCalendar(event: BreedingCalendarEvent): void {
  const filename = `breeding-${event.sheepCode || event.id}-due.ics`;
  const download = () => downloadIcs(filename, buildBreedingIcs(event));
  const bridge = (window as Window & { AndroidAPI?: AndroidCalendarBridge }).AndroidAPI;

  if (!bridge?.insertCalendarEvent) {
    download();
    return;
  }

  const callbackId = `calendar-${event.id}-${Date.now()}`;
  const description = [
    `配种日期：${event.matingDate}`,
    `妊娠天数：${event.gestationDays} 天`,
    event.url ? `记录：${event.url}` : "",
  ]
    .filter(Boolean)
    .join("\n");

  const onResult = (result: Event) => {
    const detail = (result as CustomEvent<AndroidIntentResult>).detail;
    if (detail?.callbackId !== callbackId) return;
    window.removeEventListener("intentResult", onResult);
    if (!detail.success) download();
  };
  window.addEventListener("intentResult", onResult);

  try {
    bridge.insertCalendarEvent(
      JSON.stringify({
        title: `预产 · ${event.sheepCode}${event.sheepName ? ` ${event.sheepName}` : ""}`,
        description,
        location: "",
        start: localMidnight(event.dueDate),
        end: localMidnight(addDays(event.dueDate, 1)),
        allDay: true,
      }),
      callbackId,
    );
  } catch {
    window.removeEventListener("intentResult", onResult);
    download();
  }
  window.setTimeout(() => window.removeEventListener("intentResult", onResult), 30_000);
}
