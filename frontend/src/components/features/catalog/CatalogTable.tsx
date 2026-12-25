import clsx from "clsx";
import { Card, Icon } from "@/components/common";
import { ICatalogItem } from "@/interface/IProfile";

type Row = ICatalogItem & { departmentId?: string };

interface Props {
  rows: Row[];
  nameHeading: string;
  /** Given for positions: adds a Department column. */
  departmentName?: (id: string) => string;
  /** id of the row being switched right now. */
  pendingId?: string;
  onToggle: (row: Row) => void;
  onEdit: (row: Row) => void;
  onDelete: (row: Row) => void;
}

function Switch({
  row,
  pending,
  onToggle,
}: {
  row: ICatalogItem;
  pending: boolean;
  onToggle: () => void;
}) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={row.isActive}
      aria-label={`Toggle ${row.name} active status`}
      disabled={pending}
      onClick={onToggle}
      className={clsx(
        "relative inline-flex h-6 w-11 items-center rounded-full transition-colors duration-state-change disabled:opacity-60",
        "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary",
        row.isActive ? "bg-light-primary" : "bg-light-outline-variant",
      )}
    >
      <span
        className={clsx(
          "inline-block h-4 w-4 rounded-full bg-light-surface-container-lowest transition-transform",
          row.isActive ? "translate-x-6" : "translate-x-1",
        )}
      />
    </button>
  );
}

const th =
  "px-gutter-lg py-3 font-label text-label-md text-light-on-surface-variant";
const td = "px-gutter-lg py-3.5";

export function CatalogTable({ rows, nameHeading, departmentName, pendingId, onToggle, onEdit, onDelete }: Props) {
  return (
    <Card className="overflow-x-auto">
      <table className="w-full text-left border-collapse">
        <thead className="bg-light-surface-container border-b border-light-outline-variant/60">
          <tr>
            <th scope="col" className={th}>
              {nameHeading}
            </th>
            {departmentName && (
              <th scope="col" className={th}>
                Department
              </th>
            )}
            <th scope="col" className={clsx(th, "hidden sm:table-cell")}>
              Description
            </th>
            <th scope="col" className={clsx(th, "w-32 text-center")}>
              Status
            </th>
            <th scope="col" className={clsx(th, "w-24 whitespace-nowrap text-right")}>
              Active
            </th>
            <th scope="col" className={clsx(th, "w-px whitespace-nowrap !px-2 text-center")}>
              Edit
            </th>
            <th scope="col" className={clsx(th, "w-px whitespace-nowrap !px-2 text-center")}>
              Delete
            </th>
          </tr>
        </thead>
        <tbody className="divide-y divide-light-outline-variant/40">
          {rows.map((s) => (
            <tr key={s.id} className="hover:bg-light-surface-container-low/60">
              <td
                className={clsx(
                  td,
                  "font-title text-title-sm text-light-on-surface",
                )}
              >
                {s.name}
                {/* narrow screens hide the description column: show it under the name */}
                {s.description && (
                  <p className="sm:hidden font-body text-body-sm font-normal text-light-on-surface-variant">
                    {s.description}
                  </p>
                )}
              </td>
              {departmentName && (
                <td className={clsx(td, "font-body text-body-md text-light-on-surface")}>{departmentName(s.departmentId ?? "")}</td>
              )}
              <td
                className={clsx(
                  td,
                  "hidden sm:table-cell font-body text-body-md text-light-on-surface-variant",
                )}
              >
                {s.description || "—"}
              </td>
              <td className={clsx(td, "text-center")}>
                <span
                  className={clsx(
                    "px-2.5 py-0.5 rounded-full font-label text-label-sm",
                    s.isActive
                      ? "bg-success-container text-on-success-container"
                      : "bg-light-surface-container text-light-on-surface-variant",
                  )}
                >
                  {s.isActive ? "Active" : "Inactive"}
                </span>
              </td>
              <td className={clsx(td, "text-right")}>
                <Switch
                  row={s}
                  pending={pendingId === s.id}
                  onToggle={() => onToggle(s)}
                />
              </td>
              <td className={clsx(td, "!px-2 text-center")}>
                <button
                  type="button"
                  aria-label={`Edit ${s.name}`}
                  onClick={() => onEdit(s)}
                  className="inline-flex items-center justify-center w-8 h-8 rounded-full text-light-on-surface-variant hover:bg-light-surface-container hover:text-light-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary"
                >
                  <Icon name="edit" className="text-[18px]" />
                </button>
              </td>
              <td className={clsx(td, "!px-2 text-center")}>
                <button
                  type="button"
                  aria-label={`Delete ${s.name}`}
                  onClick={() => onDelete(s)}
                  className="inline-flex items-center justify-center w-8 h-8 rounded-full text-light-on-surface-variant hover:bg-light-surface-container hover:text-light-error focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary"
                >
                  <Icon name="delete" className="text-[18px]" />
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </Card>
  );
}
