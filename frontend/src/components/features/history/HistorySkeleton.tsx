import { Card, Skeleton } from "@/components/common";

/** Same shape as HistoryList and its pagination bar. */
export function HistorySkeleton() {
  return (
    <div role="status" aria-label="Loading history" className="flex flex-col gap-gutter-lg">
      <Card className="divide-y divide-light-outline-variant/40">
        {[0, 1, 2, 3, 4].map((i) => (
          <div key={i} className="p-gutter-lg flex items-center gap-gutter-md">
            <Skeleton className="w-9 h-9 shrink-0" />
            <div className="flex-1 flex flex-col gap-gutter-sm">
              <Skeleton className="h-4 w-32" />
              <Skeleton className="h-4 w-64 max-w-full" />
            </div>
          </div>
        ))}
      </Card>
      <div className="flex flex-wrap items-center justify-between gap-gutter-md">
        <Skeleton className="h-11 w-56" />
        <Skeleton className="h-9 w-48" />
      </div>
    </div>
  );
}
