"use client";

import { Suspense } from "react";

import { AuthCard, AuthPageGate, AuthSplitScreen, SignInForm } from "@/features/auth/ui";
import { useT } from "@/shared/i18n";
import { Loader } from "@/shared/ui";

export default function SignInPage() {
  const t = useT();

  return (
    <AuthPageGate>
      <AuthSplitScreen
        title={t.auth.signIn.heroTitle}
        description={t.auth.signIn.heroDesc}
        benefits={[
          { title: t.auth.signIn.benefit1Title, description: t.auth.signIn.benefit1Desc },
          { title: t.auth.signIn.benefit2Title, description: t.auth.signIn.benefit2Desc },
          { title: t.auth.signIn.benefit3Title, description: t.auth.signIn.benefit3Desc }
        ]}
      >
        <AuthCard title={t.auth.signIn.cardTitle} description={t.auth.signIn.cardDesc}>
          <Suspense fallback={<Loader label={t.auth.loadingSignIn} />}>
            <SignInForm />
          </Suspense>
        </AuthCard>
      </AuthSplitScreen>
    </AuthPageGate>
  );
}
