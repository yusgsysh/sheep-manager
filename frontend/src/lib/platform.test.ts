import { afterEach, describe, expect, test } from "bun:test";

import { isAndroidShell } from "./platform";

const originalWindow = Object.getOwnPropertyDescriptor(globalThis, "window");

function setWindow(value: unknown) {
  Object.defineProperty(globalThis, "window", { value, configurable: true, writable: true });
}

afterEach(() => {
  if (originalWindow) {
    Object.defineProperty(globalThis, "window", originalWindow);
  } else {
    delete (globalThis as { window?: unknown }).window;
  }
});

describe("isAndroidShell", () => {
  test("detects the injected AndroidAPI bridge", () => {
    setWindow({ AndroidAPI: {} });
    expect(isAndroidShell()).toBe(true);
  });

  test("detects a Capacitor native platform", () => {
    setWindow({ Capacitor: { isNativePlatform: () => true } });
    expect(isAndroidShell()).toBe(true);
  });

  test("stays false in a normal browser", () => {
    setWindow({});
    expect(isAndroidShell()).toBe(false);
  });
});
