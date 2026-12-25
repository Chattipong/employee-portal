import { useLocation, useNavigate } from "react-router-dom";
import { toast } from "react-toastify";
import {
  Button,
  InputBox,
  PasswordField,
} from "@/components/common";
import { mapToRequest, useInitLoginForm } from "@/hooks/auth/useInitLoginForm";
import {
  loginErrorMessage,
  useLoginMutation,
} from "@/hooks/auth/useLoginMutation";
import { PATH } from "@/config/path";
import { LoginFormSchema } from "./FormSchema";

export function LoginForm() {
  const navigate = useNavigate();
  const location = useLocation();
  const from = (location.state as { from?: string } | null)?.from ?? PATH.HOME;

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useInitLoginForm();
  const login = useLoginMutation();

  const onSubmit = (values: LoginFormSchema) => {
    login.mutate(mapToRequest(values), {
      onSuccess: () => navigate(from, { replace: true }),
      onError: (err) => toast.error(loginErrorMessage(err)),
    });
  };

  return (
    <>
      <form
        className="flex flex-col gap-gutter-md"
        noValidate
        onSubmit={handleSubmit(onSubmit)}
      >
        <InputBox
          label="Email"
          type="email"
          autoComplete="email"
          placeholder="you@company.com"
          error={errors.email?.message}
          {...register("email")}
        />
        <PasswordField
          label="Password"
          autoComplete="current-password"
          placeholder="Enter your password"
          error={errors.password?.message}
          {...register("password")}
        />

        <Button
          type="submit"
          fullWidth
          className="mt-gutter-xs"
          loading={login.isPending}
          loadingText="Signing in..."
        >
          Sign in
        </Button>
      </form>
    </>
  );
}
