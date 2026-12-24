import { Icon } from "@/components/common";

export function BrandHeader() {
  return (
    <header className="flex flex-col items-center text-center gap-gutter-sm">
      <div className="w-12 h-12 rounded-md bg-light-primary flex items-center justify-center text-light-on-primary">
        <Icon name="badge" className="text-[26px]" />
      </div>
      <div className="flex flex-col gap-gutter-xs">
        <h1 className="font-headline text-headline-lg text-light-on-surface">Employee Portal</h1>
        <p className="font-body text-body-md text-light-on-surface-variant">
          Sign in to view and update your profile
        </p>
      </div>
    </header>
  );
}
