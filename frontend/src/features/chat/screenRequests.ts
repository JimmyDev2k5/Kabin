// Discard late responses even if the ACP process cannot cancel immediately.
export function suggestions(
  request: Promise<string[] | null>,
  cancel: () => void,
  finish: (values: string[]) => void,
) {
  let pending = true;
  const stop = () => {
    if (!pending) return;
    pending = false;
    clearTimeout(timer);
    cancel();
  };
  const timer = setTimeout(() => {
    stop();
    finish([]);
  }, 10_000);
  const done = (values: string[] | null) => {
    if (!pending) return;
    pending = false;
    clearTimeout(timer);
    finish(values ?? []);
  };
  request.then(done, () => done([]));
  return stop;
}
