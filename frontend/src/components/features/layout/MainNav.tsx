import { NavLink } from "react-router-dom";
import clsx from "clsx";
import { canAccess, PATH, PERMISSION } from "@/config/path";
import { useAppSelector } from "@/hooks/redux";
import { selectUser } from "@/slices/authSlice";

export const NAV: { label: string; to: string; permission?: string }[] = [
  { label: "My Profile", to: PATH.PROFILE },
  { label: "Change History", to: PATH.HISTORY },
  { label: "Manage Catalog", to: PATH.MANAGE_CATALOG, permission: PERMISSION.MANAGE_CATALOG },
];

const tab = "px-3.5 py-2 rounded font-label text-label-lg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary";

interface Props {
  /** Layout of the list: a row on desktop, a column in the mobile panel. */
  className: string;
  label?: string;
  onNavigate?: () => void;
}

/** The nav links, shared by the desktop bar and the mobile panel. */
export function MainNav({ className, label = "Main navigation", onNavigate }: Props) {
  const role = useAppSelector(selectUser)?.role;
  return (
    <nav aria-label={label} className={className}>
      {NAV.filter((item) => canAccess(item.permission ?? "*", role)).map((item) => (
        <NavLink
          key={item.label}
          to={item.to}
          onClick={onNavigate}
          className={({ isActive }) =>
            clsx(
              tab,
              "transition-colors duration-state-change ease-state-change",
              isActive
                ? "bg-light-secondary-container text-light-on-secondary-container"
                : "text-light-on-surface-variant hover:bg-light-surface-container hover:text-light-on-surface",
            )
          }
        >
          {item.label}
        </NavLink>
      ))}
    </nav>
  );
}
