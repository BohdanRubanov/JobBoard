"use client";

import { useEffect, useMemo, useState, type FormEvent } from "react";

import {
  useCreateCandidateEducationMutation,
  useCreateCandidateExperienceMutation,
  useCreateCandidateSkillMutation,
  useDeleteAvatarMutation,
  useDeleteCandidateEducationMutation,
  useDeleteCandidateExperienceMutation,
  useDeleteCandidateSkillMutation,
  useGetCandidateEducationQuery,
  useGetCandidateExperienceQuery,
  useGetCandidateProfileQuery,
  useGetCandidateSkillsQuery,
  useUploadAvatarMutation,
  useUpdateCandidateEducationMutation,
  useUpdateCandidateExperienceMutation,
  useUploadResumeMutation,
  useUpdateCandidateProfileMutation
} from "@/entities/candidate-profile/api/candidateProfileApi";
import type {
  CandidateEducation,
  CandidateExperience,
  CandidateProfile,
  UpdateCandidateProfileRequest
} from "@/entities/candidate-profile/model/types";
import { getApiErrorDetails, getApiErrorMessage } from "@/shared/api/error";
import { getApiBaseUrl, resolveBackendAssetUrl } from "@/shared/config/env";
import { useProtectedFileUrl } from "@/shared/lib/useProtectedFileUrl";
import { text } from "@/shared/text";
import { Button, ErrorState, Input, Modal, Skeleton, Textarea } from "@/shared/ui";

import styles from "./ProfileEditor.module.scss";

type CandidateFormState = {
  first_name: string;
  last_name: string;
  headline: string;
  bio: string;
  phone: string;
  city: string;
  country: string;
  current_title: string;
  years_experience: string;
  expected_salary_min: string;
  expected_salary_max: string;
  salary_currency: string;
  linkedin_url: string;
  portfolio_url: string;
};

function optionalNumber(value: string): number | undefined {
  const trimmed = value.trim();
  if (!trimmed) {
    return undefined;
  }

  const parsed = Number(trimmed);
  return Number.isFinite(parsed) ? parsed : undefined;
}

function toCandidateForm(data: CandidateProfile): CandidateFormState {
  return {
    first_name: data.firstName,
    last_name: data.lastName,
    headline: data.headline,
    bio: data.bio,
    phone: data.phone,
    city: data.city,
    country: data.country,
    current_title: data.currentTitle,
    years_experience: data.yearsExperience?.toString() ?? "",
    expected_salary_min: data.expectedSalaryMin?.toString() ?? "",
    expected_salary_max: data.expectedSalaryMax?.toString() ?? "",
    salary_currency: data.salaryCurrency || "USD",
    linkedin_url: data.linkedinUrl,
    portfolio_url: data.portfolioUrl
  };
}

function formatFileSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`;
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
}

function initials(firstName: string, lastName: string): string {
  return `${firstName[0] ?? "C"}${lastName[0] ?? ""}`.toUpperCase();
}

async function downloadResume(fileId: string, filename: string) {
  const token = window.localStorage.getItem("access_token");
  const response = await fetch(`${getApiBaseUrl()}/files/${fileId}/download`, {
    headers: token ? { Authorization: `Bearer ${token}` } : undefined
  });
  if (!response.ok) {
    throw new Error(text.candidate.profile.resumeDownloadFailed);
  }
  const blob = await response.blob();
  const url = window.URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
  window.URL.revokeObjectURL(url);
}

function UploadResumeModal({
  open,
  onClose
}: {
  open: boolean;
  onClose: () => void;
}) {
  const [uploadResume, uploadState] = useUploadResumeMutation();
  const [file, setFile] = useState<File | null>(null);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  function handleFile(nextFile: File | null) {
    setError("");
    setSuccess("");
    if (!nextFile) {
      setFile(null);
      return;
    }
    const allowedTypes = [
      "application/pdf",
      "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
      "text/plain"
    ];
    const allowedExtensions = [".pdf", ".docx", ".txt"];
    const lowerName = nextFile.name.toLowerCase();
    const hasAllowedExtension = allowedExtensions.some((extension) => lowerName.endsWith(extension));
    if (!hasAllowedExtension || (nextFile.type && !allowedTypes.includes(nextFile.type))) {
      setError(text.candidate.profile.resumeModal.invalidType);
      setFile(null);
      return;
    }
    if (nextFile.size > 5 * 1024 * 1024) {
      setError(text.candidate.profile.resumeModal.tooLarge);
      setFile(null);
      return;
    }
    setFile(nextFile);
  }

  async function handleUpload() {
    if (!file) {
      setError(text.candidate.profile.resumeModal.chooseFirst);
      return;
    }
    setError("");
    setSuccess("");
    try {
      await uploadResume(file).unwrap();
      setSuccess(text.candidate.profile.resumeModal.success);
      setFile(null);
      window.setTimeout(onClose, 700);
    } catch (requestError) {
      setError(getApiErrorMessage(requestError));
    }
  }

  return (
    <Modal open={open} title={text.candidate.profile.resumeModal.title} onClose={uploadState.isLoading ? () => undefined : onClose}>
      <div className={styles.uploadDrop}>
        <strong>{text.candidate.profile.resumeModal.formats}</strong>
        <span>{text.candidate.profile.resumeModal.maxSize}</span>
        <input
          type="file"
          accept=".pdf,.docx,.txt,application/pdf,application/vnd.openxmlformats-officedocument.wordprocessingml.document,text/plain"
          onChange={(event) => handleFile(event.target.files?.[0] ?? null)}
        />
      </div>
      {file ? (
        <p className={styles.fileMeta}>
          {text.candidate.profile.resumeModal.selected} {file.name} ({formatFileSize(file.size)})
        </p>
      ) : null}
      {success ? <div className={`${styles.notice} ${styles.success}`}>{success}</div> : null}
      {error ? <div className={`${styles.notice} ${styles.error}`}>{error}</div> : null}
      <div className={styles.actions}>
        <Button type="button" variant="secondary" disabled={uploadState.isLoading} onClick={onClose}>
          {text.common.cancel}
        </Button>
        <Button type="button" loading={uploadState.isLoading} onClick={handleUpload}>
          {text.candidate.profile.resumeModal.upload}
        </Button>
      </div>
    </Modal>
  );
}

function UploadAvatarModal({
  open,
  currentAvatarUrl,
  canRemove,
  onAvatarChange,
  onClose
}: {
  open: boolean;
  currentAvatarUrl?: string;
  canRemove: boolean;
  onAvatarChange: (avatarUrl: string | undefined) => void;
  onClose: () => void;
}) {
  const [uploadAvatar, uploadState] = useUploadAvatarMutation();
  const [deleteAvatar, deleteState] = useDeleteAvatarMutation();
  const [file, setFile] = useState<File | null>(null);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");
  const [avatarRemoved, setAvatarRemoved] = useState(false);
  const previewUrl = useMemo(() => file ? window.URL.createObjectURL(file) : undefined, [file]);

  useEffect(() => {
    if (open) {
      setFile(null);
      setError("");
      setSuccess("");
      setAvatarRemoved(false);
    }
  }, [open]);

  useEffect(() => {
    return () => {
      if (previewUrl) {
        window.URL.revokeObjectURL(previewUrl);
      }
    };
  }, [previewUrl]);

  function handleFile(nextFile: File | null) {
    setError("");
    setSuccess("");
    setAvatarRemoved(false);
    if (!nextFile) {
      setFile(null);
      return;
    }
    const allowedTypes = ["image/jpeg", "image/png", "image/webp"];
    const lowerName = nextFile.name.toLowerCase();
    const hasAllowedExtension = [".jpg", ".jpeg", ".png", ".webp"].some((extension) => lowerName.endsWith(extension));
    if (!hasAllowedExtension || (nextFile.type && !allowedTypes.includes(nextFile.type))) {
      setError(text.candidate.profile.avatarModal.invalidType);
      setFile(null);
      return;
    }
    if (nextFile.size > 2 * 1024 * 1024) {
      setError(text.candidate.profile.avatarModal.tooLarge);
      setFile(null);
      return;
    }
    setFile(nextFile);
  }

  async function handleUpload() {
    if (!file) {
      setError(text.candidate.profile.avatarModal.chooseFirst);
      return;
    }
    setError("");
    setSuccess("");
    try {
      const uploaded = await uploadAvatar(file).unwrap();
      onAvatarChange(uploaded.url);
      setSuccess(text.candidate.profile.avatarModal.success);
      setFile(null);
      window.setTimeout(onClose, 700);
    } catch (requestError) {
      setError(getApiErrorMessage(requestError));
    }
  }

  async function handleRemove() {
    setError("");
    setSuccess("");
    try {
      await deleteAvatar().unwrap();
      onAvatarChange(undefined);
      setAvatarRemoved(true);
      setSuccess(text.candidate.profile.avatarModal.removeSuccess);
      setFile(null);
      window.setTimeout(onClose, 700);
    } catch (requestError) {
      setError(getApiErrorMessage(requestError));
    }
  }

  const busy = uploadState.isLoading || deleteState.isLoading;
  const visibleAvatar = previewUrl ?? (avatarRemoved ? undefined : currentAvatarUrl);

  return (
    <Modal open={open} title={text.candidate.profile.avatarModal.title} onClose={busy ? () => undefined : onClose}>
      <div className={styles.avatarUploader}>
        <div
          className={styles.avatarPreview}
          aria-hidden="true"
          style={visibleAvatar ? { backgroundImage: `url(${visibleAvatar})` } : undefined}
        >
          {visibleAvatar ? null : text.candidate.profile.avatarModal.photo}
        </div>
        <div className={styles.uploadDrop}>
          <strong>{text.candidate.profile.avatarModal.formats}</strong>
          <span>{text.candidate.profile.avatarModal.maxSize}</span>
          <input
            type="file"
            accept=".jpg,.jpeg,.png,.webp,image/jpeg,image/png,image/webp"
            onChange={(event) => handleFile(event.target.files?.[0] ?? null)}
          />
        </div>
      </div>
      {file ? (
        <p className={styles.fileMeta}>
          {text.candidate.profile.resumeModal.selected} {file.name} ({formatFileSize(file.size)})
        </p>
      ) : null}
      {success ? <div className={`${styles.notice} ${styles.success}`}>{success}</div> : null}
      {error ? <div className={`${styles.notice} ${styles.error}`}>{error}</div> : null}
      <div className={styles.actions}>
        {canRemove ? (
          <Button type="button" variant="danger" disabled={busy} onClick={handleRemove}>
            {text.candidate.profile.avatarModal.removeBtn}
          </Button>
        ) : null}
        <Button type="button" variant="secondary" disabled={busy} onClick={onClose}>
          {text.common.cancel}
        </Button>
        <Button type="button" loading={uploadState.isLoading} disabled={!file || deleteState.isLoading} onClick={handleUpload}>
          {text.candidate.profile.avatarModal.upload}
        </Button>
      </div>
    </Modal>
  );
}

function SkillsEditor() {
  const { data: skills = [], isLoading } = useGetCandidateSkillsQuery();
  const [createSkill, createState] = useCreateCandidateSkillMutation();
  const [deleteSkill, deleteState] = useDeleteCandidateSkillMutation();
  const [name, setName] = useState("");
  const [error, setError] = useState("");

  async function handleAdd() {
    const trimmed = name.trim();
    if (!trimmed) {
      setError(text.candidate.profile.skillRequired);
      return;
    }
    setError("");
    try {
      await createSkill({ name: trimmed }).unwrap();
      setName("");
    } catch (requestError) {
      setError(getApiErrorMessage(requestError));
    }
  }

  return (
    <section className={styles.card}>
      <h2>{text.candidate.profile.skills}</h2>
      <div className={styles.inlineForm}>
        <Input label={text.candidate.profile.addSkill} name="skill" value={name} onChange={(event) => setName(event.target.value)} />
        <Button type="button" loading={createState.isLoading} onClick={handleAdd}>
          {text.common.add}
        </Button>
      </div>
      {error ? <div className={`${styles.notice} ${styles.error}`}>{error}</div> : null}
      {isLoading ? <Skeleton rows={2} /> : null}
      {!isLoading && skills.length === 0 ? <p className={styles.emptyText}>{text.candidate.profile.noSkills}</p> : null}
      <div className={styles.pillList}>
        {skills.map((skill) => (
          <span key={skill.id} className={styles.pill}>
            {skill.name}
            <button type="button" disabled={deleteState.isLoading} onClick={() => deleteSkill(skill.id)}>
              {text.common.remove}
            </button>
          </span>
        ))}
      </div>
    </section>
  );
}

function ExperienceEditor() {
  const { data: items = [], isLoading } = useGetCandidateExperienceQuery();
  const [createExperience, createState] = useCreateCandidateExperienceMutation();
  const [updateExperience, updateState] = useUpdateCandidateExperienceMutation();
  const [deleteExperience, deleteState] = useDeleteCandidateExperienceMutation();
  const [editing, setEditing] = useState<CandidateExperience | null>(null);
  const [form, setForm] = useState({ title: "", company: "", start_date: "", end_date: "", description: "" });
  const [error, setError] = useState("");

  function editItem(item: CandidateExperience) {
    setEditing(item);
    setForm({
      title: item.title,
      company: item.company,
      start_date: item.startDate,
      end_date: item.endDate,
      description: item.description
    });
  }

  function clearForm() {
    setEditing(null);
    setForm({ title: "", company: "", start_date: "", end_date: "", description: "" });
  }

  async function handleSave() {
    if (!form.title.trim() || !form.company.trim()) {
      setError(text.candidate.profile.titleCompanyRequired);
      return;
    }
    setError("");
    try {
      const body = {
        title: form.title.trim(),
        company: form.company.trim(),
        start_date: form.start_date.trim(),
        end_date: form.end_date.trim(),
        description: form.description.trim()
      };
      if (editing) {
        await updateExperience({ id: editing.id, body }).unwrap();
      } else {
        await createExperience(body).unwrap();
      }
      clearForm();
    } catch (requestError) {
      setError(getApiErrorMessage(requestError));
    }
  }

  return (
    <section className={styles.card}>
      <h2>{text.candidate.profile.experience}</h2>
      <div className={styles.grid}>
        <Input label={text.candidate.profile.roleTitle} name="experience_title" value={form.title} onChange={(event) => setForm((current) => ({ ...current, title: event.target.value }))} />
        <Input label={text.candidate.profile.experienceCompany} name="experience_company" value={form.company} onChange={(event) => setForm((current) => ({ ...current, company: event.target.value }))} />
        <Input label={text.candidate.profile.startDate} name="experience_start" value={form.start_date} onChange={(event) => setForm((current) => ({ ...current, start_date: event.target.value }))} />
        <Input label={text.candidate.profile.endDate} name="experience_end" value={form.end_date} onChange={(event) => setForm((current) => ({ ...current, end_date: event.target.value }))} />
        <Textarea className={styles.full} label={text.candidate.profile.descriptionLabel} name="experience_description" rows={3} value={form.description} onChange={(event) => setForm((current) => ({ ...current, description: event.target.value }))} />
      </div>
      {error ? <div className={`${styles.notice} ${styles.error}`}>{error}</div> : null}
      <div className={styles.actions}>
        {editing ? (
          <Button type="button" variant="secondary" onClick={clearForm}>
            {text.common.cancelEdit}
          </Button>
        ) : null}
        <Button type="button" loading={createState.isLoading || updateState.isLoading} onClick={handleSave}>
          {editing ? text.candidate.profile.saveExperience : text.candidate.profile.addExperience}
        </Button>
      </div>
      {isLoading ? <Skeleton rows={2} /> : null}
      {!isLoading && items.length === 0 ? <p className={styles.emptyText}>{text.candidate.profile.noExperience}</p> : null}
      <div className={styles.itemList}>
        {items.map((item) => (
          <article key={item.id} className={styles.listItem}>
            <div>
              <h3>{item.title}</h3>
              <p>{item.company}</p>
              <span>{[item.startDate, item.endDate].filter(Boolean).join(" - ") || text.candidate.profile.datesNotSpecified}</span>
              {item.description ? <p>{item.description}</p> : null}
            </div>
            <div className={styles.itemActions}>
              <Button type="button" size="sm" variant="secondary" onClick={() => editItem(item)}>
                {text.common.edit}
              </Button>
              <Button type="button" size="sm" variant="danger" loading={deleteState.isLoading} onClick={() => deleteExperience(item.id)}>
                {text.common.delete}
              </Button>
            </div>
          </article>
        ))}
      </div>
    </section>
  );
}

function EducationEditor() {
  const { data: items = [], isLoading } = useGetCandidateEducationQuery();
  const [createEducation, createState] = useCreateCandidateEducationMutation();
  const [updateEducation, updateState] = useUpdateCandidateEducationMutation();
  const [deleteEducation, deleteState] = useDeleteCandidateEducationMutation();
  const [editing, setEditing] = useState<CandidateEducation | null>(null);
  const [form, setForm] = useState({ institution: "", degree: "", field_of_study: "", start_year: "", end_year: "" });
  const [error, setError] = useState("");

  function editItem(item: CandidateEducation) {
    setEditing(item);
    setForm({
      institution: item.institution,
      degree: item.degree,
      field_of_study: item.fieldOfStudy,
      start_year: item.startYear?.toString() ?? "",
      end_year: item.endYear?.toString() ?? ""
    });
  }

  function clearForm() {
    setEditing(null);
    setForm({ institution: "", degree: "", field_of_study: "", start_year: "", end_year: "" });
  }

  async function handleSave() {
    if (!form.institution.trim() || !form.degree.trim()) {
      setError(text.candidate.profile.institutionDegreeRequired);
      return;
    }
    setError("");
    try {
      const body = {
        institution: form.institution.trim(),
        degree: form.degree.trim(),
        field_of_study: form.field_of_study.trim(),
        start_year: optionalNumber(form.start_year),
        end_year: optionalNumber(form.end_year)
      };
      if (editing) {
        await updateEducation({ id: editing.id, body }).unwrap();
      } else {
        await createEducation(body).unwrap();
      }
      clearForm();
    } catch (requestError) {
      setError(getApiErrorMessage(requestError));
    }
  }

  return (
    <section className={styles.card}>
      <h2>{text.candidate.profile.education}</h2>
      <div className={styles.grid}>
        <Input label={text.candidate.profile.institution} name="education_institution" value={form.institution} onChange={(event) => setForm((current) => ({ ...current, institution: event.target.value }))} />
        <Input label={text.candidate.profile.degree} name="education_degree" value={form.degree} onChange={(event) => setForm((current) => ({ ...current, degree: event.target.value }))} />
        <Input label={text.candidate.profile.fieldOfStudy} name="education_field" value={form.field_of_study} onChange={(event) => setForm((current) => ({ ...current, field_of_study: event.target.value }))} />
        <Input label={text.candidate.profile.startYear} name="education_start" inputMode="numeric" value={form.start_year} onChange={(event) => setForm((current) => ({ ...current, start_year: event.target.value }))} />
        <Input label={text.candidate.profile.endYear} name="education_end" inputMode="numeric" value={form.end_year} onChange={(event) => setForm((current) => ({ ...current, end_year: event.target.value }))} />
      </div>
      {error ? <div className={`${styles.notice} ${styles.error}`}>{error}</div> : null}
      <div className={styles.actions}>
        {editing ? (
          <Button type="button" variant="secondary" onClick={clearForm}>
            {text.common.cancelEdit}
          </Button>
        ) : null}
        <Button type="button" loading={createState.isLoading || updateState.isLoading} onClick={handleSave}>
          {editing ? text.candidate.profile.saveEducation : text.candidate.profile.addEducation}
        </Button>
      </div>
      {isLoading ? <Skeleton rows={2} /> : null}
      {!isLoading && items.length === 0 ? <p className={styles.emptyText}>{text.candidate.profile.noEducation}</p> : null}
      <div className={styles.itemList}>
        {items.map((item) => (
          <article key={item.id} className={styles.listItem}>
            <div>
              <h3>{item.degree}</h3>
              <p>{item.institution}</p>
              <span>{[item.startYear, item.endYear].filter(Boolean).join(" - ") || text.candidate.profile.yearsNotSpecified}</span>
              {item.fieldOfStudy ? <p>{item.fieldOfStudy}</p> : null}
            </div>
            <div className={styles.itemActions}>
              <Button type="button" size="sm" variant="secondary" onClick={() => editItem(item)}>
                {text.common.edit}
              </Button>
              <Button type="button" size="sm" variant="danger" loading={deleteState.isLoading} onClick={() => deleteEducation(item.id)}>
                {text.common.delete}
              </Button>
            </div>
          </article>
        ))}
      </div>
    </section>
  );
}

type CandidateProfileFormProps = {
  profile: CandidateProfile;
};

function CandidateProfileForm({ profile }: CandidateProfileFormProps) {
  const [updateProfile, { isLoading: isSaving }] = useUpdateCandidateProfileMutation();
  const protectedAvatarUrl = useProtectedFileUrl(profile.avatarFileId);
  const [form, setForm] = useState<CandidateFormState>(() => toCandidateForm(profile));
  const [localAvatarUrl, setLocalAvatarUrl] = useState<string | undefined>(profile.avatarUrl);
  const [uploadModalOpen, setUploadModalOpen] = useState(false);
  const [avatarModalOpen, setAvatarModalOpen] = useState(false);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [submitError, setSubmitError] = useState("");
  const [downloadError, setDownloadError] = useState("");
  const [success, setSuccess] = useState(false);
  useEffect(() => {
    setLocalAvatarUrl(profile.avatarUrl);
  }, [profile.avatarUrl]);

  const avatarUrl = resolveBackendAssetUrl(localAvatarUrl) || protectedAvatarUrl;

  function updateField(name: keyof CandidateFormState, value: string) {
    setForm((current) => ({ ...current, [name]: value }));
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const nextErrors: Record<string, string> = {};

    if (!form.first_name.trim()) {
      nextErrors.first_name = text.candidate.profile.firstNameRequired;
    }
    if (!form.last_name.trim()) {
      nextErrors.last_name = text.candidate.profile.lastNameRequired;
    }

    setFieldErrors(nextErrors);
    setSubmitError("");
    setSuccess(false);
    if (Object.keys(nextErrors).length > 0) {
      return;
    }

    const body: UpdateCandidateProfileRequest = {
      first_name: form.first_name.trim(),
      last_name: form.last_name.trim(),
      headline: form.headline.trim(),
      bio: form.bio.trim(),
      phone: form.phone.trim(),
      city: form.city.trim(),
      country: form.country.trim(),
      current_title: form.current_title.trim(),
      years_experience: optionalNumber(form.years_experience),
      expected_salary_min: optionalNumber(form.expected_salary_min),
      expected_salary_max: optionalNumber(form.expected_salary_max),
      salary_currency: form.salary_currency.trim().toUpperCase(),
      linkedin_url: form.linkedin_url.trim(),
      portfolio_url: form.portfolio_url.trim()
    };

    try {
      await updateProfile(body).unwrap();
      setSuccess(true);
    } catch (requestError) {
      setFieldErrors(getApiErrorDetails(requestError));
      setSubmitError(getApiErrorMessage(requestError));
    }
  }

  return (
    <form className={styles.stack} onSubmit={handleSubmit}>
      {success ? <div className={`${styles.notice} ${styles.success}`}>{text.candidate.profile.profileSuccess}</div> : null}
      {submitError ? <div className={`${styles.notice} ${styles.error}`}>{submitError}</div> : null}

      <section className={`${styles.card} ${styles.profileHeader}`}>
        <div
          className={`${styles.avatar} ${avatarUrl ? styles.avatarImage : ""}`}
          style={avatarUrl ? { backgroundImage: `url(${avatarUrl})` } : undefined}
        >
          {avatarUrl ? null : initials(form.first_name, form.last_name)}
        </div>
        <div>
          <h2>{text.candidate.profile.profilePhoto}</h2>
          <p>{text.candidate.profile.profilePhotoDesc}</p>
        </div>
        <div className={styles.profileHeaderActions}>
          <Button type="button" variant="secondary" onClick={() => setAvatarModalOpen(true)}>
            {text.candidate.profile.changeAvatar}
          </Button>
        </div>
      </section>

      <section className={styles.card}>
        <div className={styles.sectionHeader}>
          <div>
            <h2>{text.candidate.profile.resume}</h2>
            <p>{text.candidate.profile.uploadResumeDesc}</p>
          </div>
          <Button type="button" onClick={() => setUploadModalOpen(true)}>
            {text.candidate.profile.uploadResumeBtn}
          </Button>
        </div>
        {profile.resumeFile ? (
          <div className={styles.resumeBlock}>
            <strong>{profile.resumeFile.originalName}</strong>
            <span>{formatFileSize(profile.resumeFile.sizeBytes)}</span>
            <button
              type="button"
              onClick={() => {
                setDownloadError("");
                downloadResume(profile.resumeFile!.id, profile.resumeFile!.originalName).catch((error: unknown) => {
                  setDownloadError(error instanceof Error ? error.message : text.candidate.profile.resumeDownloadFailed);
                });
              }}
            >
              {text.candidate.profile.download}
            </button>
          </div>
        ) : (
          <p className={styles.emptyText}>{text.candidate.profile.noResume}</p>
        )}
        {downloadError ? <div className={`${styles.notice} ${styles.error}`}>{downloadError}</div> : null}
      </section>

      <section className={styles.card}>
        <h2>{text.candidate.profile.personalInfo}</h2>
        <div className={styles.grid}>
          <Input label={text.auth.fields.firstName} name="first_name" value={form.first_name} error={fieldErrors.first_name} onChange={(event) => updateField("first_name", event.target.value)} />
          <Input label={text.auth.fields.lastName} name="last_name" value={form.last_name} error={fieldErrors.last_name} onChange={(event) => updateField("last_name", event.target.value)} />
          <Input label={text.candidate.profile.professionalTitle} name="current_title" value={form.current_title} error={fieldErrors.current_title} onChange={(event) => updateField("current_title", event.target.value)} />
          <Input label={text.candidate.profile.headline} name="headline" value={form.headline} error={fieldErrors.headline} onChange={(event) => updateField("headline", event.target.value)} />
          <Input label={text.candidate.profile.phone} name="phone" value={form.phone} error={fieldErrors.phone} onChange={(event) => updateField("phone", event.target.value)} />
          <Input label={text.candidate.profile.city} name="city" value={form.city} error={fieldErrors.city} onChange={(event) => updateField("city", event.target.value)} />
          <Input label={text.candidate.profile.country} name="country" value={form.country} error={fieldErrors.country} onChange={(event) => updateField("country", event.target.value)} />
          <Input label={text.candidate.profile.yearsExperience} name="years_experience" inputMode="numeric" value={form.years_experience} error={fieldErrors.years_experience} onChange={(event) => updateField("years_experience", event.target.value)} />
          <Textarea className={styles.full} label={text.candidate.profile.bio} name="bio" rows={5} value={form.bio} error={fieldErrors.bio} onChange={(event) => updateField("bio", event.target.value)} />
        </div>
      </section>

      <section className={styles.card}>
        <h2>{text.candidate.profile.contactAndSalary}</h2>
        <div className={styles.grid}>
          <Input label={text.candidate.profile.expectedSalaryMin} name="expected_salary_min" inputMode="numeric" value={form.expected_salary_min} error={fieldErrors.expected_salary_min} onChange={(event) => updateField("expected_salary_min", event.target.value)} />
          <Input label={text.candidate.profile.expectedSalaryMax} name="expected_salary_max" inputMode="numeric" value={form.expected_salary_max} error={fieldErrors.expected_salary_max} onChange={(event) => updateField("expected_salary_max", event.target.value)} />
          <Input label={text.candidate.profile.salaryCurrency} name="salary_currency" value={form.salary_currency} error={fieldErrors.salary_currency} onChange={(event) => updateField("salary_currency", event.target.value)} />
          <Input label={text.candidate.profile.linkedInUrl} name="linkedin_url" value={form.linkedin_url} error={fieldErrors.linkedin_url} onChange={(event) => updateField("linkedin_url", event.target.value)} />
          <Input className={styles.full} label={text.candidate.profile.portfolioUrl} name="portfolio_url" value={form.portfolio_url} error={fieldErrors.portfolio_url} onChange={(event) => updateField("portfolio_url", event.target.value)} />
        </div>
      </section>

      <SkillsEditor />
      <ExperienceEditor />
      <EducationEditor />

      <div className={styles.actions}>
        <Button type="submit" loading={isSaving}>
          {text.common.saveChanges}
        </Button>
      </div>
      <UploadResumeModal open={uploadModalOpen} onClose={() => setUploadModalOpen(false)} />
      <UploadAvatarModal
        open={avatarModalOpen}
        currentAvatarUrl={avatarUrl}
        canRemove={Boolean(profile.avatarFileId || localAvatarUrl)}
        onAvatarChange={setLocalAvatarUrl}
        onClose={() => setAvatarModalOpen(false)}
      />
    </form>
  );
}

export function CandidateProfileEditor() {
  const { data, isLoading, error, refetch } = useGetCandidateProfileQuery();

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
    return <ErrorState message={text.candidate.profile.profileNotFound} action={<Button onClick={() => refetch()}>{text.common.retry}</Button>} />;
  }

  return <CandidateProfileForm key={data.userId} profile={data} />;
}
