import { useSearchParams } from "react-router-dom";
import { Button, Spinner, TablePagination } from "@/components/common";
import { DEFAULT_PAGE_SIZE, PAGE_SIZES } from "@/constants/pagination";
import { HistorySkeleton } from "@/components/features/history/HistorySkeleton";
import { HistoryMessage } from "@/components/features/history/HistoryMessage";
import { HistoryList } from "@/components/features/history/HistoryList";
import { useHistory } from "@/hooks/history/useHistory";

export default function HistoryPage() {
  // page and size live in the URL, so they survive a refresh and the back button
  const [params, setParams] = useSearchParams();
  const asked = Number(params.get("page"));
  const page = Number.isInteger(asked) && asked > 0 ? asked : 1;
  const askedSize = Number(params.get("pageSize"));
  const pageSize = PAGE_SIZES.includes(askedSize) ? askedSize : DEFAULT_PAGE_SIZE;
  const history = useHistory(page, pageSize);
  const goTo = (next: number, size = pageSize) => setParams({ page: String(next), pageSize: String(size) });

  return (
    <div className="flex flex-col gap-gutter-lg">
      <div>
        <h1 className="font-headline text-headline-lg text-light-on-surface">Change History</h1>
        <p className="font-body text-body-sm text-light-on-surface-variant">
          Recent updates to your profile, newest first
        </p>
      </div>

      {history.isPending ? (
        <HistorySkeleton />
      ) : history.isError ? (
        <HistoryMessage icon="error" isError title="Couldn't load change history" description="Please check your connection and try again.">
          <Button onClick={() => void history.refetch()}>Retry</Button>
        </HistoryMessage>
      ) : history.data.pagination.totalCount === 0 ? (
        <HistoryMessage
          icon="history"
          title="No recent changes"
          description="Changes you make to your profile will show up here."
        />
      ) : (
        <>
          {history.data.items.length === 0 ? (
            // a stale link, or entries that expired since: offer the way back
            <HistoryMessage icon="history" title="Nothing on this page">
              <Button onClick={() => goTo(1)}>Back to the first page</Button>
            </HistoryMessage>
          ) : (
            <>
              {/* the previous page stays (no jump) but is marked while the next one is on its way */}
              <div className="relative" aria-busy={history.isPlaceholderData}>
                <div className={history.isPlaceholderData ? "opacity-40 pointer-events-none" : undefined}>
                  <HistoryList items={history.data.items} />
                </div>
                {history.isPlaceholderData && (
                  <div role="status" aria-label="Loading page" className="absolute inset-0 flex items-center justify-center">
                    <Spinner className="w-8 h-8 text-light-primary" />
                  </div>
                )}
              </div>
              <TablePagination
                page={page}
                pageSize={pageSize}
                total={history.data.pagination.totalCount}
                pageSizeOptions={PAGE_SIZES}
                onPageChange={(next) => goTo(next)}
                // a different size moves every row: start again from the first page
                onPageSizeChange={(size) => goTo(1, size)}
              />
            </>
          )}
        </>
      )}
    </div>
  );
}
