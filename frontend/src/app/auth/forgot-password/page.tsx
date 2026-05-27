import { AuthCard, AuthUtilityScreen, ForgotPasswordForm } from "@/features/auth/ui";

export default function ForgotPasswordPage() {
  return (
    <AuthUtilityScreen>
      <AuthCard title="Forgot password" description="Enter your email and we’ll send a reset link.">
        <ForgotPasswordForm />
      </AuthCard>
    </AuthUtilityScreen>
  );
}
