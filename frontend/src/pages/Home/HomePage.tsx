import { Button } from "@/components/common";
import { useLogout } from "@/hooks/auth/useLogout";
import { useAppSelector } from "@/hooks/redux";
import { selectUser } from "@/slices/authSlice";

// Placeholder until the profile screens are built.
export default function HomePage() {
  const user = useAppSelector(selectUser);
  const logout = useLogout();
  return (
    <div className="min-h-screen flex flex-col items-center justify-center gap-gutter-md px-gutter-lg">
      <h1 className="font-headline text-headline-lg">Signed in</h1>
      <p className="font-body text-body-md text-light-on-surface-variant">Role: {user?.role}</p>
      <Button onClick={logout}>Sign out</Button>
    </div>
  );
}
