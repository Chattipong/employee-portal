import clsx from "clsx";
import { Icon } from "../icon/Icon";
import { PageSizeSelect } from "./PageSizeSelect";
import { pageNumbers } from "./pageNumbers";

interface Props {
  page: number;
  pageSize: number;
  /** Rows across all pages. */
  total: number;
  pageSizeOptions: number[];
  onPageChange: (page: number) => void;
  onPageSizeChange: (size: number) => void;
}

const button = clsx(
  "inline-flex items-center justify-center min-w-9 h-9 px-2 rounded font-label text-label-lg tabular-nums",
  "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary",
  "hover:bg-light-surface-container disabled:opacity-40 disabled:cursor-not-allowed disabled:hover:bg-transparent",
);

/** Page size on the left; row range and page buttons on the right. */
export function TablePagination({ page, pageSize, total, pageSizeOptions, onPageChange, onPageSizeChange }: Props) {
  const totalPages = Math.max(1, Math.ceil(total / pageSize));
  const first = total === 0 ? 0 : (page - 1) * pageSize + 1;
  const last = Math.min(page * pageSize, total);

  return (
    <div className="flex flex-col sm:flex-row sm:flex-wrap sm:items-center sm:justify-between gap-gutter-md font-body text-body-md text-light-on-surface-variant">
      <PageSizeSelect value={pageSize} options={pageSizeOptions} onChange={onPageSizeChange} />

      <div className="flex flex-wrap items-center justify-between sm:justify-start gap-gutter-sm sm:gap-gutter-lg">
        <span className="tabular-nums">
          {first} - {last} of {total}
        </span>
        <nav aria-label="Pagination" className="flex items-center gap-gutter-xs">
          <button type="button" aria-label="Previous page" className={button} disabled={page <= 1} onClick={() => onPageChange(page - 1)}>
            <Icon name="arrow_back" className="text-[18px]" />
          </button>
          {/* narrow screens: a short "Page x of y" instead of the numbered buttons */}
          <span className="sm:hidden px-2 tabular-nums">
            Page {page} of {totalPages}
          </span>
          {pageNumbers(page, totalPages).map((n, i) =>
            n === null ? (
              <span key={`gap-${i}`} className="hidden sm:inline px-1">
                …
              </span>
            ) : (
              <button
                key={n}
                type="button"
                aria-label={`Page ${n}`}
                aria-current={n === page ? "page" : undefined}
                className={clsx(button, "max-sm:hidden", n === page && "bg-light-surface-container-high text-light-on-surface")}
                onClick={() => onPageChange(n)}
              >
                {n}
              </button>
            ),
          )}
          <button type="button" aria-label="Next page" className={button} disabled={page >= totalPages} onClick={() => onPageChange(page + 1)}>
            <Icon name="arrow_forward" className="text-[18px]" />
          </button>
        </nav>
      </div>
    </div>
  );
}
