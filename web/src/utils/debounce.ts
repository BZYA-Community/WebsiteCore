/** Runs `fn` once calls have stopped for `wait` milliseconds. */
// eslint-disable-next-line @typescript-eslint/no-explicit-any -- arguments keep the caller's own types
export function debounce<F extends (...args: any[]) => unknown>(fn: F, wait: number) {
  let timer: ReturnType<typeof setTimeout> | undefined;
  let waiting: Parameters<F> | undefined;
  const fire = () => {
    clearTimeout(timer);
    const args = waiting;
    waiting = undefined;
    if (args) void fn(...args);
  };
  const run = (...args: Parameters<F>) => {
    waiting = args;
    clearTimeout(timer);
    timer = setTimeout(fire, wait);
  };
  run.cancel = () => { clearTimeout(timer); waiting = undefined; };
  /** Do the pending call now, if there is one. */
  run.flush = fire;
  return run;
}
