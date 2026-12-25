import { useEffect } from "react";

/** The browser asks before a reload or tab close while `condition` is true. */
export function usePreventTabClose(condition: boolean) {
  useEffect(() => {
    if (!condition) return;
    const warn = (e: BeforeUnloadEvent) => e.preventDefault();
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  }, [condition]);
}
