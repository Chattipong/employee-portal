import { UseFormReturn } from "react-hook-form";
import { Icon, InputBox, SecondaryButton, TextArea } from "@/components/common";
import { FormSection } from "./FormSection";
import { MAX_ADDRESS } from "@/constants/profile";
import { ProfileFormValues } from "./formSchema";

interface Props {
  form: UseFormReturn<ProfileFormValues>;
  email: string;
  onChangeEmail: () => void;
}

export function ContactSection({ form, email, onChangeEmail }: Props) {
  const { errors } = form.formState;
  const length = Array.from(form.watch("address")).length;
  return (
    <FormSection title="Contact & address">
      <div className="grid grid-cols-1 md:grid-cols-2 gap-gutter-md items-start">
        <InputBox
          label="Email"
          type="email"
          value={email}
          readOnly
          startAdornment={<Icon name="mail" className="text-[18px]" />}
          additionSuffix={
            <span className="font-body text-body-sm text-light-on-surface-variant">
              Also your sign-in email. Changing it requires your current
              password.
            </span>
          }
        />
        <div className="md:pt-5">
          <SecondaryButton onClick={onChangeEmail}>
            <Icon name="edit" className="text-[18px]" />
            Change email
          </SecondaryButton>
        </div>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-gutter-md">
        <InputBox
          label="Mobile phone"
          type="tel"
          inputMode="tel"
          maxLength={10}
          error={errors.mobilePhone?.message}
          additionSuffix={
            <span className="font-body text-body-sm text-light-on-surface-variant">
              10 digits, numbers only
            </span>
          }
          {...form.register("mobilePhone")}
          onInput={(e) => {
            const target = e.target as HTMLInputElement;
            target.value = target.value.replace(/\D/g, "");
          }}
        />
      </div>

      <InputBox
        id="address"
        label="Address"
        error={errors.address?.message}
        additionSuffix={
          <span className="self-end font-mono text-mono-sm text-light-on-surface-variant tabular-nums">
            {length} / {MAX_ADDRESS}
          </span>
        }
      >
        <TextArea
          id="address"
          rows={3}
          isError={Boolean(errors.address)}
          errorId="address-error"
          {...form.register("address")}
        />
      </InputBox>
    </FormSection>
  );
}
