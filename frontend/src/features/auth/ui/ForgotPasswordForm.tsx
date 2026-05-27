"use client";

import { useState, type FormEvent } from "react";

import { getApiErrorDetails, getPublicAuthFormErrorMessage } from "@/shared/api/error";
import { isEmail } from "@/shared/lib/validation";
import { Button, Input } from "@/shared/ui";

import { useForgotPasswordMutation } from "../api/authApi";
import styles from "./AuthForm.module.scss";

export function ForgotPasswordForm() {
  const [forgotPassword, { isLoading }] = useForgotPasswordMutation();
  const [email, setEmail] = useState("");
  const [error, setError] = useState("");
  const [submitError, setSubmitError] = useState("");
  const [success, setSuccess] = useState(false);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSuccess(false);
    setSubmitError("");

    if (!isEmail(email)) {
      setError("Enter a valid email address.");
      return;
    }

    setError("");
    try {
      await forgotPassword({ email }).unwrap();
      setSuccess(true);
    } catch (requestError) {
      setError(getApiErrorDetails(requestError).email ?? "");
      setSubmitError(getPublicAuthFormErrorMessage(requestError));
    }
  }

  return (
    <form className={styles.form} onSubmit={handleSubmit}>
      {success ? (
        <div className={`${styles.message} ${styles.success}`}>
          If the account exists, password reset instructions were sent.
        </div>
      ) : null}
      {submitError ? <div className={`${styles.message} ${styles.error}`}>{submitError}</div> : null}
      <Input
        label="Email"
        name="email"
        type="email"
        autoComplete="email"
        placeholder="maya@jobboard.com"
        value={email}
        error={error}
        onChange={(event) => setEmail(event.target.value)}
      />
      <Button type="submit" loading={isLoading} fullWidth>
        Send reset link
      </Button>
    </form>
  );
}
