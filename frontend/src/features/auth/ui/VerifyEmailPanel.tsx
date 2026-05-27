"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useRef, useState } from "react";

import { useAppDispatch, useAppSelector } from "@/app/store/hooks";
import { useLazyGetCurrentUserQuery } from "@/entities/user/api/usersApi";
import { getPublicAuthFormErrorMessage } from "@/shared/api/error";
import { useT } from "@/shared/i18n";
import { Button, Card, Loader } from "@/shared/ui";

import { useVerifyEmailMutation } from "../api/authApi";
import { getDefaultAuthenticatedPath } from "../lib/routes";
import { setCurrentUser } from "../model/authSlice";
import styles from "./VerifyEmailPanel.module.scss";

export function VerifyEmailPanel() {
  const t = useT();
  const router = useRouter();
  const searchParams = useSearchParams();
  const dispatch = useAppDispatch();
  const accessToken = useAppSelector((state) => state.auth.accessToken);
  const currentUser = useAppSelector((state) => state.auth.currentUser);
  const [verifyEmail, { isLoading }] = useVerifyEmailMutation();
  const [fetchCurrentUser] = useLazyGetCurrentUserQuery();
  const [message, setMessage] = useState("");
  const [failed, setFailed] = useState(false);
  const verifiedTokenRef = useRef("");
  const refreshedUserRef = useRef(false);
  const token = searchParams?.get("token") ?? "";

  useEffect(() => {
    if (!token || verifiedTokenRef.current === token) {
      return;
    }

    verifiedTokenRef.current = token;
    verifyEmail({ token })
      .unwrap()
      .then(() => {
        setFailed(false);
        setMessage(t.auth.verifyEmail.verified);
        if (accessToken) {
          refreshedUserRef.current = true;
          fetchCurrentUser()
            .unwrap()
            .then((user) => dispatch(setCurrentUser(user)))
            .catch(() => {
              refreshedUserRef.current = false;
            });
        }
      })
      .catch((error: unknown) => {
        setFailed(true);
        setMessage(getPublicAuthFormErrorMessage(error));
      });
  }, [accessToken, dispatch, fetchCurrentUser, t.auth.verifyEmail.verified, token, verifyEmail]);

  useEffect(() => {
    if (!accessToken || failed || message !== t.auth.verifyEmail.verified || refreshedUserRef.current) {
      return;
    }

    refreshedUserRef.current = true;
    fetchCurrentUser()
      .unwrap()
      .then((user) => dispatch(setCurrentUser(user)))
      .catch(() => {
        refreshedUserRef.current = false;
      });
  }, [accessToken, dispatch, failed, fetchCurrentUser, message, t.auth.verifyEmail.verified]);

  if (!token) {
    return (
      <Card elevated className={styles.card}>
        <h1>{t.auth.verifyEmail.failed}</h1>
        <p>{t.auth.verifyEmail.tokenMissing}</p>
        <Button type="button" onClick={() => router.push("/auth/sign-in")}>
          {t.auth.verifyEmail.goSignIn}
        </Button>
      </Card>
    );
  }

  return (
    <Card elevated className={styles.card}>
      <h1>{t.auth.verifyEmail.title}</h1>
      {isLoading && !message ? (
        <Loader label={t.auth.verifyEmail.checkingToken} />
      ) : (
        <div className={failed ? styles.errorMessage : styles.successMessage}>
          {message || t.auth.verifyEmail.verified}
        </div>
      )}
      <div className={styles.accountBox}>
        <strong>{failed ? t.auth.verifyEmail.verificationIssue : t.auth.verifyEmail.accountReady}</strong>
        <span>
          {failed ? t.auth.verifyEmail.verificationIssueDesc : t.auth.verifyEmail.accountReadyDesc}
        </span>
      </div>
      <Button
        type="button"
        onClick={() => router.push(currentUser ? getDefaultAuthenticatedPath(currentUser.role) : "/auth/sign-in?notice=email-verified")}
      >
        {currentUser ? t.auth.verifyEmail.goToDashboard : t.auth.verifyEmail.goSignInBtn}
      </Button>
    </Card>
  );
}
