export const fullName = (p: { firstName: string; lastName: string }) => `${p.firstName} ${p.lastName}`.trim();

/** "Somchai Jaidee" -> "SJ" (works for any script: first letter of each part). */
export const initialsOf = (p: { firstName: string; lastName: string }) =>
  [p.firstName, p.lastName]
    .map((s) => Array.from(s.trim())[0] ?? "")
    .join("")
    .toUpperCase();
