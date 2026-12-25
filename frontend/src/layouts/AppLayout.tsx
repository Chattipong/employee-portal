import { Outlet } from "react-router-dom";
import { AppHeader } from "@/components/features/layout/AppHeader";

/** Shell for signed-in screens: top bar + a centered content column. */
export function AppLayout() {
  return (
    <div className="min-h-screen flex flex-col bg-light-surface-container-low">
      <AppHeader />
      <main className="flex-1 max-w-5xl w-full mx-auto px-gutter-md py-gutter-lg sm:px-gutter-lg sm:py-gutter-xl flex flex-col gap-gutter-md sm:gap-gutter-lg">
        <Outlet />
      </main>
    </div>
  );
}
