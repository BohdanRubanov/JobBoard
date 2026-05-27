import { Suspense } from "react";

import { AuthCard, AuthUtilityScreen, ResetPasswordForm } from "@/features/auth/ui";
import { Loader } from "@/shared/ui";

export default function ResetPasswordPage() {
  return (
    <AuthUtilityScreen>
      <AuthCard title="Reset password" description="Choose a new secure password.">
        <Suspense fallback={<Loader label="Loading reset form" />}>
          <ResetPasswordForm />
        </Suspense>
      </AuthCard>
    </AuthUtilityScreen>
  );
}
