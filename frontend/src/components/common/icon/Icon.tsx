interface IconProps {
  name: string;
  className?: string;
}

/** Material Symbols glyph. Decorative: always hidden from screen readers. */
export function Icon({ name, className = "" }: IconProps) {
  return (
    <span className={`material-symbols-outlined ${className}`} aria-hidden="true">
      {name}
    </span>
  );
}
