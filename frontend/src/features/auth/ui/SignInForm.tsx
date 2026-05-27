"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { type FormEvent, useState } from "react";

import { useAppDispatch } from "@/app/store/hooks";
import {
  getApiErrorDetails,
  getPublicAuthFormErrorMessage,
} from "@/shared/api/error";
import { text } from "@/shared/text";
import { isEmail, isMinLength, isNonEmpty } from "@/shared/lib/validation";
import { Button, Input } from "@/shared/ui";

import {
  useLoginMutation,
  useVerifyTwoFactorLoginMutation,
} from "../api/authApi";
import { getDefaultAuthenticatedPath } from "../lib/routes";
import { setAuthResult } from "../model/authSlice";
import type { LoginResult } from "../model/types";
import styles from "./AuthForm.module.scss";

type FieldErrors = Partial<Record<"email" | "password", string>>;

function requiresTwoFactor(
  result: LoginResult,
): result is Extract<LoginResult, { requires2FA: true }> {
  return "requires2FA" in result && result.requires2FA;
}

export function SignInForm() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const dispatch = useAppDispatch();
  const [login, { isLoading }] = useLoginMutation();
  const [verifyTwoFactor, verifyState] = useVerifyTwoFactorLoginMutation();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [totpCode, setTotpCode] = useState("");
  const [tempToken, setTempToken] = useState("");
  const [twoFactorUserEmail, setTwoFactorUserEmail] = useState("");
  const [errors, setErrors] = useState<FieldErrors>({});
  const [submitError, setSubmitError] = useState("");
  const notice = searchParams?.get("notice");
  const noticeMessage =
    notice === "password-changed"
      ? text.auth.notices.passwordChanged
      : notice === "logged-out"
        ? text.auth.notices.loggedOut
        : notice === "email-verified"
          ? text.auth.notices.emailVerified
          : "";

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const nextErrors: FieldErrors = {};

    if (!isEmail(email)) {
      nextErrors.email = text.auth.validation.invalidEmail;
    }
    if (!isNonEmpty(password) || !isMinLength(password, 8)) {
      nextErrors.password = text.auth.validation.passwordMinLength;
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
      setSubmitError(text.auth.twoFactor.codeError);
      return;
    }
    try {
      const result = await verifyTwoFactor({
        temp_token: tempToken,
        code: totpCode.trim(),
      }).unwrap();
      dispatch(setAuthResult(result));
      router.push(getDefaultAuthenticatedPath(result.user.role));
    } catch (error) {
      setSubmitError(getPublicAuthFormErrorMessage(error));
    }
  }

  if (tempToken) {
    return (
      <form className={styles.form} onSubmit={handleTwoFactorSubmit}>
        {submitError ? (
          <div className={`${styles.message} ${styles.error}`}>
            {submitError}
          </div>
        ) : null}
        <div className={styles.message}>
          {text.auth.twoFactor.message} {twoFactorUserEmail}.
        </div>
        <Input
          label={text.auth.twoFactor.codeLabel}
          name="totp"
          inputMode="numeric"
          autoComplete="one-time-code"
          placeholder={text.auth.placeholders.totpCode}
          value={totpCode}
          onChange={(event) => setTotpCode(event.target.value)}
        />
        <Button type="submit" loading={verifyState.isLoading} fullWidth>
          {text.auth.twoFactor.verifyBtn}
        </Button>
        <Button
          type="button"
          variant="secondary"
          fullWidth
          onClick={() => setTempToken("")}
        >
          {text.auth.twoFactor.backBtn}
        </Button>
      </form>
    );
  }

  return (
    <form className={styles.form} onSubmit={handleSubmit}>
      {noticeMessage ? (
        <div className={styles.message}>{noticeMessage}</div>
      ) : null}
      {submitError ? (
        <div className={`${styles.message} ${styles.error}`}>{submitError}</div>
      ) : null}
      <Input
        label={text.auth.fields.email}
        name="email"
        type="email"
        autoComplete="email"
        placeholder={text.auth.placeholders.email}
        value={email}
        error={errors.email}
        onChange={(event) => setEmail(event.target.value)}
      />
      <Input
        label={text.auth.fields.password}
        name="password"
        type="password"
        autoComplete="current-password"
        placeholder={text.auth.placeholders.passwordMask}
        value={password}
        error={errors.password}
        onChange={(event) => setPassword(event.target.value)}
      />
      <Button type="submit" loading={isLoading} fullWidth>
        {text.auth.signIn.submit}
      </Button>
      <p className={styles.footer}>
        {text.auth.signIn.noAccount}{" "}
        <Link className={styles.link} href="/auth/sign-up">
          {text.auth.signIn.createOne}
        </Link>
      </p>
    </form>
  );
}

