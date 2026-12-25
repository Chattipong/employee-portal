import { useEffect, useState } from "react";
import clsx from "clsx";

interface AvatarProps {
  src?: string;
  /** Shown when there is no photo or it fails to load. */
  initials: string;
  /** Accessible name, e.g. the person's full name. */
  name: string;
  className?: string;
}

/** Round photo with an initials fallback (also used when the image 404s). */
export function Avatar({ src, initials, name, className = "w-8 h-8" }: AvatarProps) {
  const [broken, setBroken] = useState(false);
  useEffect(() => setBroken(false), [src]);

  if (src && !broken) {
    return (
      <img
        src={src}
        alt={name}
        onError={() => setBroken(true)}
        className={clsx("rounded-full object-cover border border-light-outline-variant shrink-0", className)}
      />
    );
  }
  return (
    <div
      role="img"
      aria-label={`${name} initials`}
      className={clsx(
        "rounded-full bg-light-secondary-container text-light-on-secondary-container shrink-0",
        "flex items-center justify-center font-headline",
        className,
      )}
    >
      {initials}
    </div>
  );
}
