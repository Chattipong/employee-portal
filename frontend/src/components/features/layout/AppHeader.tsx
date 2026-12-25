import { useEffect, useState } from "react";
import { NavLink, useLocation } from "react-router-dom";
import { Icon, IconButton } from "@/components/common";
import { PATH } from "@/config/path";
import { useProfile } from "@/hooks/profile/useProfile";
import { useLogout } from "@/hooks/auth/useLogout";
import { fullName, initialsOf } from "@/utils/format";
import { MainNav } from "./MainNav";
import { MOBILE_NAV_ID, MobileNav } from "./MobileNav";
import { UserMenu } from "./UserMenu";

export function AppHeader() {
  const { data: profile } = useProfile();
  const logout = useLogout();
  const [menuOpen, setMenuOpen] = useState(false);
  const { pathname } = useLocation();

  // the panel closes after navigating (also back/forward), and on Escape
  useEffect(() => setMenuOpen(false), [pathname]);
  useEffect(() => {
    if (!menuOpen) return;
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && setMenuOpen(false);
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [menuOpen]);

  return (
    <header className="sticky top-0 z-30 bg-light-surface-container-lowest border-b border-light-outline-variant/60">
      <div className="max-w-5xl mx-auto px-gutter-lg min-h-16 py-2 flex flex-wrap items-center justify-between gap-gutter-md">
        <div className="flex items-center gap-gutter-sm md:gap-gutter-xl">
          <IconButton
            icon={menuOpen ? "close" : "menu"}
            label={menuOpen ? "Close menu" : "Open menu"}
            aria-expanded={menuOpen}
            aria-controls={MOBILE_NAV_ID}
            className="md:hidden"
            onClick={() => setMenuOpen((o) => !o)}
          />
          <NavLink to={PATH.PROFILE} className="flex items-center gap-gutter-sm rounded focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary">
            <div className="w-8 h-8 rounded bg-light-primary flex items-center justify-center text-light-on-primary">
              <Icon name="badge" className="text-[18px]" />
            </div>
            <span className="font-title text-title-md text-light-on-surface">Employee Portal</span>
          </NavLink>

          <MainNav className="hidden md:flex items-center gap-gutter-xs" />
        </div>

        {profile && (
          <UserMenu
            name={fullName(profile)}
            employeeCode={profile.employeeCode}
            initials={initialsOf(profile)}
            photoUrl={profile.photoUrl || undefined}
            onSignOut={logout}
          />
        )}
      </div>

      <MobileNav open={menuOpen} onNavigate={() => setMenuOpen(false)} />
    </header>
  );
}
