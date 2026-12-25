import { z } from "zod";
import { IProfile } from "@/interface/IProfile";
import { MAX_ADDRESS, MAX_PHOTO_BYTES, MAX_SKILLS, PHONE_PATTERN, PHOTO_TYPES } from "@/constants/profile";

export const profileSchema = z
  .object({
  departmentId: z.string(),
  positionId: z.string(),
  mobilePhone: z
    .string()
    .trim()
    .refine((v) => v === "" || PHONE_PATTERN.test(v), "Enter a 10-digit phone number"),
  address: z
    .string()
    .trim()
    .refine((v) => Array.from(v).length <= MAX_ADDRESS, `Address must be at most ${MAX_ADDRESS} characters`),
  skillIds: z.array(z.string()).max(MAX_SKILLS, `Select at most ${MAX_SKILLS} skills`),
  })
  .refine((v) => !v.departmentId || Boolean(v.positionId), { path: ["positionId"], message: "Select a position" });
export type ProfileFormValues = z.infer<typeof profileSchema>;

export const toFormValues = (p: IProfile): ProfileFormValues => ({
  departmentId: p.departmentId,
  positionId: p.positionId,
  mobilePhone: p.mobilePhone,
  address: p.address,
  skillIds: p.skillIds,
});

export const sameSkills = (a: string[], b: string[]) => a.length === b.length && a.every((id) => b.includes(id));

/** Error message for a photo the server would reject, or null. */
export function photoProblem(file: File): string | null {
  if (!PHOTO_TYPES.includes(file.type)) return "Must be a JPG, PNG or WebP image";
  if (file.size > MAX_PHOTO_BYTES) return "File must be at most 5 MB";
  return null;
}

export const emailSchema = (currentEmail: string) =>
  z.object({
    email: z
      .string()
      .trim()
      .min(1, "Email is required")
      .max(255, "Email is too long")
      .pipe(z.email("Enter a valid email address"))
      .refine((v) => v.toLowerCase() !== currentEmail.toLowerCase(), "New email must be different from current email"),
    currentPassword: z.string().min(1, "Enter your current password to confirm"),
  });
export type EmailFormValues = { email: string; currentPassword: string };
