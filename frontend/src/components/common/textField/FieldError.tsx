import { ReactNode } from "react";

export function FieldError({ id, children }: { id: string; children: ReactNode }) {
  return (
    <p id={id} role="alert" className="font-body text-body-sm text-light-error">
      <span>{children}</span>
    </p>
  );
}
