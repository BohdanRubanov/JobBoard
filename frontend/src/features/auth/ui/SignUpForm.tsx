"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { type FormEvent, useState } from "react";

import { useAppDispatch } from "@/app/store/hooks";
import type { UserRole } from "@/entities/user/model/types";
import {
  getApiErrorDetails,
  getPublicAuthFormErrorMessage,
} from "@/shared/api/error";
import { useT } from "@/shared/i18n";
import {
  hasDigit,
  hasLetter,
  isAllowedRole,
  isEmail,
  isMinLength,
  isNonEmpty,
} from "@/shared/lib/validation";
import { Button, Input, Select } from "@/shared/ui";

import { useRegisterMutation } from "../api/authApi";
import { getDefaultAuthenticatedPath } from "../lib/routes";
import { setAuthResult } from "../model/authSlice";
import styles from "./AuthForm.module.scss";

type FieldName =
  | "role"
  | "email"
  | "password"
  | "confirm_password"
  | "first_name"
  | "last_name"
  | "company_name";
type FieldErrors = Partial<Record<FieldName, string>>;

export function SignUpForm() {
  const t = useT();
  const router = useRouter();
  const searchParams = useSearchParams();
  const dispatch = useAppDispatch();
  const [registerUser, { isLoading }] = useRegisterMutation();
  const defaultRole =
    searchParams?.get("role") === "recruiter" ? "recruiter" : "candidate";
  const [role, setRole] = useState<UserRole>(defaultRole);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [firstName, setFirstName] = useState("");
  const [lastName, setLastName] = useState("");
  const [companyName, setCompanyName] = useState("");
  const [errors, setErrors] = useState<FieldErrors>({});
  const [submitError, setSubmitError] = useState("");

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const nextErrors: FieldErrors = {};

    if (!isAllowedRole(role)) {
      nextErrors.role = t.auth.validation.chooseRole;
    }
    if (!isEmail(email)) {
      nextErrors.email = t.auth.validation.invalidEmail;
    }
    if (!isNonEmpty(password)) {
      nextErrors.password = t.auth.validation.passwordRequired;
    } else if (!isMinLength(password, 8)) {
      nextErrors.password = t.auth.validation.passwordMinLength;
    } else if (!hasLetter(password)) {
      nextErrors.password = t.auth.validation.passwordNeedsLetter;
    } else if (!hasDigit(password)) {
      nextErrors.password = t.auth.validation.passwordNeedsNumber;
    }
    if (!isNonEmpty(confirmPassword)) {
      nextErrors.confirm_password = t.auth.validation.confirmPasswordRequired;
    } else if (confirmPassword !== password) {
      nextErrors.confirm_password = t.auth.validation.passwordsMustMatch;
    }
    if (!isNonEmpty(firstName)) {
      nextErrors.first_name = t.auth.validation.firstNameRequired;
    }
    if (!isNonEmpty(lastName)) {
      nextErrors.last_name = t.auth.validation.lastNameRequired;
    }
    if (role === "recruiter" && !isNonEmpty(companyName)) {
      nextErrors.company_name = t.auth.validation.companyNameRequired;
    }

    setErrors(nextErrors);
    setSubmitError("");
    if (Object.keys(nextErrors).length > 0) {
      return;
    }

    try {
      const result = await registerUser({
        role,
        email,
        password,
        first_name: firstName,
        last_name: lastName,
        company_name: role === "recruiter" ? companyName : undefined,
      }).unwrap();
      dispatch(setAuthResult(result));
      router.push(getDefaultAuthenticatedPath(result.user.role));
    } catch (error) {
      setErrors((current) => ({ ...current, ...getApiErrorDetails(error) }));
      setSubmitError(getPublicAuthFormErrorMessage(error));
    }
  }

  return (
    <form className={styles.form} onSubmit={handleSubmit}>
      {submitError ? (
        <div className={`${styles.message} ${styles.error}`}>{submitError}</div>
      ) : null}
      <div className={styles.grid}>
        <Input
          label={t.auth.fields.firstName}
          name="first_name"
          placeholder={t.auth.placeholders.firstName}
          value={firstName}
          error={errors.first_name}
          onChange={(event) => setFirstName(event.target.value)}
        />
        <Input
          label={t.auth.fields.lastName}
          name="last_name"
          placeholder={t.auth.placeholders.lastName}
          value={lastName}
          error={errors.last_name}
          onChange={(event) => setLastName(event.target.value)}
        />
      </div>
      <Input
        label={t.auth.fields.email}
        name="email"
        type="email"
        autoComplete="email"
        placeholder={t.auth.placeholders.email}
        value={email}
        error={errors.email}
        onChange={(event) => setEmail(event.target.value)}
      />
      <div className={styles.grid}>
        <Input
          label={t.auth.fields.password}
          name="password"
          type="password"
          autoComplete="new-password"
          placeholder={t.auth.placeholders.createPassword}
          value={password}
          error={errors.password}
          onChange={(event) => setPassword(event.target.value)}
        />
        <Input
          label={t.auth.fields.confirmPassword}
          name="confirm_password"
          type="password"
          autoComplete="new-password"
          placeholder={t.auth.placeholders.confirmPassword}
          value={confirmPassword}
          error={errors.confirm_password}
          onChange={(event) => setConfirmPassword(event.target.value)}
        />
      </div>
      <Select
        label={t.auth.fields.role}
        name="role"
        value={role}
        error={errors.role}
        onChange={(event) => setRole(event.target.value as UserRole)}
        options={[
          { value: "candidate", label: t.auth.roles.candidate },
          { value: "recruiter", label: t.auth.roles.recruiter },
        ]}
      />
      {role === "recruiter" ? (
        <Input
          label={t.auth.fields.companyName}
          name="company_name"
          placeholder={t.auth.placeholders.companyName}
          value={companyName}
          error={errors.company_name}
          onChange={(event) => setCompanyName(event.target.value)}
        />
      ) : null}
      <div className={`${styles.message} ${styles.warning}`}>
        {t.auth.signUp.passwordHint}
      </div>
      <Button type="submit" loading={isLoading} fullWidth>
        {t.auth.signUp.submit}
      </Button>
      <p className={styles.footer}>
        {t.auth.signUp.alreadyHave}{" "}
        <Link className={styles.link} href="/auth/sign-in">
          {t.auth.signUp.signInLink}
        </Link>
      </p>
    </form>
  );
}
