import { Suspense } from "react";

import { AuthCard, AuthPageGate, AuthSplitScreen, SignInForm } from "@/features/auth/ui";
import { Loader } from "@/shared/ui";

export default function SignInPage() {
  return (
    <AuthPageGate>
      <AuthSplitScreen
        title="Sign in and keep your career momentum going"
        description="Track applications, save jobs, and apply faster with your complete candidate profile."
        benefits={[
          { title: "14 applications", description: "All activity tracked in one place." },
          { title: "1-click apply", description: "Resume and profile reused automatically." },
          { title: "Trusted employers", description: "Verified startups and growing teams." }
        ]}
      >
        <AuthCard title="Welcome back" description="Use your work email to continue.">
          <Suspense fallback={<Loader label="Loading sign in" />}>
            <SignInForm />
          </Suspense>
        </AuthCard>
      </AuthSplitScreen>
    </AuthPageGate>
  );
}
