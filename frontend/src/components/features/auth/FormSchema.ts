import { z } from "zod";

// The server decides what is a valid account; the client checks presence and email format.
export const loginFormSchema = z.object({
  email: z.string().trim().min(1, "Email is required").pipe(z.email("Enter a valid email address")),
  password: z.string().min(1, "Password is required"),
});

export type LoginFormSchema = z.infer<typeof loginFormSchema>;
