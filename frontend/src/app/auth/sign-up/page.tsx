import { Suspense } from "react";

import { AuthCard, AuthPageGate, AuthSplitScreen, SignUpForm } from "@/features/auth/ui";
import { Loader } from "@/shared/ui";

export default function SignUpPage() {
  return (
    <AuthPageGate>
      <AuthSplitScreen
        title="Create your account and start applying faster"
        description="Build a trusted profile once, then use it across every application."
        benefits={[
          { title: "Saved jobs", description: "Keep interesting roles organized." },
          { title: "Resume profile", description: "Reuse your details across applications." },
          { title: "Application tracking", description: "Follow each role from one place." }
        ]}
      >
        <AuthCard title="Create account" description="Join as a candidate or employer.">
          <Suspense fallback={<Loader label="Loading sign up" />}>
            <SignUpForm />
          </Suspense>
        </AuthCard>
      </AuthSplitScreen>
    </AuthPageGate>
  );
}
