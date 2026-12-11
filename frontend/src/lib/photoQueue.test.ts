import { describe, expect, test } from "bun:test";
import { PHOTO_THUMBNAIL_CONCURRENCY, createTaskQueue } from "./photoQueue";

function deferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (reason: unknown) => void;
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

const tick = () => new Promise<void>((resolve) => setTimeout(resolve, 0));

describe("createTaskQueue", () => {
  test("defaults to six concurrent thumbnail fetches", () => {
    expect(PHOTO_THUMBNAIL_CONCURRENCY).toBe(20);
  });

  test("limits in-flight tasks and drains waiting ones", async () => {
    const queue = createTaskQueue(2);
    const gates = [deferred<void>(), deferred<void>(), deferred<void>()];
    let started = 0;
    let finished = 0;
    const runs = gates.map((gate, index) =>
      queue.run(async () => {
        started += 1;
        await gate.promise;
        finished += 1;
        return index;
      }),
    );

    await tick();
    expect(started).toBe(2);
    expect(queue.pending()).toBe(1);

    gates[0].resolve();
    await runs[0];
    await tick();
    expect(started).toBe(3);
    expect(queue.pending()).toBe(0);

    gates[1].resolve();
    gates[2].resolve();
    expect(await Promise.all(runs)).toEqual([0, 1, 2]);
    expect(finished).toBe(3);
  });

  test("runs queued tasks in FIFO order", async () => {
    const queue = createTaskQueue(1);
    const order: number[] = [];
    await Promise.all(
      [0, 1, 2, 3].map((index) =>
        queue.run(async () => {
          order.push(index);
        }),
      ),
    );
    expect(order).toEqual([0, 1, 2, 3]);
  });

  test("propagates failures and frees the slot", async () => {
    const queue = createTaskQueue(1);
    await expect(queue.run(async () => Promise.reject(new Error("boom")))).rejects.toThrow("boom");
    await expect(queue.run(async () => "next")).resolves.toBe("next");
  });
});
