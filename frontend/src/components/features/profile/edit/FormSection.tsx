import { ReactNode } from "react";

interface Props {
  title: string;
  description?: string;
  aside?: ReactNode;
  children: ReactNode;
}

/** One titled block inside the edit form, separated by a rule. */
export function FormSection({ title, description, aside, children }: Props) {
  return (
    <section className="pt-gutter-lg border-t border-light-outline-variant/40 flex flex-col gap-gutter-md">
      <div className="flex flex-wrap items-center justify-between gap-gutter-sm">
        <div>
          <h3 className="font-title text-title-md text-light-on-surface">{title}</h3>
          {description && <p className="font-body text-body-sm text-light-on-surface-variant">{description}</p>}
        </div>
        {aside}
      </div>
      {children}
    </section>
  );
}
