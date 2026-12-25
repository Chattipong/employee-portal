const bar = "rounded bg-light-surface-container-high animate-pulse";
const card = "bg-light-surface-container-lowest border border-light-outline-variant/60 rounded-lg";

export function ProfileSkeleton() {
  return (
    <div className="flex flex-col gap-gutter-lg" aria-busy="true" aria-label="Loading profile">
      <div className={`${card} p-gutter-xl flex items-center gap-gutter-lg`}>
        <div className="w-24 h-24 rounded-full bg-light-surface-container-high animate-pulse shrink-0" />
        <div className="flex-1 flex flex-col gap-gutter-sm">
          <div className={`h-6 w-48 ${bar}`} />
          <div className={`h-4 w-72 max-w-full ${bar}`} />
        </div>
      </div>
      <div className="grid grid-cols-1 md:grid-cols-2 gap-gutter-lg">
        {[0, 1].map((i) => (
          <div key={i} className={`${card} h-56 p-gutter-lg flex flex-col gap-gutter-md`}>
            <div className={`h-5 w-32 ${bar}`} />
            <div className={`h-4 w-3/4 ${bar}`} />
            <div className={`h-4 w-2/3 ${bar}`} />
          </div>
        ))}
      </div>
    </div>
  );
}
