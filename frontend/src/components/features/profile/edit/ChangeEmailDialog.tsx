import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { toast } from "react-toastify";
import axios from "axios";
import {
  Button,
  InputBox,
  Modal,
  PasswordField,
  SecondaryButton,
} from "@/components/common";
import { useChangeEmail } from "@/hooks/profile/useProfileMutations";
import { getApiErrorMessage } from "@/utils/axios";
import { EmailFormValues, emailSchema } from "./formSchema";

export function ChangeEmailDialog({
  currentEmail,
  onClose,
}: {
  currentEmail: string;
  onClose: () => void;
}) {
  const change = useChangeEmail();
  const {
    register,
    handleSubmit,
    setError,
    watch,
    formState: { errors },
  } = useForm<EmailFormValues>({
    resolver: zodResolver(emailSchema(currentEmail)),
    defaultValues: { email: "", currentPassword: "" },
  });
  const filled = Boolean(watch("email").trim() && watch("currentPassword"));

  const onSubmit = (values: EmailFormValues) =>
    change.mutate(values, {
      onSuccess: () => {
        toast.success("Email updated");
        onClose();
      },
      onError: (err) => {
        const status = axios.isAxiosError(err)
          ? err.response?.status
          : undefined;
        if (status === 403)
          setError("currentPassword", {
            message: "Current password is incorrect",
          });
        else if (status === 409)
          setError("email", { message: "This email is already in use" });
        else
          toast.error(
            getApiErrorMessage(err) ??
              "Could not update email, please try again",
          );
      },
    });

  return (
    <Modal
      title="Change email"
      description="Enter your new email address and confirm with your current password."
      onClose={onClose}
    >
      <form
        noValidate
        onSubmit={handleSubmit(onSubmit)}
        className="flex flex-col gap-gutter-md"
      >
        <InputBox
          label="Current email"
          type="email"
          value={currentEmail}
          readOnly
        />
        <InputBox
          label="New email"
          type="email"
          error={errors.email?.message}
          {...register("email")}
        />
        <PasswordField
          label="Current password"
          autoComplete="current-password"
          error={errors.currentPassword?.message}
          {...register("currentPassword")}
        />
        <footer className="flex items-center justify-end gap-gutter-sm pt-gutter-sm border-t border-light-outline-variant/40">
          <SecondaryButton onClick={onClose}>Cancel</SecondaryButton>
          <Button
            type="submit"
            disabled={!filled}
            loading={change.isPending}
            loadingText="Updating..."
          >
            Update email
          </Button>
        </footer>
      </form>
    </Modal>
  );
}
