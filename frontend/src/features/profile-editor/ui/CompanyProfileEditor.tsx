"use client";

import { useEffect, useState, type FormEvent } from "react";

import { useDeleteCompanyLogoMutation, useGetCompanyQuery, useUpdateCompanyMutation, useUploadCompanyLogoMutation } from "@/entities/company/api/companiesApi";
import type { Company, UpdateCompanyRequest } from "@/entities/company/model/types";
import { getApiErrorMessage } from "@/shared/api/error";
import { getApiErrorDetails } from "@/shared/api/error";
import { text } from "@/shared/text";
import { Button, CompanyLogo, ErrorState, Input, Modal, Skeleton, Textarea } from "@/shared/ui";

import styles from "./ProfileEditor.module.scss";

function formatFileSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`;
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
}

function UploadLogoModal({
  open,
  companyName,
  currentLogoUrl,
  canRemove,
  onLogoChange,
  onClose
}: {
  open: boolean;
  companyName: string;
  currentLogoUrl?: string;
  canRemove: boolean;
  onLogoChange: (logoUrl: string | undefined) => void;
  onClose: () => void;
}) {
  const [uploadLogo, uploadState] = useUploadCompanyLogoMutation();
  const [deleteLogo, deleteState] = useDeleteCompanyLogoMutation();
  const [file, setFile] = useState<File | null>(null);
  const [previewUrl, setPreviewUrl] = useState<string | undefined>();
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");
  const [logoRemoved, setLogoRemoved] = useState(false);

  useEffect(() => {
    if (open) {
      setFile(null);
      setPreviewUrl(undefined);
      setError("");
      setSuccess("");
      setLogoRemoved(false);
    }
  }, [open]);

  useEffect(() => {
    if (!file) {
      setPreviewUrl(undefined);
      return;
    }
    const objectUrl = window.URL.createObjectURL(file);
    setPreviewUrl(objectUrl);
    return () => {
      window.URL.revokeObjectURL(objectUrl);
    };
  }, [file]);

  function handleFile(nextFile: File | null) {
    setError("");
    setSuccess("");
    setLogoRemoved(false);
    if (!nextFile) {
      setFile(null);
      return;
    }
    const allowedTypes = ["image/jpeg", "image/png", "image/webp"];
    const lowerName = nextFile.name.toLowerCase();
    const hasAllowedExt = [".jpg", ".jpeg", ".png", ".webp"].some((ext) => lowerName.endsWith(ext));
    if (!hasAllowedExt || (nextFile.type && !allowedTypes.includes(nextFile.type))) {
      setError(text.recruiter.company.logoModal.invalidType);
      setFile(null);
      return;
    }
    if (nextFile.size > 2 * 1024 * 1024) {
      setError(text.recruiter.company.logoModal.tooLarge);
      setFile(null);
      return;
    }
    setFile(nextFile);
  }

  async function handleUpload() {
    if (!file) {
      setError(text.recruiter.company.logoModal.chooseFirst);
      return;
    }
    setError("");
    setSuccess("");
    try {
      const updated = await uploadLogo(file).unwrap();
      onLogoChange(updated.logoUrl);
      setSuccess(text.recruiter.company.logoModal.success);
      setFile(null);
      window.setTimeout(onClose, 700);
    } catch (err) {
      const details = getApiErrorDetails(err);
      setError(details.file || text.recruiter.company.logoModal.uploadError);
    }
  }

  async function handleRemove() {
    setError("");
    setSuccess("");
    try {
      await deleteLogo().unwrap();
      onLogoChange(undefined);
      setLogoRemoved(true);
      setSuccess(text.recruiter.company.logoModal.removeSuccess);
      setFile(null);
      window.setTimeout(onClose, 700);
    } catch {
      setError(text.recruiter.company.logoModal.removeError);
    }
  }

  const busy = uploadState.isLoading || deleteState.isLoading;
  const visibleLogo = previewUrl ?? (logoRemoved ? undefined : currentLogoUrl);

  return (
    <Modal open={open} title={text.recruiter.company.logoModal.title} onClose={busy ? () => undefined : onClose}>
      <div className={styles.avatarUploader}>
        <CompanyLogo name={companyName} logoUrl={visibleLogo} size="xl" className={styles.avatarPreview} />
        <div className={styles.uploadDrop}>
          <strong>{text.recruiter.company.logoModal.formats}</strong>
          <span>{text.recruiter.company.logoModal.maxSize}</span>
          <input
            type="file"
            accept=".jpg,.jpeg,.png,.webp,image/jpeg,image/png,image/webp"
            onChange={(e) => handleFile(e.target.files?.[0] ?? null)}
          />
        </div>
      </div>
      {file ? (
        <p className={styles.fileMeta}>
          {file.name} ({formatFileSize(file.size)})
        </p>
      ) : null}
      {success ? <div className={`${styles.notice} ${styles.success}`}>{success}</div> : null}
      {error ? <div className={`${styles.notice} ${styles.error}`}>{error}</div> : null}
      <div className={styles.actions}>
        {canRemove ? (
          <Button type="button" variant="danger" disabled={busy} onClick={handleRemove}>
            {text.recruiter.company.logoModal.removeBtn}
          </Button>
        ) : null}
        <Button type="button" variant="secondary" disabled={busy} onClick={onClose}>
          {text.common.cancel}
        </Button>
        <Button type="button" loading={uploadState.isLoading} disabled={!file || busy} onClick={handleUpload}>
          {text.recruiter.company.logoModal.upload}
        </Button>
      </div>
    </Modal>
  );
}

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
    logo_url: undefined
  };
}

type CompanyProfileFormProps = {
  company: Company;
};

function CompanyProfileForm({ company }: CompanyProfileFormProps) {
  const [updateCompany, { isLoading: isSaving }] = useUpdateCompanyMutation();
  const [form, setForm] = useState<UpdateCompanyRequest>(() => toCompanyForm(company));
  const [logoUrl, setLogoUrl] = useState<string | undefined>(company.logoUrl);
  const [logoModalOpen, setLogoModalOpen] = useState(false);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [submitError, setSubmitError] = useState("");
  const [success, setSuccess] = useState(false);

  useEffect(() => {
    setLogoUrl(company.logoUrl);
  }, [company.logoUrl]);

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
        city: form.city.trim()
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
        <CompanyLogo name={form.name || "CO"} logoUrl={logoUrl} size="lg" className={styles.avatar} />
        <div>
          <h2>{text.recruiter.company.profileHeader}</h2>
          <p>{text.recruiter.company.profileHeaderDesc}</p>
        </div>
        <div className={styles.profileHeaderActions}>
          <Button type="button" variant="secondary" onClick={() => setLogoModalOpen(true)}>
            {logoUrl ? text.recruiter.company.logoModal.changeBtn : text.recruiter.company.logoModal.uploadBtn}
          </Button>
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
          <Textarea className={styles.full} label={text.recruiter.company.descriptionLabel} name="description" rows={5} value={form.description} error={fieldErrors.description} onChange={(event) => updateField("description", event.target.value)} />
        </div>
      </section>

      <div className={styles.actions}>
        <Button type="submit" loading={isSaving}>
          {text.common.saveChanges}
        </Button>
      </div>
      <UploadLogoModal
        open={logoModalOpen}
        companyName={form.name || company.name || "CO"}
        currentLogoUrl={logoUrl}
        canRemove={Boolean(logoUrl)}
        onLogoChange={setLogoUrl}
        onClose={() => setLogoModalOpen(false)}
      />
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
