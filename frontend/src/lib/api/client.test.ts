import { afterEach, describe, expect, test } from "bun:test";

import { createSheep, setAccessToken } from "./client";

const originalFetch = globalThis.fetch;

afterEach(() => {
  globalThis.fetch = originalFetch;
  setAccessToken(null);
});

function okResponse(): Response {
  return new Response(JSON.stringify({ id: "11111111-1111-1111-1111-111111111111" }), {
    status: 201,
    headers: { "Content-Type": "application/json" },
  });
}

describe("write idempotency", () => {
  test("a lost response reuses the same key when the payload is identical", async () => {
    let calls = 0;
    const keys: string[] = [];
    globalThis.fetch = (async (_url: string, init?: RequestInit) => {
      calls += 1;
      keys.push(new Headers(init?.headers).get("Idempotency-Key") ?? "");
      if (calls === 1) throw new TypeError("network lost after the server committed");
      return okResponse();
    }) as typeof fetch;

    await expect(createSheep({ sex: "female", name: "重试母羊" })).rejects.toThrow();
    await createSheep({ sex: "female", name: "重试母羊" });

    expect(keys).toHaveLength(2);
    expect(keys[0]).not.toBe("");
    expect(keys[1]).toBe(keys[0]);
  });

  test("a changed payload gets a different key", async () => {
    let calls = 0;
    const keys: string[] = [];
    globalThis.fetch = (async (_url: string, init?: RequestInit) => {
      calls += 1;
      keys.push(new Headers(init?.headers).get("Idempotency-Key") ?? "");
      if (calls === 1) throw new TypeError("network lost");
      return okResponse();
    }) as typeof fetch;

    await expect(createSheep({ sex: "female", name: "第一只" })).rejects.toThrow();
    await createSheep({ sex: "male", name: "第二只" });

    expect(keys[0]).not.toBe("");
    expect(keys[1]).not.toBe("");
    expect(keys[1]).not.toBe(keys[0]);
  });
});
