import { useBlocker } from "react-router-dom";
import { Button, Modal, SecondaryButton } from "@/components/common";
import { PATH } from "@/config/path";
import { usePreventTabClose } from "@/hooks/usePreventTabClose";

/** Asks before in-app navigation, reload or tab close would discard edits. */
export function UnsavedChangesGuard({ when }: { when: boolean }) {
  // signing out or an expired session (-> /login) is never blocked
  const blocker = useBlocker(
    ({ currentLocation, nextLocation }) =>
      when && nextLocation.pathname !== PATH.LOGIN && nextLocation.pathname !== currentLocation.pathname,
  );

  usePreventTabClose(when);

  if (blocker.state !== "blocked") return null;
  return (
    <Modal
      role="alertdialog"
      title="Unsaved changes"
      description="You have unsaved changes on your profile. Leaving this page will discard them."
      onClose={blocker.reset}
    >
      <footer className="flex items-center justify-end gap-gutter-sm">
        <SecondaryButton onClick={blocker.reset}>Stay on page</SecondaryButton>
        <Button className="!bg-light-error !text-light-on-error" onClick={blocker.proceed}>
          Discard changes
        </Button>
      </footer>
    </Modal>
  );
}
