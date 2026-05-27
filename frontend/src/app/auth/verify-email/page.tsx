import { Suspense } from "react";

import { AuthUtilityScreen, VerifyEmailPanel } from "@/features/auth/ui";
import { text } from "@/shared/text";
import { Loader } from "@/shared/ui";

export default function VerifyEmailPage() {
  return (
    <AuthUtilityScreen>
      <Suspense fallback={<Loader label={text.auth.loadingVerification} />}>
        <VerifyEmailPanel />
      </Suspense>
    </AuthUtilityScreen>
  );
}
