/** Page buttons to draw: first, last and the neighbours of the current page; null = a gap. */
export function pageNumbers(page: number, totalPages: number): (number | null)[] {
  const wanted = [1, page - 1, page, page + 1, totalPages];
  const shown = [...new Set(wanted)].filter((n) => n >= 1 && n <= totalPages).sort((a, b) => a - b);
  return shown.flatMap((n, i) => {
    const gap = n - (shown[i - 1] ?? 0);
    if (gap <= 1) return [n];
    // a gap of a single page is shorter as its number than as "…"
    return gap === 2 ? [n - 1, n] : [null, n];
  });
}
