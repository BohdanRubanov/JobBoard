"use client";

import { useSearchParams } from "next/navigation";
import { useState, type FormEvent } from "react";

import { getApiErrorDetails, getPublicAuthFormErrorMessage } from "@/shared/api/error";
import { isMinLength, isNonEmpty } from "@/shared/lib/validation";
import { Button, Input } from "@/shared/ui";

import { useResetPasswordMutation } from "../api/authApi";
import styles from "./AuthForm.module.scss";

type FieldErrors = Partial<Record<"token" | "new_password" | "confirm_password", string>>;

export function ResetPasswordForm() {
  const searchParams = useSearchParams();
  const [resetPassword, { isLoading }] = useResetPasswordMutation();
  const [token, setToken] = useState(searchParams?.get("token") ?? "");
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [errors, setErrors] = useState<FieldErrors>({});
  const [submitError, setSubmitError] = useState("");
  const [success, setSuccess] = useState(false);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const nextErrors: FieldErrors = {};

    if (!isNonEmpty(token)) {
      nextErrors.token = "Reset token is required.";
    }
    if (!isMinLength(newPassword, 8)) {
      nextErrors.new_password = "Password must be at least 8 characters.";
    }
    if (newPassword !== confirmPassword) {
      nextErrors.confirm_password = "Passwords must match.";
    }

    setErrors(nextErrors);
    setSubmitError("");
    setSuccess(false);
    if (Object.keys(nextErrors).length > 0) {
      return;
    }

    try {
      await resetPassword({ token, new_password: newPassword }).unwrap();
      setSuccess(true);
    } catch (error) {
      setErrors((current) => ({ ...current, ...getApiErrorDetails(error) }));
      setSubmitError(getPublicAuthFormErrorMessage(error));
    }
  }

  return (
    <form className={styles.form} onSubmit={handleSubmit}>
      {success ? <div className={`${styles.message} ${styles.success}`}>Password reset successfully.</div> : null}
      {submitError ? <div className={`${styles.message} ${styles.error}`}>{submitError}</div> : null}
      <Input
        label="Reset token"
        name="token"
        value={token}
        error={errors.token}
        onChange={(event) => setToken(event.target.value)}
      />
      <Input
        label="New password"
        name="new_password"
        type="password"
        autoComplete="new-password"
        placeholder="New password"
        value={newPassword}
        error={errors.new_password}
        onChange={(event) => setNewPassword(event.target.value)}
      />
      <Input
        label="Confirm password"
        name="confirm_password"
        type="password"
        autoComplete="new-password"
        placeholder="Confirm password"
        value={confirmPassword}
        error={errors.confirm_password}
        onChange={(event) => setConfirmPassword(event.target.value)}
      />
      <Button type="submit" loading={isLoading} fullWidth>
        Update password
      </Button>
    </form>
  );
}
