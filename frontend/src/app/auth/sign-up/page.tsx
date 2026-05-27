"use client";

import { Suspense } from "react";

import { AuthCard, AuthPageGate, AuthSplitScreen, SignUpForm } from "@/features/auth/ui";
import { useT } from "@/shared/i18n";
import { Loader } from "@/shared/ui";

export default function SignUpPage() {
  const t = useT();

  return (
    <AuthPageGate>
      <AuthSplitScreen
        title={t.auth.signUp.heroTitle}
        description={t.auth.signUp.heroDesc}
        benefits={[
          { title: t.auth.signUp.benefit1Title, description: t.auth.signUp.benefit1Desc },
          { title: t.auth.signUp.benefit2Title, description: t.auth.signUp.benefit2Desc },
          { title: t.auth.signUp.benefit3Title, description: t.auth.signUp.benefit3Desc }
        ]}
      >
        <AuthCard title={t.auth.signUp.cardTitle} description={t.auth.signUp.cardDesc}>
          <Suspense fallback={<Loader label={t.auth.loadingSignUp} />}>
            <SignUpForm />
          </Suspense>
        </AuthCard>
      </AuthSplitScreen>
    </AuthPageGate>
  );
}
