"use client";

import { Suspense } from "react";

import { AuthCard, AuthPageGate, AuthSplitScreen, SignUpForm } from "@/features/auth/ui";
import { text } from "@/shared/text";
import { Loader } from "@/shared/ui";

export default function SignUpPage() {

  return (
    <AuthPageGate>
      <AuthSplitScreen
        title={text.auth.signUp.heroTitle}
        description={text.auth.signUp.heroDesc}
        benefits={[
          { title: text.auth.signUp.benefit1Title, description: text.auth.signUp.benefit1Desc },
          { title: text.auth.signUp.benefit2Title, description: text.auth.signUp.benefit2Desc },
          { title: text.auth.signUp.benefit3Title, description: text.auth.signUp.benefit3Desc }
        ]}
      >
        <AuthCard title={text.auth.signUp.cardTitle} description={text.auth.signUp.cardDesc}>
          <Suspense fallback={<Loader label={text.auth.loadingSignUp} />}>
            <SignUpForm />
          </Suspense>
        </AuthCard>
      </AuthSplitScreen>
    </AuthPageGate>
  );
}
