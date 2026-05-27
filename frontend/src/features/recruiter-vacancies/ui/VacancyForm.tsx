"use client";

import { useRef, useState, type FormEvent } from "react";

import { useRouter } from "next/navigation";

import {
  useCreateVacancyMutation,
  usePublishVacancyMutation,
  useUpdateVacancyMutation
} from "@/entities/vacancy/api/vacanciesApi";
import type { EmploymentType, SeniorityLevel, Vacancy, VacancyMutationRequest, WorkplaceType } from "@/entities/vacancy/model/types";
import { employmentOptions, seniorityOptions, workplaceOptions } from "@/features/job-search/model/options";
import { getApiErrorDetails, getApiErrorMessage } from "@/shared/api/error";
import { Button, Input, Select, Textarea } from "@/shared/ui";

import styles from "./VacancyManagement.module.scss";

type VacancyFormProps = {
  vacancy?: Vacancy;
  mode: "create" | "edit";
};

type VacancyFormState = {
  title: string;
  department: string;
  employment_type: EmploymentType | "";
  workplace_type: WorkplaceType | "";
  seniority_level: SeniorityLevel | "";
  city: string;
  country: string;
  salary_min: string;
  salary_max: string;
  salary_currency: string;
  description: string;
  requirements: string[];
  benefits: string;
};

const emptyForm: VacancyFormState = {
  title: "",
  department: "",
  employment_type: "",
  workplace_type: "",
  seniority_level: "",
  city: "",
  country: "",
  salary_min: "",
  salary_max: "",
  salary_currency: "USD",
  description: "",
  requirements: [],
  benefits: ""
};

function parseRequirements(value: string): string[] {
  return value
    .split(/\n|;|•/)
    .map((item) => item.trim().replace(/^[-*]\s*/, ""))
    .filter(Boolean);
}

function toForm(vacancy?: Vacancy): VacancyFormState {
  if (!vacancy) {
    return emptyForm;
  }

  return {
    title: vacancy.title,
    department: vacancy.department,
    employment_type: vacancy.employmentType,
    workplace_type: vacancy.workplaceType,
    seniority_level: vacancy.seniorityLevel,
    city: vacancy.city,
    country: vacancy.country,
    salary_min: vacancy.salaryMin?.toString() ?? "",
    salary_max: vacancy.salaryMax?.toString() ?? "",
    salary_currency: vacancy.salaryCurrency || "USD",
    description: vacancy.description ?? "",
    requirements: parseRequirements(vacancy.requirements ?? ""),
    benefits: vacancy.benefits ?? ""
  };
}

const basicsFieldKeys = new Set(["title", "department", "employment_type", "workplace_type", "city", "country"]);
const detailsFieldKeys = new Set(["description", "salary_max", "salary_min", "requirements"]);

function optionalNumber(value: string): number | undefined {
  const trimmed = value.trim();
  if (!trimmed) {
    return undefined;
  }

  const parsed = Number(trimmed);
  return Number.isFinite(parsed) ? parsed : undefined;
}

function toRequest(form: VacancyFormState): VacancyMutationRequest {
  const salaryCurrency = form.salary_currency.trim().toUpperCase();

  return {
    title: form.title.trim(),
    department: form.department.trim(),
    employment_type: form.employment_type || undefined,
    workplace_type: form.workplace_type || undefined,
    seniority_level: form.seniority_level || undefined,
    city: form.city.trim(),
    country: form.country.trim(),
    salary_min: optionalNumber(form.salary_min),
    salary_max: optionalNumber(form.salary_max),
    salary_currency: salaryCurrency || undefined,
    description: form.description.trim(),
    requirements: form.requirements.join("\n"),
    benefits: form.benefits.trim()
  };
}

function validateBasicsStep(form: VacancyFormState): Record<string, string> {
  const nextErrors: Record<string, string> = {};

  if (form.title.trim().length < 2) {
    nextErrors.title = "Job title is required.";
  }

  if (form.department.trim().length < 2) {
    nextErrors.department = "Department is required.";
  }

  if (!form.employment_type) {
    nextErrors.employment_type = "Employment type is required.";
  }

  if (!form.workplace_type) {
    nextErrors.workplace_type = "Workplace type is required.";
  }

  if (form.workplace_type !== "remote") {
    if (form.city.trim().length < 2) {
      nextErrors.city = "City is required.";
    }
    if (form.country.trim().length < 2) {
      nextErrors.country = "Country is required.";
    }
  }

  return nextErrors;
}

function validateDetailsStep(form: VacancyFormState): Record<string, string> {
  const nextErrors: Record<string, string> = {};

  if (!form.description.trim()) {
    nextErrors.description = "Description is required.";
  }

  if (!form.salary_max.trim()) {
    nextErrors.salary_max = "Salary max is required before publishing.";
  } else {
    const max = Number(form.salary_max.trim());
    if (!Number.isFinite(max) || max < 0) {
      nextErrors.salary_max = "Enter a valid salary max.";
    }
  }

  if (form.salary_min.trim()) {
    const min = Number(form.salary_min.trim());
    if (!Number.isFinite(min) || min < 0) {
      nextErrors.salary_min = "Enter a valid salary minimum.";
    }
  }

  if (
    optionalNumber(form.salary_min) !== undefined &&
    optionalNumber(form.salary_max) !== undefined &&
    (optionalNumber(form.salary_min) ?? 0) > (optionalNumber(form.salary_max) ?? 0)
  ) {
    nextErrors.salary_max = "Salary max must be greater than or equal to salary min.";
  }

  if (form.requirements.length < 3) {
    nextErrors.requirements = "Add at least 3 requirements.";
  }

  return nextErrors;
}

export function VacancyForm({ vacancy, mode }: VacancyFormProps) {
  const router = useRouter();
  const [createVacancy, createState] = useCreateVacancyMutation();
  const [updateVacancy, updateState] = useUpdateVacancyMutation();
  const [publishVacancy, publishState] = usePublishVacancyMutation();
  const [form, setForm] = useState<VacancyFormState>(() => toForm(vacancy));
  const [step, setStep] = useState(1);
  const [createdVacancy, setCreatedVacancy] = useState<Vacancy | null>(null);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [submitError, setSubmitError] = useState("");
  const [success, setSuccess] = useState(false);
  const [reqInput, setReqInput] = useState("");
  const [reqDuplicateError, setReqDuplicateError] = useState("");
  const reqInputRef = useRef<HTMLInputElement>(null);
  const isSaving = createState.isLoading || updateState.isLoading || publishState.isLoading;

  function updateField(name: keyof VacancyFormState, value: string) {
    setForm((current) => ({ ...current, [name]: value }));
  }

  function handleAddReq() {
    const trimmed = reqInput.trim();
    if (!trimmed) return;
    if (form.requirements.some((r) => r.toLowerCase() === trimmed.toLowerCase())) {
      setReqDuplicateError("This requirement is already added.");
      return;
    }
    setReqDuplicateError("");
    setForm((current) => ({ ...current, requirements: [...current.requirements, trimmed] }));
    setReqInput("");
    setFieldErrors((current) => {
      const next = { ...current };
      delete next.requirements;
      return next;
    });
    reqInputRef.current?.focus();
  }

  function handleRemoveReq(index: number) {
    setReqDuplicateError("");
    setForm((current) => ({
      ...current,
      requirements: current.requirements.filter((_, i) => i !== index)
    }));
    setFieldErrors((current) => {
      const next = { ...current };
      delete next.requirements;
      return next;
    });
  }

  function validateDraft(): Record<string, string> {
    const nextErrors: Record<string, string> = {};
    if (!form.title.trim()) {
      nextErrors.title = "Job title is required.";
    }
    if (
      optionalNumber(form.salary_min) !== undefined &&
      optionalNumber(form.salary_max) !== undefined &&
      (optionalNumber(form.salary_min) ?? 0) > (optionalNumber(form.salary_max) ?? 0)
    ) {
      nextErrors.salary_max = "Salary max must be greater than or equal to salary min.";
    }
    return nextErrors;
  }

  async function saveDraft(): Promise<Vacancy | null> {
    const nextErrors = validateDraft();
    setFieldErrors(nextErrors);
    setSubmitError("");
    setSuccess(false);
    if (Object.keys(nextErrors).length > 0) {
      return null;
    }

    try {
      if (mode === "create") {
        if (createdVacancy) {
          const updated = await updateVacancy({ id: createdVacancy.id, body: toRequest(form) }).unwrap();
          setCreatedVacancy(updated);
          setSuccess(true);
          return updated;
        }
        const created = await createVacancy(toRequest(form)).unwrap();
        setCreatedVacancy(created);
        setSuccess(true);
        return created;
      }

      if (vacancy) {
        const updated = await updateVacancy({ id: vacancy.id, body: toRequest(form) }).unwrap();
        setSuccess(true);
        return updated;
      }
    } catch (requestError) {
      setFieldErrors(getApiErrorDetails(requestError));
      setSubmitError(getApiErrorMessage(requestError));
    }

    return null;
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const saved = await saveDraft();
    if (mode === "create" && saved) {
      router.push(`/recruiter/vacancies/${saved.id}`);
    }
  }

  function focusFirstError(errors: Record<string, string>) {
    const firstKey = Object.keys(errors)[0];
    if (!firstKey) return;
    const el = document.querySelector<HTMLElement>(`[name="${firstKey}"]`);
    if (el) {
      el.focus();
      el.scrollIntoView({ behavior: "smooth", block: "center" });
    }
  }

  function handleContinue() {
    let nextErrors: Record<string, string> = {};

    if (step === 1) {
      nextErrors = validateBasicsStep(form);
    } else if (step === 2) {
      nextErrors = validateDetailsStep(form);
    }

    setFieldErrors(nextErrors);
    setSubmitError("");

    if (Object.keys(nextErrors).length > 0) {
      setSubmitError("Please fix the highlighted fields before continuing.");
      focusFirstError(nextErrors);
      return;
    }

    setStep((current) => Math.min(4, current + 1));
  }

  async function handlePublish() {
    const basicsErrors = validateBasicsStep(form);
    const detailsErrors = validateDetailsStep(form);
    const nextErrors = { ...basicsErrors, ...detailsErrors };

    setFieldErrors(nextErrors);
    setSubmitError("");
    setSuccess(false);

    if (Object.keys(nextErrors).length > 0) {
      if (Object.keys(basicsErrors).length > 0) {
        setStep(1);
      } else {
        setStep(2);
      }
      setSubmitError("Fix the highlighted errors before publishing.");
      return;
    }

    const saved = await saveDraft();
    if (!saved) {
      return;
    }

    try {
      await publishVacancy(saved.id).unwrap();
      router.push(`/recruiter/vacancies/${saved.id}`);
    } catch (requestError) {
      const errorDetails = getApiErrorDetails(requestError);
      setFieldErrors(errorDetails);
      setSubmitError(getApiErrorMessage(requestError));
      if (Object.keys(errorDetails).some((k) => basicsFieldKeys.has(k))) {
        setStep(1);
      } else if (Object.keys(errorDetails).some((k) => detailsFieldKeys.has(k))) {
        setStep(2);
      }
    }
  }

  const activeStep = mode === "edit" ? 2 : step;

  return (
    <form className={styles.stack} onSubmit={handleSubmit}>
      <div className={styles.stepBar} aria-label="Vacancy flow">
        {[1, 2, 3, 4].map((item) => (
          <span key={item} className={`${styles.step} ${activeStep >= item ? styles.stepActive : ""}`}>
            {item}. {item === 1 ? "Basics" : item === 2 ? "Details" : item === 3 ? "Preview" : "Publish"}
          </span>
        ))}
      </div>

      {success ? <div className={`${styles.notice} ${styles.success}`}>Vacancy saved successfully.</div> : null}
      {submitError ? <div className={`${styles.notice} ${styles.error}`}>{submitError}</div> : null}

      <section className={styles.panel}>
        {activeStep === 1 || mode === "edit" ? (
          <div className={styles.formGrid}>
            <Input label="Job title" name="title" value={form.title} error={fieldErrors.title} onChange={(event) => updateField("title", event.target.value)} />
            <Input label="Department" name="department" value={form.department} error={fieldErrors.department} onChange={(event) => updateField("department", event.target.value)} />
            <Input label="City" name="city" value={form.city} error={fieldErrors.city} onChange={(event) => updateField("city", event.target.value)} />
            <Input label="Country" name="country" value={form.country} error={fieldErrors.country} onChange={(event) => updateField("country", event.target.value)} />
            <Select label="Employment type" name="employment_type" placeholder="Select employment type" value={form.employment_type} error={fieldErrors.employment_type} options={employmentOptions} onChange={(event) => updateField("employment_type", event.target.value as EmploymentType | "")} />
            <Select label="Workplace type" name="workplace_type" placeholder="Select workplace type" value={form.workplace_type} error={fieldErrors.workplace_type} options={workplaceOptions} onChange={(event) => updateField("workplace_type", event.target.value as WorkplaceType | "")} />
            <Select label="Seniority level" name="seniority_level" placeholder="Select seniority" value={form.seniority_level} error={fieldErrors.seniority_level} options={seniorityOptions} onChange={(event) => updateField("seniority_level", event.target.value as SeniorityLevel | "")} />
          </div>
        ) : null}

        {activeStep === 2 || mode === "edit" ? (
          <div className={styles.formGrid}>
            <Input label="Salary currency" name="salary_currency" value={form.salary_currency} error={fieldErrors.salary_currency} onChange={(event) => updateField("salary_currency", event.target.value)} />
            <Input label="Salary min" name="salary_min" inputMode="numeric" value={form.salary_min} error={fieldErrors.salary_min} onChange={(event) => updateField("salary_min", event.target.value)} />
            <Input label="Salary max" name="salary_max" inputMode="numeric" value={form.salary_max} error={fieldErrors.salary_max} onChange={(event) => updateField("salary_max", event.target.value)} />
            <Textarea className={styles.full} label="Description" name="description" rows={5} value={form.description} error={fieldErrors.description} onChange={(event) => updateField("description", event.target.value)} />
            <div className={styles.full}>
              <span className={styles.reqLabel}>Requirements</span>
              <p className={styles.reqHelper}>Add at least 3 requirements candidates should meet.</p>
              <div className={styles.reqInlineForm}>
                <Input
                  ref={reqInputRef}
                  label="Add requirement"
                  name="requirement_input"
                  value={reqInput}
                  onChange={(event) => { setReqInput(event.target.value); setReqDuplicateError(""); }}
                  onKeyDown={(event) => { if (event.key === "Enter") { event.preventDefault(); handleAddReq(); } }}
                />
                <Button type="button" onClick={handleAddReq}>
                  Add
                </Button>
              </div>
              {reqDuplicateError ? <p className={styles.reqDuplicateError}>{reqDuplicateError}</p> : null}
              {form.requirements.length === 0 ? (
                <p className={styles.emptyText}>No requirements added yet.</p>
              ) : (
                <div className={styles.pillList}>
                  {form.requirements.map((req, index) => (
                    <span key={index} className={styles.pill}>
                      {req}
                      <button type="button" onClick={() => handleRemoveReq(index)}>
                        Remove
                      </button>
                    </span>
                  ))}
                </div>
              )}
              <p className={form.requirements.length >= 3 ? styles.reqCounterOk : styles.reqCounter}>
                {form.requirements.length}/3 requirements added
              </p>
              {fieldErrors.requirements ? <p className={styles.reqError}>{fieldErrors.requirements}</p> : null}
            </div>
            <Textarea className={styles.full} label="Benefits" name="benefits" rows={4} value={form.benefits} error={fieldErrors.benefits} onChange={(event) => updateField("benefits", event.target.value)} />
          </div>
        ) : null}

        {activeStep === 3 ? (
          <div className={styles.preview}>
            <h2>{form.title || "Untitled vacancy"}</h2>
            <p>{[form.department, form.city, form.country].filter(Boolean).join(" · ") || "Location and department not set"}</p>
            <p>{[form.employment_type, form.workplace_type, form.seniority_level].filter(Boolean).join(" · ") || "Job attributes not set"}</p>
            <strong>{form.salary_min || form.salary_max ? `${form.salary_min || "0"} - ${form.salary_max || "not set"} ${form.salary_currency}` : "Salary not listed"}</strong>
            <h3>Description</h3>
            <div className={styles.copyBlock}>{form.description || "No description yet."}</div>
            <h3>Requirements</h3>
            <div className={styles.copyBlock}>
              {form.requirements.length === 0
                ? "No requirements yet."
                : form.requirements.join("\n")}
            </div>
            <h3>Benefits</h3>
            <div className={styles.copyBlock}>{form.benefits || "No benefits yet."}</div>
          </div>
        ) : null}

        {activeStep === 4 ? (
          <div className={styles.preview}>
            <h2>Ready to publish?</h2>
            <p>All checklist items must be complete before publishing.</p>
            <ul className={styles.publishChecklist}>
              <li className={form.title.trim().length >= 2 ? styles.checkOk : styles.checkFail}>
                <strong>Job title:</strong>{" "}
                {form.title.trim().length >= 2 ? form.title.trim() : "Missing — required"}
              </li>
              <li className={form.department.trim().length >= 2 ? styles.checkOk : styles.checkFail}>
                <strong>Department:</strong>{" "}
                {form.department.trim().length >= 2 ? form.department.trim() : "Missing — required"}
              </li>
              <li className={form.employment_type ? styles.checkOk : styles.checkFail}>
                <strong>Employment type:</strong>{" "}
                {form.employment_type || "Missing — required"}
              </li>
              <li className={form.workplace_type ? styles.checkOk : styles.checkFail}>
                <strong>Workplace type:</strong>{" "}
                {form.workplace_type || "Missing — required"}
              </li>
              {form.workplace_type !== "remote" ? (
                <>
                  <li className={form.city.trim().length >= 2 ? styles.checkOk : styles.checkFail}>
                    <strong>City:</strong>{" "}
                    {form.city.trim().length >= 2 ? form.city.trim() : "Missing — required for non-remote"}
                  </li>
                  <li className={form.country.trim().length >= 2 ? styles.checkOk : styles.checkFail}>
                    <strong>Country:</strong>{" "}
                    {form.country.trim().length >= 2 ? form.country.trim() : "Missing — required for non-remote"}
                  </li>
                </>
              ) : null}
              <li className={form.description.trim() ? styles.checkOk : styles.checkFail}>
                <strong>Description:</strong>{" "}
                {form.description.trim() ? "Complete" : "Missing — required"}
              </li>
              <li className={form.salary_max.trim() ? styles.checkOk : styles.checkFail}>
                <strong>Salary max:</strong>{" "}
                {form.salary_max.trim()
                  ? `${form.salary_max} ${form.salary_currency}`
                  : "Missing — required before publishing"}
              </li>
              <li className={form.requirements.length >= 3 ? styles.checkOk : styles.checkFail}>
                <strong>Requirements:</strong>{" "}
                {form.requirements.length}/3 added
                {form.requirements.length < 3 ? " — add more in step 2" : ""}
              </li>
            </ul>
            {Object.keys(validateBasicsStep(form)).length > 0 || Object.keys(validateDetailsStep(form)).length > 0 ? (
              <p className={styles.inlineWarning}>
                Some required fields are incomplete. Go back to fix them before publishing.
              </p>
            ) : null}
          </div>
        ) : null}

        <div className={styles.actions}>
          <Button type="button" variant="secondary" onClick={() => router.back()}>
            {activeStep === 1 || mode === "edit" ? "Back" : "Cancel"}
          </Button>
          {mode === "create" && activeStep > 1 ? (
            <Button type="button" variant="secondary" onClick={() => setStep((current) => Math.max(1, current - 1))}>
              Previous
            </Button>
          ) : null}
          <Button type="button" variant="secondary" loading={isSaving} onClick={() => saveDraft()}>
            {mode === "create" ? "Save draft" : "Save changes"}
          </Button>
          {mode === "create" && activeStep < 4 ? (
            <Button type="button" onClick={handleContinue}>
              Continue
            </Button>
          ) : null}
          {mode === "create" && activeStep === 4 ? (
            <Button type="button" loading={isSaving} onClick={handlePublish}>
              Publish vacancy
            </Button>
          ) : null}
        </div>
      </section>
    </form>
  );
}
