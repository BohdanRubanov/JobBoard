"use client";

import { useState, type FormEvent } from "react";

import { useGetCompanyQuery, useUpdateCompanyMutation } from "@/entities/company/api/companiesApi";
import type { Company, UpdateCompanyRequest } from "@/entities/company/model/types";
import { getApiErrorDetails, getApiErrorMessage } from "@/shared/api/error";
import { text } from "@/shared/text";
import { Button, CompanyLogo, ErrorState, Input, Skeleton, Textarea } from "@/shared/ui";

import styles from "./ProfileEditor.module.scss";

function toCompanyForm(data: Company): UpdateCompanyRequest {
  return {
    name: data.name,
    slug: data.slug,
    description: data.description,
    website_url: data.websiteUrl,
    industry: data.industry,
    size_range: data.sizeRange,
    country: data.country,
    city: data.city,
    logo_url: data.logoUrl ?? ""
  };
}

type CompanyProfileFormProps = {
  company: Company;
};

function CompanyProfileForm({ company }: CompanyProfileFormProps) {
  const [updateCompany, { isLoading: isSaving }] = useUpdateCompanyMutation();
  const [form, setForm] = useState<UpdateCompanyRequest>(() => toCompanyForm(company));
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [submitError, setSubmitError] = useState("");
  const [success, setSuccess] = useState(false);

  function updateField(name: keyof UpdateCompanyRequest, value: string) {
    setForm((current) => ({ ...current, [name]: value }));
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const nextErrors: Record<string, string> = {};
    if (!form.name.trim()) nextErrors.name = text.recruiter.company.nameRequired;
    if (!form.slug.trim()) nextErrors.slug = text.recruiter.company.slugRequired;

    setFieldErrors(nextErrors);
    setSubmitError("");
    setSuccess(false);
    if (Object.keys(nextErrors).length > 0) return;

    try {
      await updateCompany({
        name: form.name.trim(),
        slug: form.slug.trim(),
        description: form.description.trim(),
        website_url: form.website_url.trim(),
        industry: form.industry.trim(),
        size_range: form.size_range.trim(),
        country: form.country.trim(),
        city: form.city.trim(),
        logo_url: form.logo_url?.trim() || undefined
      }).unwrap();
      setSuccess(true);
    } catch (requestError) {
      setFieldErrors(getApiErrorDetails(requestError));
      setSubmitError(getApiErrorMessage(requestError));
    }
  }

  return (
    <form className={styles.stack} onSubmit={handleSubmit}>
      {success ? <div className={`${styles.notice} ${styles.success}`}>{text.recruiter.company.updatedSuccess}</div> : null}
      {submitError ? <div className={`${styles.notice} ${styles.error}`}>{submitError}</div> : null}

      <section className={`${styles.card} ${styles.profileHeader}`}>
        <CompanyLogo name={form.name || "CO"} logoUrl={form.logo_url || undefined} size="lg" className={styles.avatar} />
        <div>
          <h2>{text.recruiter.company.profileHeader}</h2>
          <p>{text.recruiter.company.profileHeaderDesc}</p>
        </div>
      </section>

      <section className={styles.card}>
        <h2>{text.recruiter.company.companyInfo}</h2>
        <div className={styles.grid}>
          <Input label={text.recruiter.company.nameLabel} name="name" value={form.name} error={fieldErrors.name} onChange={(event) => updateField("name", event.target.value)} />
          <Input label={text.recruiter.company.slugLabel} name="slug" value={form.slug} error={fieldErrors.slug} onChange={(event) => updateField("slug", event.target.value)} />
          <Input label={text.recruiter.company.websiteUrlLabel} name="website_url" value={form.website_url} error={fieldErrors.website_url} onChange={(event) => updateField("website_url", event.target.value)} />
          <Input label={text.recruiter.company.industryLabel} name="industry" value={form.industry} error={fieldErrors.industry} onChange={(event) => updateField("industry", event.target.value)} />
          <Input label={text.recruiter.company.sizeRangeLabel} name="size_range" value={form.size_range} error={fieldErrors.size_range} onChange={(event) => updateField("size_range", event.target.value)} />
          <Input label={text.recruiter.company.cityLabel} name="city" value={form.city} error={fieldErrors.city} onChange={(event) => updateField("city", event.target.value)} />
          <Input label={text.recruiter.company.countryLabel} name="country" value={form.country} error={fieldErrors.country} onChange={(event) => updateField("country", event.target.value)} />
          <Input className={styles.full} label={text.recruiter.company.logoUrlLabel} name="logo_url" value={form.logo_url ?? ""} error={fieldErrors.logo_url} placeholder="https://example.com/logo.png" onChange={(event) => updateField("logo_url", event.target.value)} />
          <Textarea className={styles.full} label={text.recruiter.company.descriptionLabel} name="description" rows={5} value={form.description} error={fieldErrors.description} onChange={(event) => updateField("description", event.target.value)} />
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

export function CompanyProfileEditor() {
  const { data, isLoading, error, refetch } = useGetCompanyQuery();

  if (isLoading) {
    return (
      <div style={{ display: "grid", gap: "1.5rem" }}>
        <Skeleton rows={2} />
        <Skeleton rows={6} />
        <Skeleton rows={1} />
      </div>
    );
  }

  if (error) {
    return <ErrorState message={getApiErrorMessage(error)} action={<Button onClick={() => refetch()}>{text.common.retry}</Button>} />;
  }

  if (!data) {
    return <ErrorState message={text.recruiter.company.notFound} action={<Button onClick={() => refetch()}>{text.common.retry}</Button>} />;
  }

  return <CompanyProfileForm key={data.id} company={data} />;
}
