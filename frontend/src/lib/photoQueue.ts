// Thumbnail requests are authenticated fetches (not plain <img> sources), so
// every avatar on the dashboard, sheep list and history grids would otherwise
// hit the network at the same time. This queue keeps at most a small number of
// thumbnail fetches in flight and runs the rest in FIFO order, mirroring the
// reader's concurrency-limited thumbnail loader.

export const PHOTO_THUMBNAIL_CONCURRENCY = 20;

type Task<T> = () => Promise<T>;

export interface TaskQueue {
  run<T>(task: Task<T>): Promise<T>;
  /** Number of tasks waiting for a slot. */
  pending(): number;
}

export function createTaskQueue(concurrency = PHOTO_THUMBNAIL_CONCURRENCY): TaskQueue {
  if (!Number.isInteger(concurrency) || concurrency < 1) {
    throw new Error("thumbnail concurrency must be a positive integer");
  }
  let active = 0;
  const waiting: Array<() => void> = [];

  const pump = () => {
    while (active < concurrency && waiting.length > 0) {
      const start = waiting.shift()!;
      active += 1;
      start();
    }
  };

  return {
    run<T>(task: Task<T>): Promise<T> {
      return new Promise<T>((resolve, reject) => {
        waiting.push(() => {
          task()
            .then(resolve, reject)
            .finally(() => {
              active -= 1;
              pump();
            });
        });
        pump();
      });
    },
    pending(): number {
      return waiting.length;
    },
  };
}

export const photoThumbnailQueue = createTaskQueue();
