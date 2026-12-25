import { Button, Icon } from "@/components/common";

export function ProfileError({ message, onRetry }: { message?: string; onRetry: () => void }) {
  return (
    <div role="alert" className="bg-light-surface-container-lowest border border-light-error/30 rounded-lg p-gutter-xl flex flex-col items-center text-center gap-gutter-md">
      <div className="w-12 h-12 rounded-full bg-light-error-container text-light-error flex items-center justify-center">
        <Icon name="error" className="text-[24px]" />
      </div>
      <div className="flex flex-col gap-gutter-xs">
        <h2 className="font-title text-title-lg text-light-on-surface">Unable to load your profile</h2>
        <p className="font-body text-body-md text-light-on-surface-variant">{message ?? "Something went wrong while fetching your employee record."}</p>
      </div>
      <Button onClick={onRetry}>Retry</Button>
    </div>
  );
}
