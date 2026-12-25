import { ReactNode } from "react";
import clsx from "clsx";
import { Card, Icon } from "@/components/common";

interface Props {
  icon: string;
  title: string;
  description?: string;
  isError?: boolean;
  /** e.g. a Retry button */
  children?: ReactNode;
}

/** The empty and error states of the history page. */
export function HistoryMessage({ icon, title, description, isError, children }: Props) {
  return (
    <Card role={isError ? "alert" : undefined} className="p-gutter-xl flex flex-col items-center text-center gap-gutter-sm">
      <div
        className={clsx(
          "w-12 h-12 rounded-full flex items-center justify-center",
          isError ? "bg-light-error-container text-light-error" : "bg-light-surface-container text-light-on-surface-variant",
        )}
      >
        <Icon name={icon} className="text-[24px]" />
      </div>
      <h2 className="font-title text-title-md text-light-on-surface">{title}</h2>
      {description && <p className="font-body text-body-sm text-light-on-surface-variant">{description}</p>}
      {children}
    </Card>
  );
}
