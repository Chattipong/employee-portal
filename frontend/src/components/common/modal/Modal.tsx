import { ReactNode, useEffect, useId, useRef } from "react";

interface ModalProps {
  title: string;
  description?: string;
  /** Escape key or the dialog being dismissed. */
  onClose: () => void;
  children: ReactNode;
  role?: "dialog" | "alertdialog";
}

/** Native modal dialog (focus trap and backdrop included). Mount it to open it. */
export function Modal({ title, description, onClose, children, role = "dialog" }: ModalProps) {
  const ref = useRef<HTMLDialogElement>(null);
  const titleId = useId();
  const descId = useId();

  useEffect(() => {
    const dialog = ref.current;
    if (dialog && !dialog.open) dialog.showModal();
    return () => dialog?.close();
  }, []);

  return (
    <dialog
      ref={ref}
      role={role}
      aria-labelledby={titleId}
      aria-describedby={description ? descId : undefined}
      onCancel={(e) => {
        e.preventDefault();
        onClose();
      }}
      className="w-full max-w-md rounded-lg bg-light-surface-container-lowest text-light-on-surface border border-light-outline-variant/60 p-gutter-lg shadow-lg backdrop:bg-black/40"
    >
      <header className="flex flex-col gap-gutter-xs mb-gutter-md">
        <h2 id={titleId} className="font-title text-title-lg">
          {title}
        </h2>
        {description && (
          <p id={descId} className="font-body text-body-sm text-light-on-surface-variant">
            {description}
          </p>
        )}
      </header>
      {children}
    </dialog>
  );
}
