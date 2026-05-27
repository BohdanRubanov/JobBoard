"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";

import { getPublicAuthFormErrorMessage } from "@/shared/api/error";
import { Button, Card, Loader } from "@/shared/ui";

import { useVerifyEmailMutation } from "../api/authApi";
import styles from "./VerifyEmailPanel.module.scss";

export function VerifyEmailPanel() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const [verifyEmail, { isLoading }] = useVerifyEmailMutation();
  const [message, setMessage] = useState("");
  const [failed, setFailed] = useState(false);
  const token = searchParams?.get("token") ?? "";

  useEffect(() => {
    if (!token) {
      return;
    }

    verifyEmail({ token })
      .unwrap()
      .then(() => {
        setFailed(false);
        setMessage("Email verified successfully.");
      })
      .catch((error: unknown) => {
        setFailed(true);
        setMessage(getPublicAuthFormErrorMessage(error));
      });
  }, [token, verifyEmail]);

  if (!token) {
    return (
      <Card elevated className={styles.card}>
        <h1>Verification failed</h1>
        <p>Verification token is missing.</p>
        <Button type="button" onClick={() => router.push("/auth/sign-in")}>
          Go to sign in
        </Button>
      </Card>
    );
  }

  return (
    <Card elevated className={styles.card}>
      <h1>Email verification</h1>
      {isLoading && !message ? (
        <Loader label="Checking verification token" />
      ) : (
        <div className={failed ? styles.errorMessage : styles.successMessage}>
          {message || "Your email has been verified successfully."}
        </div>
      )}
      <div className={styles.accountBox}>
        <strong>{failed ? "Verification issue" : "Account ready"}</strong>
        <span>
          {failed ? "Request a new verification email and try again." : "You can now complete your profile and start applying."}
        </span>
      </div>
      <Button type="button" onClick={() => router.push("/auth/sign-in")}>
        Go to dashboard
      </Button>
    </Card>
  );
}
