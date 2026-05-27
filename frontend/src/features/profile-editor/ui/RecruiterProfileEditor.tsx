"use client";

import { useState, type FormEvent } from "react";

import {
  useGetRecruiterProfileQuery,
  useUpdateRecruiterProfileMutation
} from "@/entities/recruiter-profile/api/recruiterProfileApi";
import type { RecruiterProfile, UpdateRecruiterProfileRequest } from "@/entities/recruiter-profile/model/types";
import { getApiErrorDetails, getApiErrorMessage } from "@/shared/api/error";
import { Button, ErrorState, Input, Skeleton } from "@/shared/ui";

import styles from "./ProfileEditor.module.scss";

function toRecruiterForm(data: RecruiterProfile): UpdateRecruiterProfileRequest {
  return {
    first_name: data.firstName,
    last_name: data.lastName,
    job_title: data.jobTitle,
    phone: data.phone
  };
}

type RecruiterProfileFormProps = {
  profile: RecruiterProfile;
};

function RecruiterProfileForm({ profile }: RecruiterProfileFormProps) {
  const [updateProfile, { isLoading: isSaving }] = useUpdateRecruiterProfileMutation();
  const [form, setForm] = useState<UpdateRecruiterProfileRequest>(() => toRecruiterForm(profile));
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [submitError, setSubmitError] = useState("");
  const [success, setSuccess] = useState(false);

  function updateField(name: keyof UpdateRecruiterProfileRequest, value: string) {
    setForm((current) => ({ ...current, [name]: value }));
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const nextErrors: Record<string, string> = {};
    if (!form.first_name.trim()) nextErrors.first_name = "First name is required.";
    if (!form.last_name.trim()) nextErrors.last_name = "Last name is required.";

    setFieldErrors(nextErrors);
    setSubmitError("");
    setSuccess(false);
    if (Object.keys(nextErrors).length > 0) return;

    try {
      await updateProfile({
        first_name: form.first_name.trim(),
        last_name: form.last_name.trim(),
        job_title: form.job_title.trim(),
        phone: form.phone.trim()
      }).unwrap();
      setSuccess(true);
    } catch (requestError) {
      setFieldErrors(getApiErrorDetails(requestError));
      setSubmitError(getApiErrorMessage(requestError));
    }
  }

  return (
    <form className={styles.stack} onSubmit={handleSubmit}>
      {success ? <div className={`${styles.notice} ${styles.success}`}>Profile updated successfully.</div> : null}
      {submitError ? <div className={`${styles.notice} ${styles.error}`}>{submitError}</div> : null}

      <section className={`${styles.card} ${styles.profileHeader}`}>
        <div className={styles.avatar}>{`${form.first_name[0] ?? "R"}${form.last_name[0] ?? ""}`.toUpperCase()}</div>
        <div>
          <h2>Recruiter profile</h2>
          <p>Keep the contact information candidates and hiring teams use up to date.</p>
        </div>
      </section>

      <section className={styles.card}>
        <h2>Personal information</h2>
        <div className={styles.grid}>
          <Input label="First name" name="first_name" value={form.first_name} error={fieldErrors.first_name} onChange={(event) => updateField("first_name", event.target.value)} />
          <Input label="Last name" name="last_name" value={form.last_name} error={fieldErrors.last_name} onChange={(event) => updateField("last_name", event.target.value)} />
          <Input label="Job title" name="job_title" value={form.job_title} error={fieldErrors.job_title} onChange={(event) => updateField("job_title", event.target.value)} />
          <Input label="Phone" name="phone" value={form.phone} error={fieldErrors.phone} onChange={(event) => updateField("phone", event.target.value)} />
        </div>
      </section>

      <div className={styles.actions}>
        <Button type="submit" loading={isSaving}>
          Save changes
        </Button>
      </div>
    </form>
  );
}

export function RecruiterProfileEditor() {
  const { data, isLoading, error, refetch } = useGetRecruiterProfileQuery();

  if (isLoading) {
    return (
      <div style={{ display: "grid", gap: "1.5rem" }}>
        <Skeleton rows={2} />
        <Skeleton rows={5} />
      </div>
    );
  }

  if (error) {
    return <ErrorState message={getApiErrorMessage(error)} action={<Button onClick={() => refetch()}>Retry</Button>} />;
  }

  if (!data) {
    return <ErrorState message="Recruiter profile was not found." action={<Button onClick={() => refetch()}>Retry</Button>} />;
  }

  return <RecruiterProfileForm key={data.userId} profile={data} />;
}
