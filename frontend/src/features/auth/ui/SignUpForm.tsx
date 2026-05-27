"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useState, type FormEvent } from "react";

import { useAppDispatch } from "@/app/store/hooks";
import type { UserRole } from "@/entities/user/model/types";
import { getApiErrorDetails, getPublicAuthFormErrorMessage } from "@/shared/api/error";
import { hasDigit, hasLetter, isAllowedRole, isEmail, isMinLength, isNonEmpty } from "@/shared/lib/validation";
import { Button, Input, Select } from "@/shared/ui";

import { useRegisterMutation } from "../api/authApi";
import { getDefaultAuthenticatedPath } from "../lib/routes";
import { setAuthResult } from "../model/authSlice";
import styles from "./AuthForm.module.scss";

type FieldName = "role" | "email" | "password" | "confirm_password" | "first_name" | "last_name" | "company_name";
type FieldErrors = Partial<Record<FieldName, string>>;

export function SignUpForm() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const dispatch = useAppDispatch();
  const [registerUser, { isLoading }] = useRegisterMutation();
  const defaultRole = searchParams?.get("role") === "recruiter" ? "recruiter" : "candidate";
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
      nextErrors.role = "Choose candidate or recruiter.";
    }
    if (!isEmail(email)) {
      nextErrors.email = "Enter a valid email address.";
    }
    if (!isNonEmpty(password)) {
      nextErrors.password = "Password is required.";
    } else if (!isMinLength(password, 8)) {
      nextErrors.password = "Password must be at least 8 characters.";
    } else if (!hasLetter(password)) {
      nextErrors.password = "Password must include at least one letter.";
    } else if (!hasDigit(password)) {
      nextErrors.password = "Password must include at least one number.";
    }
    if (!isNonEmpty(confirmPassword)) {
      nextErrors.confirm_password = "Confirm password is required.";
    } else if (confirmPassword !== password) {
      nextErrors.confirm_password = "Passwords do not match.";
    }
    if (!isNonEmpty(firstName)) {
      nextErrors.first_name = "First name is required.";
    }
    if (!isNonEmpty(lastName)) {
      nextErrors.last_name = "Last name is required.";
    }
    if (role === "recruiter" && !isNonEmpty(companyName)) {
      nextErrors.company_name = "Company name is required for recruiters.";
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
        company_name: role === "recruiter" ? companyName : undefined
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
      {submitError ? <div className={`${styles.message} ${styles.error}`}>{submitError}</div> : null}
      <div className={styles.grid}>
        <Input
          label="First name"
          name="first_name"
          placeholder="Maya"
          value={firstName}
          error={errors.first_name}
          onChange={(event) => setFirstName(event.target.value)}
        />
        <Input
          label="Last name"
          name="last_name"
          placeholder="Chen"
          value={lastName}
          error={errors.last_name}
          onChange={(event) => setLastName(event.target.value)}
        />
      </div>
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
      <div className={styles.grid}>
        <Input
          label="Password"
          name="password"
          type="password"
          autoComplete="new-password"
          placeholder="Create password"
          value={password}
          error={errors.password}
          onChange={(event) => setPassword(event.target.value)}
        />
        <Input
          label="Confirm password"
          name="confirm_password"
          type="password"
          autoComplete="new-password"
          placeholder="Repeat password"
          value={confirmPassword}
          error={errors.confirm_password}
          onChange={(event) => setConfirmPassword(event.target.value)}
        />
      </div>
      <Select
        label="Role"
        name="role"
        value={role}
        error={errors.role}
        onChange={(event) => setRole(event.target.value as UserRole)}
        options={[
          { value: "candidate", label: "Candidate" },
          { value: "recruiter", label: "Recruiter" }
        ]}
      />
      {role === "recruiter" ? (
        <Input
          label="Company name"
          name="company_name"
          placeholder="Company name"
          value={companyName}
          error={errors.company_name}
          onChange={(event) => setCompanyName(event.target.value)}
        />
      ) : null}
      <div className={`${styles.message} ${styles.warning}`}>
        Use at least 8 characters with at least one letter and one number.
      </div>
      <Button type="submit" loading={isLoading} fullWidth>
        Create account
      </Button>
      <p className={styles.footer}>
        Already have an account?{" "}
        <Link className={styles.link} href="/auth/sign-in">
          Sign in
        </Link>
      </p>
    </form>
  );
}
