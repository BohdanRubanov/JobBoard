"use client";

import { Suspense } from "react";

import { AuthCard, AuthPageGate, AuthSplitScreen, SignInForm } from "@/features/auth/ui";
import { text } from "@/shared/text";
import { Loader } from "@/shared/ui";

export default function SignInPage() {

  return (
    <AuthPageGate>
      <AuthSplitScreen
        title={text.auth.signIn.heroTitle}
        description={text.auth.signIn.heroDesc}
        benefits={[
          { title: text.auth.signIn.benefit1Title, description: text.auth.signIn.benefit1Desc },
          { title: text.auth.signIn.benefit2Title, description: text.auth.signIn.benefit2Desc },
          { title: text.auth.signIn.benefit3Title, description: text.auth.signIn.benefit3Desc }
        ]}
      >
        <AuthCard title={text.auth.signIn.cardTitle} description={text.auth.signIn.cardDesc}>
          <Suspense fallback={<Loader label={text.auth.loadingSignIn} />}>
            <SignInForm />
          </Suspense>
        </AuthCard>
      </AuthSplitScreen>
    </AuthPageGate>
  );
}
