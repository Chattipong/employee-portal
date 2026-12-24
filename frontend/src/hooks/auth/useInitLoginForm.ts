import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { LoginFormSchema, loginFormSchema } from "@/components/features/auth/FormSchema";
import { ILoginRequest } from "@/interface/IAuth";

export const defaultLoginValues: LoginFormSchema = { email: "", password: "" };

export const mapToRequest = (form: LoginFormSchema): ILoginRequest => ({
  email: form.email.trim(),
  password: form.password,
});

export const useInitLoginForm = () =>
  useForm<LoginFormSchema>({
    resolver: zodResolver(loginFormSchema),
    defaultValues: defaultLoginValues,
    mode: "onSubmit",
  });
