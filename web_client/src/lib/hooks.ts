import { useEffect, useState } from "react";
import { useSearchParams } from "react-router";

export function useDebounce<T>(value: T, delay: number): T {
  const [debouncedValue, setDebouncedValue] = useState<T>(value);

  useEffect(() => {
    const handler = setTimeout(() => {
      setDebouncedValue(value);
    }, delay);

    return () => {
      clearTimeout(handler);
    };
  }, [value, delay]);

  return debouncedValue;
}

// A text field whose value is kept in the URL's query string, so that a
// refresh or a shared link shows the same thing. The field updates as the
// user types; the URL (and so `committed`) follows after `delay` ms, without
// adding history entries.
export function useSearchParamState(
  name: string,
  delay: number,
): [value: string, setValue: (value: string) => void, committed: string] {
  const [params, setParams] = useSearchParams();
  const committed = params.get(name) ?? "";
  const [value, setValue] = useState(committed);
  // Follow the URL when it changes some other way (back, a link).
  const [prevCommitted, setPrevCommitted] = useState(committed);
  if (prevCommitted !== committed) {
    setPrevCommitted(committed);
    setValue(committed);
  }
  const debounced = useDebounce(value, delay);
  useEffect(() => {
    // Only once the debounce has caught up with the field: while it lags
    // behind a change that came from the URL, it holds a stale value.
    if (debounced !== value || debounced === committed) return;
    setParams(
      (prev) => {
        const next = new URLSearchParams(prev);
        if (debounced) next.set(name, debounced);
        else next.delete(name);
        return next;
      },
      { replace: true },
    );
  }, [debounced, value, committed, name, setParams]);
  return [value, setValue, committed];
}
