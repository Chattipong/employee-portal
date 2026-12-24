import { AuthLayout } from "@/layouts/AuthLayout";
import { LoginCard } from "@/components/features/auth/LoginCard";

export default function LoginPage() {
  return (
    <AuthLayout>
      <LoginCard />
    </AuthLayout>
  );
}
