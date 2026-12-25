import { useEffect, useState } from "react";
import {
  Navigate,
  NavLink,
  useParams,
  useSearchParams,
} from "react-router-dom";
import { toast } from "react-toastify";
import clsx from "clsx";
import { Button, IconButton, Icon, Skeleton, TablePagination, TextField } from "@/components/common";
import { CatalogDialog } from "@/components/features/catalog/CatalogDialog";
import { CatalogTable } from "@/components/features/catalog/CatalogTable";
import { DeleteCatalogDialog } from "@/components/features/catalog/DeleteCatalogDialog";
import { HistoryMessage } from "@/components/features/history/HistoryMessage";
import { CATALOG_TABS, CatalogKind } from "@/constants/catalog";
import { DEFAULT_PAGE_SIZE, PAGE_SIZES } from "@/constants/pagination";
import { PATH } from "@/config/path";
import {
  useAllDepartments,
  useCatalogPage,
  useSetCatalogActive,
} from "@/hooks/admin/useManageCatalog";
import { useDebouncedValue } from "@/hooks/useDebouncedValue";
import { ICatalogPage } from "@/interface/IProfile";
import { getApiErrorMessage } from "@/utils/axios";

type Row = ICatalogPage["items"][number];

function CatalogPanel({ kind }: { kind: CatalogKind }) {
  const { label, singular, icon } = CATALOG_TABS[kind];
  // page and size live in the URL, so they survive a refresh and the back button
  const [params, setParams] = useSearchParams();
  const asked = Number(params.get("page"));
  const page = Number.isInteger(asked) && asked > 0 ? asked : 1;
  const askedSize = Number(params.get("pageSize"));
  const pageSize = PAGE_SIZES.includes(askedSize)
    ? askedSize
    : DEFAULT_PAGE_SIZE;
  const search = params.get("search") ?? "";
  const goTo = (next: number, size = pageSize, text = search) =>
    setParams({ page: String(next), pageSize: String(size), ...(text && { search: text }) });

  // the box follows what is typed at once; the list (and the URL) follow shortly after
  const [text, setText] = useState(search);
  const typed = useDebouncedValue(text.trim());
  useEffect(() => {
    if (typed !== search) goTo(1, pageSize, typed);
    // only a change of what was typed should move the list
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [typed]);

  const list = useCatalogPage(kind, page, pageSize, search);
  const departments = useAllDepartments(kind === "positions");
  const setActive = useSetCatalogActive(kind);
  /** null = closed, "new" = add, a row = edit it */
  const [editing, setEditing] = useState<Row | "new" | null>(null);

  const [deleting, setDeleting] = useState<Row | null>(null);

  const toggle = (row: Row) =>
    setActive.mutate(
      { id: row.id, isActive: !row.isActive },
      {
        onError: (err) =>
          toast.error(
            getApiErrorMessage(err) ??
              `Could not update ${row.name}, please try again`,
          ),
      },
    );

  return (
    <div className="flex flex-col gap-gutter-lg">
      <div className="flex flex-wrap items-center justify-between gap-gutter-md">
        <div className="w-full sm:max-w-sm">
          <TextField
            type="search"
            role="searchbox"
            aria-label={`Search ${kind}`}
            placeholder={kind === "positions" ? "Search name, description or department" : "Search name or description"}
            value={text}
            maxLength={100}
            onChange={(e) => setText(e.target.value)}
            startAdornment={<Icon name="search" className="text-[18px]" />}
            endAdornment={
              text && (
                <IconButton icon="close" label="Clear search" onClick={() => setText("")} />
              )
            }
          />
        </div>
        <Button onClick={() => setEditing("new")} className="w-full sm:w-auto">
          <Icon name="add" className="text-[18px]" />
          Add {singular}
        </Button>
      </div>

      {list.isPending ? (
        <div role="status" aria-label={`Loading ${kind}`}>
          <Skeleton className="h-48 w-full" />
        </div>
      ) : list.isError ? (
        <HistoryMessage
          icon="error"
          isError
          title={`Couldn't load ${kind}`}
          description={getApiErrorMessage(list.error) ?? "Please try again."}
        >
          <Button onClick={() => void list.refetch()}>Retry</Button>
        </HistoryMessage>
      ) : list.data.pagination.totalCount === 0 && search ? (
        <HistoryMessage icon="search_off" title={`No ${kind} match "${search}"`} description="Check the spelling or try fewer words.">
          <Button onClick={() => setText("")}>Show all {kind}</Button>
        </HistoryMessage>
      ) : list.data.pagination.totalCount === 0 ? (
        <HistoryMessage
          icon={icon}
          title={`No ${kind} yet`}
          description={`Add the first ${singular} to the catalog.`}
        />
      ) : list.data.items.length === 0 ? (
        // a stale link to a page that no longer exists
        <HistoryMessage icon={icon} title="Nothing on this page">
          <Button onClick={() => goTo(1)}>Back to the first page</Button>
        </HistoryMessage>
      ) : (
        <>
          <div
            className={
              list.isPlaceholderData
                ? "opacity-60 pointer-events-none"
                : undefined
            }
            aria-busy={list.isPlaceholderData}
          >
            <CatalogTable
              rows={list.data.items}
              nameHeading={`${label.slice(0, -1)} name`}
              departmentName={
                kind === "positions"
                  ? (id) =>
                      departments.data?.find((d) => d.id === id)?.name ?? "—"
                  : undefined
              }
              pendingId={
                setActive.isPending ? setActive.variables?.id : undefined
              }
              onToggle={toggle}
              onEdit={setEditing}
              onDelete={setDeleting}
            />
          </div>
          <TablePagination
            page={page}
            pageSize={pageSize}
            total={list.data.pagination.totalCount}
            pageSizeOptions={PAGE_SIZES}
            onPageChange={(next) => goTo(next)}
            onPageSizeChange={(size) => goTo(1, size)}
          />
        </>
      )}

      {deleting && (
        <DeleteCatalogDialog kind={kind} item={deleting} onClose={() => setDeleting(null)} />
      )}

      {editing && (
        <CatalogDialog
          kind={kind}
          item={editing === "new" ? undefined : editing}
          departments={departments.data ?? []}
          onClose={() => setEditing(null)}
          // the newest one is first: show it
          onCreated={() => goTo(1)}
        />
      )}
    </div>
  );
}

export default function ManageCatalogPage() {
  const { tab = "" } = useParams();
  if (!Object.keys(CATALOG_TABS).includes(tab))
    return <Navigate to={`${PATH.MANAGE_CATALOG}/skills`} replace />;
  const kind = tab as CatalogKind;

  return (
    <div className="flex flex-col gap-gutter-lg">
      <div>
        <div className="flex items-center gap-gutter-sm">
          <h1 className="font-headline text-headline-lg-mobile sm:text-headline-lg text-light-on-surface">
            Manage Catalog
          </h1>
        </div>
        <p className="font-body text-body-sm text-light-on-surface-variant">
          Deactivate entries to hide them from new selections without removing
          historical records
        </p>
      </div>

      <nav
        aria-label="Catalog sections"
        className="flex gap-gutter-sm border-b border-light-outline-variant/60"
      >
        {Object.entries(CATALOG_TABS).map(([key, { label }]) => (
          <NavLink
            key={key}
            to={`${PATH.MANAGE_CATALOG}/${key}`}
            className={({ isActive }) =>
              clsx(
                "px-gutter-md py-2 -mb-px border-b-2 font-label text-label-lg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary",
                isActive
                  ? "border-light-primary text-light-primary"
                  : "border-transparent text-light-on-surface-variant hover:text-light-on-surface",
              )
            }
          >
            {label}
          </NavLink>
        ))}
      </nav>

      {/* a fresh panel per tab: no dialog or pending switch carries over */}
      <CatalogPanel key={kind} kind={kind} />
    </div>
  );
}
