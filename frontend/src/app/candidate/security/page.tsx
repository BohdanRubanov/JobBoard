"use client";

import Image from "next/image";
import { useRouter } from "next/navigation";
import { useState } from "react";

import {
  useChangePasswordMutation,
  useDisableTwoFactorMutation,
  useEnableTwoFactorMutation,
  useGetSessionsQuery,
  useGetTwoFactorStatusQuery,
  useRevokeOtherSessionsMutation,
  useRevokeSessionMutation,
  useSetupTwoFactorMutation,
  type Session
} from "@/entities/security/api/securityApi";
import { useAppDispatch } from "@/app/store/hooks";
import { clearCredentials } from "@/features/auth/model/authSlice";
import { baseApi } from "@/shared/api/baseApi";
import { getApiErrorMessage } from "@/shared/api/error";
import { designAssets, wideIllustrationSize } from "@/shared/config/designAssets";
import { Button, ErrorState, Skeleton } from "@/shared/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

import styles from "./SecurityPage.module.scss";

function formatDate(isoDate: string): string {
  try {
    return new Date(isoDate).toLocaleDateString("en-US", { year: "numeric", month: "short", day: "numeric", hour: "2-digit", minute: "2-digit" });
  } catch {
    return isoDate;
  }
}

function ChangePasswordForm() {
  const router = useRouter();
  const dispatch = useAppDispatch();
  const [changePassword, changeState] = useChangePasswordMutation();
  const [form, setForm] = useState({ current_password: "", new_password: "", confirm_password: "" });
  const [success, setSuccess] = useState("");
  const [error, setError] = useState("");

  function handleChange(key: keyof typeof form) {
    return (e: React.ChangeEvent<HTMLInputElement>) => setForm((prev) => ({ ...prev, [key]: e.target.value }));
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setSuccess("");

    if (form.new_password !== form.confirm_password) {
      setError("New passwords do not match.");
      return;
    }

    if (form.new_password.length < 8) {
      setError("New password must be at least 8 characters.");
      return;
    }

    try {
      await changePassword({ current_password: form.current_password, new_password: form.new_password }).unwrap();
      setSuccess("Password changed successfully. Please sign in again with your new password.");
      setForm({ current_password: "", new_password: "", confirm_password: "" });
      window.setTimeout(() => {
        dispatch(clearCredentials());
        dispatch(baseApi.util.resetApiState());
        router.replace("/auth/sign-in?notice=password-changed");
      }, 900);
    } catch (err) {
      setError(getApiErrorMessage(err));
    }
  }

  return (
    <section className={styles.section}>
      <h2>Change password</h2>
      {success ? <div className={styles.successNotice}>{success}</div> : null}
      {error ? <div className={styles.errorNotice}>{error}</div> : null}
      <form onSubmit={handleSubmit} className={styles.form}>
        <div className={styles.field}>
          <label htmlFor="current_password">Current password</label>
          <input
            id="current_password"
            type="password"
            value={form.current_password}
            onChange={handleChange("current_password")}
            required
            autoComplete="current-password"
          />
        </div>
        <div className={styles.field}>
          <label htmlFor="new_password">New password</label>
          <input
            id="new_password"
            type="password"
            value={form.new_password}
            onChange={handleChange("new_password")}
            required
            minLength={8}
            autoComplete="new-password"
          />
        </div>
        <div className={styles.field}>
          <label htmlFor="confirm_password">Confirm new password</label>
          <input
            id="confirm_password"
            type="password"
            value={form.confirm_password}
            onChange={handleChange("confirm_password")}
            required
            autoComplete="new-password"
          />
        </div>
        <Button type="submit" loading={changeState.isLoading}>
          Change password
        </Button>
      </form>
    </section>
  );
}

function SessionCard({ session, onRevoke, isRevoking }: { session: Session; onRevoke: (id: string) => void; isRevoking: boolean }) {
  return (
    <div className={`${styles.sessionCard} ${session.is_current ? styles.currentSession : ""}`}>
      <div className={styles.sessionInfo}>
        <span className={styles.sessionAgent}>{session.user_agent || "Unknown device"}</span>
        <span className={styles.sessionMeta}>IP: {session.ip_address || "Unknown"}</span>
        {session.last_used_at ? (
          <span className={styles.sessionMeta}>Last active: {formatDate(session.last_used_at)}</span>
        ) : null}
        <span className={styles.sessionMeta}>Created: {formatDate(session.created_at)}</span>
        <span className={styles.sessionMeta}>Expires: {formatDate(session.expires_at)}</span>
      </div>
      <div className={styles.sessionActions}>
        {session.is_current ? (
          <span className={styles.currentBadge}>Current session</span>
        ) : (
          <Button
            type="button"
            variant="danger"
            size="sm"
            loading={isRevoking}
            onClick={() => onRevoke(session.id)}
          >
            Revoke
          </Button>
        )}
      </div>
    </div>
  );
}

function SessionsList() {
  const { data: sessions, isLoading, error, refetch } = useGetSessionsQuery();
  const [revokeSession, revokeState] = useRevokeSessionMutation();
  const [revokeOthers, revokeOthersState] = useRevokeOtherSessionsMutation();
  const [actionError, setActionError] = useState("");
  const [actionSuccess, setActionSuccess] = useState("");

  async function handleRevoke(id: string) {
    setActionError("");
    setActionSuccess("");
    try {
      await revokeSession(id).unwrap();
      setActionSuccess("Session revoked.");
    } catch (err) {
      setActionError(getApiErrorMessage(err));
    }
  }

  async function handleRevokeOthers() {
    setActionError("");
    setActionSuccess("");
    try {
      await revokeOthers().unwrap();
      setActionSuccess("All other sessions revoked.");
    } catch (err) {
      setActionError(getApiErrorMessage(err));
    }
  }

  if (isLoading) {
    return <Skeleton rows={4} />;
  }

  if (error) {
    return <ErrorState message={getApiErrorMessage(error)} action={<Button onClick={() => refetch()}>Retry</Button>} />;
  }

  const otherSessions = sessions?.filter((s) => !s.is_current) ?? [];

  return (
    <section className={styles.section}>
      <div className={styles.sectionHeader}>
        <h2>Active sessions</h2>
        {otherSessions.length > 0 ? (
          <Button
            type="button"
            variant="danger"
            size="sm"
            loading={revokeOthersState.isLoading}
            onClick={handleRevokeOthers}
          >
            Revoke all other sessions
          </Button>
        ) : null}
      </div>

      {actionError ? <div className={styles.errorNotice}>{actionError}</div> : null}
      {actionSuccess ? <div className={styles.successNotice}>{actionSuccess}</div> : null}

      <div className={styles.sessionsList}>
        {sessions && sessions.length > 0 ? (
          sessions.map((session) => (
            <SessionCard
              key={session.id}
              session={session}
              onRevoke={handleRevoke}
              isRevoking={revokeState.isLoading}
            />
          ))
        ) : (
          <p className={styles.noSessions}>No sessions found.</p>
        )}
      </div>
    </section>
  );
}

function TwoFactorPanel() {
  const { data: status, isLoading, error, refetch } = useGetTwoFactorStatusQuery();
  const [setupTwoFactor, setupState] = useSetupTwoFactorMutation();
  const [enableTwoFactor, enableState] = useEnableTwoFactorMutation();
  const [disableTwoFactor, disableState] = useDisableTwoFactorMutation();
  const [setup, setSetup] = useState<{ otpauth_url: string; secret: string } | null>(null);
  const [code, setCode] = useState("");
  const [disableCode, setDisableCode] = useState("");
  const [notice, setNotice] = useState("");
  const [actionError, setActionError] = useState("");

  async function handleSetup() {
    setActionError("");
    setNotice("");
    try {
      const result = await setupTwoFactor().unwrap();
      setSetup(result);
      setCode("");
    } catch (err) {
      setActionError(getApiErrorMessage(err));
    }
  }

  async function handleEnable() {
    setActionError("");
    setNotice("");
    try {
      await enableTwoFactor({ code: code.trim() }).unwrap();
      setSetup(null);
      setCode("");
      setNotice("Two-factor authentication enabled.");
    } catch (err) {
      setActionError(getApiErrorMessage(err));
    }
  }

  async function handleDisable() {
    setActionError("");
    setNotice("");
    try {
      await disableTwoFactor({ code: disableCode.trim() }).unwrap();
      setDisableCode("");
      setNotice("Two-factor authentication disabled.");
    } catch (err) {
      setActionError(getApiErrorMessage(err));
    }
  }

  if (isLoading) {
    return <Skeleton rows={3} />;
  }

  if (error) {
    return <ErrorState message={getApiErrorMessage(error)} action={<Button onClick={() => refetch()}>Retry</Button>} />;
  }

  const qrSrc = setup ? `https://api.qrserver.com/v1/create-qr-code/?size=180x180&data=${encodeURIComponent(setup.otpauth_url)}` : "";

  return (
    <section className={styles.section}>
      <div className={styles.sectionHeader}>
        <div>
          <h2>Two-factor authentication</h2>
          <p className={styles.helperText}>
            Status: <strong>{status?.enabled ? "Enabled" : "Disabled"}</strong>
            {status?.enabled_at ? ` since ${formatDate(status.enabled_at)}` : ""}
          </p>
        </div>
        {!status?.enabled ? (
          <Button type="button" loading={setupState.isLoading} onClick={handleSetup}>
            Set up 2FA
          </Button>
        ) : null}
      </div>

      {notice ? <div className={styles.successNotice}>{notice}</div> : null}
      {actionError ? <div className={styles.errorNotice}>{actionError}</div> : null}

      {setup ? (
        <div className={styles.twoFaBlock}>
          <div className={styles.qrBox} role="img" aria-label="Two-factor setup QR code" style={{ backgroundImage: `url("${qrSrc}")` }} />
          <div className={styles.twoFaSetup}>
            <p>Scan the QR code with an authenticator app, or enter this manual key:</p>
            <code>{setup.secret}</code>
            <div className={styles.inlineCodeForm}>
              <input
                value={code}
                onChange={(event) => setCode(event.target.value)}
                inputMode="numeric"
                maxLength={6}
                placeholder="123456"
              />
              <Button type="button" loading={enableState.isLoading} onClick={handleEnable}>
                Enable 2FA
              </Button>
            </div>
          </div>
        </div>
      ) : null}

      {status?.enabled ? (
        <div className={styles.inlineCodeForm}>
          <input
            value={disableCode}
            onChange={(event) => setDisableCode(event.target.value)}
            inputMode="numeric"
            maxLength={6}
            placeholder="Current 2FA code"
          />
          <Button type="button" variant="danger" loading={disableState.isLoading} onClick={handleDisable}>
            Disable 2FA
          </Button>
        </div>
      ) : null}
    </section>
  );
}

export default function CandidateSecurityPage() {
  return (
    <>
      <DashboardPageHeading title="Security" subtitle="Manage your password and active sessions." />
      <div className={styles.stack}>
        <section className={styles.securityHero}>
          <div>
            <span>Account protection</span>
            <h2>Keep sessions, passwords, and 2FA under control.</h2>
            <p>Review active devices, rotate credentials, and add another verification step without leaving your workspace.</p>
          </div>
          <Image
            src={designAssets.securityCenter}
            alt="Security dashboard illustration"
            width={wideIllustrationSize.width}
            height={wideIllustrationSize.height}
          />
        </section>
        <ChangePasswordForm />
        <SessionsList />
        <TwoFactorPanel />
      </div>
    </>
  );
}
