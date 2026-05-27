"use client";

import { useState, type FormEvent } from "react";

import {
  useGetRecruiterProfileQuery,
  useUpdateRecruiterProfileMutation
} from "@/entities/recruiter-profile/api/recruiterProfileApi";
import type { RecruiterProfile, UpdateRecruiterProfileRequest } from "@/entities/recruiter-profile/model/types";
import { getApiErrorDetails, getApiErrorMessage } from "@/shared/api/error";
import { text } from "@/shared/text";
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
    if (!form.first_name.trim()) nextErrors.first_name = text.recruiter.profile.firstNameRequired;
    if (!form.last_name.trim()) nextErrors.last_name = text.recruiter.profile.lastNameRequired;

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
      {success ? <div className={`${styles.notice} ${styles.success}`}>{text.recruiter.profile.profileSuccess}</div> : null}
      {submitError ? <div className={`${styles.notice} ${styles.error}`}>{submitError}</div> : null}

      <section className={`${styles.card} ${styles.profileHeader}`}>
        <div className={styles.avatar}>{`${form.first_name[0] ?? "R"}${form.last_name[0] ?? ""}`.toUpperCase()}</div>
        <div>
          <h2>{text.recruiter.profile.profileHeader}</h2>
          <p>{text.recruiter.profile.profileHeaderDesc}</p>
        </div>
      </section>

      <section className={styles.card}>
        <h2>{text.recruiter.profile.personalInfo}</h2>
        <div className={styles.grid}>
          <Input label={text.auth.fields.firstName} name="first_name" value={form.first_name} error={fieldErrors.first_name} onChange={(event) => updateField("first_name", event.target.value)} />
          <Input label={text.auth.fields.lastName} name="last_name" value={form.last_name} error={fieldErrors.last_name} onChange={(event) => updateField("last_name", event.target.value)} />
          <Input label={text.recruiter.profile.jobTitle} name="job_title" value={form.job_title} error={fieldErrors.job_title} onChange={(event) => updateField("job_title", event.target.value)} />
          <Input label={text.recruiter.profile.phone} name="phone" value={form.phone} error={fieldErrors.phone} onChange={(event) => updateField("phone", event.target.value)} />
        </div>
      </section>

      <div className={styles.actions}>
        <Button type="submit" loading={isSaving}>
          {text.common.saveChanges}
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
    return <ErrorState message={getApiErrorMessage(error)} action={<Button onClick={() => refetch()}>{text.common.retry}</Button>} />;
  }

  if (!data) {
    return <ErrorState message={text.recruiter.profile.notFound} action={<Button onClick={() => refetch()}>{text.common.retry}</Button>} />;
  }

  return <RecruiterProfileForm key={data.userId} profile={data} />;
}
