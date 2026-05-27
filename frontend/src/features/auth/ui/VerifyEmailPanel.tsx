"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useRef, useState } from "react";

import { useAppDispatch, useAppSelector } from "@/app/store/hooks";
import { useLazyGetCurrentUserQuery } from "@/entities/user/api/usersApi";
import { getPublicAuthFormErrorMessage } from "@/shared/api/error";
import { text } from "@/shared/text";
import { Button, Card, Loader } from "@/shared/ui";

import { useVerifyEmailMutation } from "../api/authApi";
import { getDefaultAuthenticatedPath } from "../lib/routes";
import { setCurrentUser } from "../model/authSlice";
import styles from "./VerifyEmailPanel.module.scss";

export function VerifyEmailPanel() {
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
        setMessage(text.auth.verifyEmail.verified);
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
  }, [accessToken, dispatch, fetchCurrentUser, text.auth.verifyEmail.verified, token, verifyEmail]);

  useEffect(() => {
    if (!accessToken || failed || message !== text.auth.verifyEmail.verified || refreshedUserRef.current) {
      return;
    }

    refreshedUserRef.current = true;
    fetchCurrentUser()
      .unwrap()
      .then((user) => dispatch(setCurrentUser(user)))
      .catch(() => {
        refreshedUserRef.current = false;
      });
  }, [accessToken, dispatch, failed, fetchCurrentUser, message, text.auth.verifyEmail.verified]);

  if (!token) {
    return (
      <Card elevated className={styles.card}>
        <h1>{text.auth.verifyEmail.failed}</h1>
        <p>{text.auth.verifyEmail.tokenMissing}</p>
        <Button type="button" onClick={() => router.push("/auth/sign-in")}>
          {text.auth.verifyEmail.goSignIn}
        </Button>
      </Card>
    );
  }

  return (
    <Card elevated className={styles.card}>
      <h1>{text.auth.verifyEmail.title}</h1>
      {isLoading && !message ? (
        <Loader label={text.auth.verifyEmail.checkingToken} />
      ) : (
        <div className={failed ? styles.errorMessage : styles.successMessage}>
          {message || text.auth.verifyEmail.verified}
        </div>
      )}
      <div className={styles.accountBox}>
        <strong>{failed ? text.auth.verifyEmail.verificationIssue : text.auth.verifyEmail.accountReady}</strong>
        <span>
          {failed ? text.auth.verifyEmail.verificationIssueDesc : text.auth.verifyEmail.accountReadyDesc}
        </span>
      </div>
      <Button
        type="button"
        onClick={() => router.push(currentUser ? getDefaultAuthenticatedPath(currentUser.role) : "/auth/sign-in?notice=email-verified")}
      >
        {currentUser ? text.auth.verifyEmail.goToDashboard : text.auth.verifyEmail.goSignInBtn}
      </Button>
    </Card>
  );
}
