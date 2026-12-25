import clsx from "clsx";

/** One grey placeholder block; give it a size (and shape) with className. */
export function Skeleton({ className }: { className?: string }) {
  return <div aria-hidden="true" className={clsx("rounded bg-light-surface-container-high animate-pulse", className)} />;
}
