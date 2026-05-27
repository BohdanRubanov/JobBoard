"use client";

import Link from "next/link";
import Script from "next/script";
import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useRef, useState, type FormEvent } from "react";

import { useAppDispatch } from "@/app/store/hooks";
import { getApiErrorDetails, getPublicAuthFormErrorMessage } from "@/shared/api/error";
import { getGoogleClientId } from "@/shared/config/env";
import { isEmail, isMinLength, isNonEmpty } from "@/shared/lib/validation";
import { Button, Input } from "@/shared/ui";

import { useGoogleAuthMutation, useLoginMutation, useVerifyTwoFactorLoginMutation } from "../api/authApi";
import { getDefaultAuthenticatedPath } from "../lib/routes";
import { setAuthResult } from "../model/authSlice";
import type { LoginResult } from "../model/types";
import styles from "./AuthForm.module.scss";

type FieldErrors = Partial<Record<"email" | "password", string>>;

type GoogleCredentialResponse = {
  credential?: string;
};

type GoogleAccounts = {
  accounts?: {
    id?: {
      initialize: (options: { client_id: string; callback: (response: GoogleCredentialResponse) => void }) => void;
      renderButton: (element: HTMLElement, options: { theme: string; size: string; width?: number }) => void;
    };
  };
};

declare global {
  interface Window {
    google?: GoogleAccounts;
  }
}

function requiresTwoFactor(result: LoginResult): result is Extract<LoginResult, { requires2FA: true }> {
  return "requires2FA" in result && result.requires2FA;
}

export function SignInForm() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const dispatch = useAppDispatch();
  const [login, { isLoading }] = useLoginMutation();
  const [googleAuth, googleState] = useGoogleAuthMutation();
  const [verifyTwoFactor, verifyState] = useVerifyTwoFactorLoginMutation();
  const googleButtonRef = useRef<HTMLDivElement | null>(null);
  const googleClientId = getGoogleClientId();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [totpCode, setTotpCode] = useState("");
  const [tempToken, setTempToken] = useState("");
  const [twoFactorUserEmail, setTwoFactorUserEmail] = useState("");
  const [googleScriptReady, setGoogleScriptReady] = useState(false);
  const [errors, setErrors] = useState<FieldErrors>({});
  const [submitError, setSubmitError] = useState("");
  const notice = searchParams?.get("notice");
  const noticeMessage =
    notice === "password-changed"
      ? "Password changed successfully. Sign in again with your new password."
      : notice === "logged-out"
        ? "You have been logged out from this device."
        : "";

  useEffect(() => {
    if (!googleClientId || !googleScriptReady || !googleButtonRef.current || !window.google?.accounts?.id) {
      return;
    }
    googleButtonRef.current.innerHTML = "";
    window.google.accounts.id.initialize({
      client_id: googleClientId,
      callback: (response) => {
        if (!response.credential) {
          setSubmitError("Google did not return a credential.");
          return;
        }
        setSubmitError("");
        googleAuth({ credential: response.credential })
          .unwrap()
          .then((result) => {
            dispatch(setAuthResult(result));
            router.push(getDefaultAuthenticatedPath(result.user.role));
          })
          .catch((error: unknown) => {
            setSubmitError(getPublicAuthFormErrorMessage(error));
          });
      }
    });
    window.google.accounts.id.renderButton(googleButtonRef.current, { theme: "outline", size: "large", width: 360 });
  }, [dispatch, googleAuth, googleClientId, googleScriptReady, router]);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const nextErrors: FieldErrors = {};

    if (!isEmail(email)) {
      nextErrors.email = "Enter a valid email address.";
    }
    if (!isNonEmpty(password) || !isMinLength(password, 8)) {
      nextErrors.password = "Password must be at least 8 characters.";
    }

    setErrors(nextErrors);
    setSubmitError("");
    if (Object.keys(nextErrors).length > 0) {
      return;
    }

    try {
      const result = await login({ email, password }).unwrap();
      if (requiresTwoFactor(result)) {
        setTempToken(result.tempToken);
        setTwoFactorUserEmail(result.user.email);
        setTotpCode("");
        return;
      }
      dispatch(setAuthResult(result));
      router.push(getDefaultAuthenticatedPath(result.user.role));
    } catch (error) {
      setErrors((current) => ({ ...current, ...getApiErrorDetails(error) }));
      setSubmitError(getPublicAuthFormErrorMessage(error));
    }
  }

  async function handleTwoFactorSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSubmitError("");
    if (!/^\d{6}$/.test(totpCode.trim())) {
      setSubmitError("Enter the 6-digit authentication code.");
      return;
    }
    try {
      const result = await verifyTwoFactor({ temp_token: tempToken, code: totpCode.trim() }).unwrap();
      dispatch(setAuthResult(result));
      router.push(getDefaultAuthenticatedPath(result.user.role));
    } catch (error) {
      setSubmitError(getPublicAuthFormErrorMessage(error));
    }
  }

  if (tempToken) {
    return (
      <form className={styles.form} onSubmit={handleTwoFactorSubmit}>
        {submitError ? <div className={`${styles.message} ${styles.error}`}>{submitError}</div> : null}
        <div className={styles.message}>Two-factor authentication is enabled for {twoFactorUserEmail}.</div>
        <Input
          label="Authentication code"
          name="totp"
          inputMode="numeric"
          autoComplete="one-time-code"
          placeholder="123456"
          value={totpCode}
          onChange={(event) => setTotpCode(event.target.value)}
        />
        <Button type="submit" loading={verifyState.isLoading} fullWidth>
          Verify and sign in
        </Button>
        <Button type="button" variant="secondary" fullWidth onClick={() => setTempToken("")}>
          Back to password
        </Button>
      </form>
    );
  }

  return (
    <form className={styles.form} onSubmit={handleSubmit}>
      {googleClientId ? <Script src="https://accounts.google.com/gsi/client" async defer onLoad={() => setGoogleScriptReady(true)} /> : null}
      {noticeMessage ? <div className={styles.message}>{noticeMessage}</div> : null}
      {submitError ? <div className={`${styles.message} ${styles.error}`}>{submitError}</div> : null}
      <Input
        label="Email"
        name="email"
        type="email"
        autoComplete="email"
        placeholder="maya@jobboard.com"
        value={email}
        error={errors.email}
        onChange={(event) => setEmail(event.target.value)}
      />
      <Input
        label="Password"
        name="password"
        type="password"
        autoComplete="current-password"
        placeholder="••••••••••"
        value={password}
        error={errors.password}
        onChange={(event) => setPassword(event.target.value)}
      />
      <div className={styles.row}>
        <span className={styles.remember}>Remember this device</span>
        <Link className={styles.link} href="/auth/forgot-password">
          Forgot password?
        </Link>
      </div>
      <Button type="submit" loading={isLoading} fullWidth>
        Sign in
      </Button>
      {googleClientId ? (
        <div className={styles.googleButtonWrap} ref={googleButtonRef} aria-busy={googleState.isLoading} />
      ) : (
        <button className={styles.oauthButton} type="button" disabled>
          Continue with Google{process.env.NODE_ENV === "development" ? " (set NEXT_PUBLIC_GOOGLE_CLIENT_ID)" : ""}
        </button>
      )}
      <p className={styles.footer}>
        Don&apos;t have an account?{" "}
        <Link className={styles.link} href="/auth/sign-up">
          Create one
        </Link>
      </p>
    </form>
  );
}
