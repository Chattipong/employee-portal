import { Alert, Card, CardBody } from "@/components/common";
import { useAppSelector } from "@/hooks/redux";
import { selectSessionExpired } from "@/slices/authSlice";
import { BrandHeader } from "./BrandHeader";
import { LoginForm } from "./LoginForm";

export function LoginCard() {
  // Cleared by the next successful login (see authSlice.loginSucceeded).
  const expired = useAppSelector(selectSessionExpired);

  return (
    <Card>
      <CardBody className="flex flex-col gap-gutter-lg">
        <BrandHeader />
        {expired && <Alert variant="warning">Your session expired, please sign in again</Alert>}
        <LoginForm />
      </CardBody>
    </Card>
  );
}
