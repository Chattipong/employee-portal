import { Card, Skeleton } from "@/components/common";

/** A label over an input. */
function Field() {
  return (
    <div className="flex flex-col gap-gutter-xs">
      <Skeleton className="h-4 w-24" />
      <Skeleton className="h-11 w-full" />
    </div>
  );
}

/** Same shape as the edit page: title, then one card with the photo and the form sections. */
export function EditProfileSkeleton() {
  return (
    <div role="status" aria-label="Loading profile" className="w-full max-w-4xl mx-auto flex flex-col gap-gutter-lg">
      <div className="flex flex-col gap-gutter-sm">
        <Skeleton className="h-8 w-44" />
        <Skeleton className="h-4 w-96 max-w-full" />
      </div>
      <Card className="p-gutter-lg flex flex-col gap-gutter-lg">
        <div className="flex items-center gap-gutter-lg">
          <Skeleton className="w-24 h-24 !rounded-full shrink-0" />
          <div className="flex-1 flex flex-col gap-gutter-sm">
            <Skeleton className="h-5 w-32" />
            <Skeleton className="h-4 w-64 max-w-full" />
          </div>
        </div>
        {[0, 1, 2].map((section) => (
          <div key={section} className="pt-gutter-lg border-t border-light-outline-variant/40 flex flex-col gap-gutter-md">
            <Skeleton className="h-5 w-40" />
            <div className="grid grid-cols-1 md:grid-cols-2 gap-gutter-md">
              <Field />
              <Field />
            </div>
          </div>
        ))}
      </Card>
    </div>
  );
}
