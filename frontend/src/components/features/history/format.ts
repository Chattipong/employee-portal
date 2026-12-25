import { HISTORY_FIELDS } from "@/constants/history";

export const fieldLabel = (name: string) => HISTORY_FIELDS[name]?.label ?? name;
export const fieldIcon = (name: string) => HISTORY_FIELDS[name]?.icon ?? "edit";

/** Skills are recorded as one "Go, React" string. */
export const splitSkills = (value: string | null) => (value ? value.split(",").map((s) => s.trim()).filter(Boolean) : []);

const full = new Intl.DateTimeFormat("en-GB", { dateStyle: "medium", timeStyle: "short" });
export const formatDateTime = (iso: string) => full.format(new Date(iso));

const startOfDay = (d: Date) => new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
const plural = (n: number, unit: string) => `${n} ${unit}${n === 1 ? "" : "s"} ago`;

/** "Just now", "2 hours ago", "Yesterday", "4 days ago" (days by the local calendar). */
export function formatRelative(iso: string, now = new Date()): string {
  const then = new Date(iso);
  const days = Math.round((startOfDay(now) - startOfDay(then)) / 86_400_000);
  if (days === 1) return "Yesterday";
  if (days > 1) return plural(days, "day");
  const minutes = Math.floor((now.getTime() - then.getTime()) / 60_000);
  if (minutes < 1) return "Just now";
  return minutes < 60 ? plural(minutes, "minute") : plural(Math.floor(minutes / 60), "hour");
}
