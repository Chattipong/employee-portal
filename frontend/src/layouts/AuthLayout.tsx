import { ReactNode } from "react";

/** Centered, single-column shell for pre-login screens. */
export function AuthLayout({ children }: { children: ReactNode }) {
  return (
    <div className="min-h-screen flex flex-col items-center justify-center px-gutter-lg py-section">
      <main className="w-full max-w-md flex flex-col gap-gutter-lg">{children}</main>
    </div>
  );
}
