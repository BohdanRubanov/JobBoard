export type FileAsset = {
  id: string;
  originalName: string;
  url?: string;
  mimeType: string;
  sizeBytes: number;
  purpose: string;
  createdAt: string;
};

export type FileAssetDto = {
  id: string;
  original_name: string;
  url?: string;
  mime_type: string;
  size_bytes: number;
  purpose: string;
  created_at: string;
};

export type CandidateProfile = {
  userId: string;
  firstName: string;
  lastName: string;
  headline: string;
  bio: string;
  phone: string;
  city: string;
  country: string;
  currentTitle: string;
  yearsExperience?: number;
  expectedSalaryMin?: number;
  expectedSalaryMax?: number;
  salaryCurrency: string;
  linkedinUrl: string;
  portfolioUrl: string;
  avatarFileId?: string;
  avatarUrl?: string;
  avatarFile?: FileAsset;
  resumeFileId?: string;
  resumeFile?: FileAsset;
  createdAt: string;
  updatedAt: string;
};

export type CandidateProfileDto = {
  user_id: string;
  first_name: string;
  last_name: string;
  headline: string;
  bio: string;
  phone: string;
  city: string;
  country: string;
  current_title: string;
  years_experience?: number;
  expected_salary_min?: number;
  expected_salary_max?: number;
  salary_currency: string;
  linkedin_url: string;
  portfolio_url: string;
  avatar_file_id?: string;
  avatar_url?: string;
  avatar_file?: FileAssetDto;
  resume_file_id?: string;
  resume_file?: FileAssetDto;
  created_at: string;
  updated_at: string;
};

export type UpdateCandidateProfileRequest = {
  first_name: string;
  last_name: string;
  headline: string;
  bio: string;
  phone: string;
  city: string;
  country: string;
  current_title: string;
  years_experience?: number;
  expected_salary_min?: number;
  expected_salary_max?: number;
  salary_currency: string;
  linkedin_url: string;
  portfolio_url: string;
};

export type CandidateSkill = {
  id: string;
  name: string;
  createdAt: string;
};

export type CandidateSkillDto = {
  id: string;
  name: string;
  created_at: string;
};

export type CandidateExperience = {
  id: string;
  title: string;
  company: string;
  startDate: string;
  endDate: string;
  description: string;
  createdAt: string;
  updatedAt: string;
};

export type CandidateExperienceDto = {
  id: string;
  title: string;
  company: string;
  start_date: string;
  end_date: string;
  description: string;
  created_at: string;
  updated_at: string;
};

export type CandidateEducation = {
  id: string;
  institution: string;
  degree: string;
  fieldOfStudy: string;
  startYear?: number;
  endYear?: number;
  createdAt: string;
  updatedAt: string;
};

export type CandidateEducationDto = {
  id: string;
  institution: string;
  degree: string;
  field_of_study: string;
  start_year?: number;
  end_year?: number;
  created_at: string;
  updated_at: string;
};

export type CandidateSkillRequest = {
  name: string;
};

export type CandidateExperienceRequest = {
  title: string;
  company: string;
  start_date: string;
  end_date: string;
  description: string;
};

export type CandidateEducationRequest = {
  institution: string;
  degree: string;
  field_of_study: string;
  start_year?: number;
  end_year?: number;
};

export function mapFileAsset(dto: FileAssetDto): FileAsset {
  return {
    id: dto.id,
    originalName: dto.original_name,
    url: dto.url,
    mimeType: dto.mime_type,
    sizeBytes: dto.size_bytes,
    purpose: dto.purpose,
    createdAt: dto.created_at
  };
}

export function mapCandidateProfile(dto: CandidateProfileDto): CandidateProfile {
  return {
    userId: dto.user_id,
    firstName: dto.first_name,
    lastName: dto.last_name,
    headline: dto.headline,
    bio: dto.bio,
    phone: dto.phone,
    city: dto.city,
    country: dto.country,
    currentTitle: dto.current_title,
    yearsExperience: dto.years_experience,
    expectedSalaryMin: dto.expected_salary_min,
    expectedSalaryMax: dto.expected_salary_max,
    salaryCurrency: dto.salary_currency,
    linkedinUrl: dto.linkedin_url,
    portfolioUrl: dto.portfolio_url,
    avatarFileId: dto.avatar_file_id,
    avatarUrl: dto.avatar_url,
    avatarFile: dto.avatar_file ? mapFileAsset(dto.avatar_file) : undefined,
    resumeFileId: dto.resume_file_id,
    resumeFile: dto.resume_file ? mapFileAsset(dto.resume_file) : undefined,
    createdAt: dto.created_at,
    updatedAt: dto.updated_at
  };
}

export function mapCandidateSkill(dto: CandidateSkillDto): CandidateSkill {
  return {
    id: dto.id,
    name: dto.name,
    createdAt: dto.created_at
  };
}

export function mapCandidateExperience(dto: CandidateExperienceDto): CandidateExperience {
  return {
    id: dto.id,
    title: dto.title,
    company: dto.company,
    startDate: dto.start_date,
    endDate: dto.end_date,
    description: dto.description,
    createdAt: dto.created_at,
    updatedAt: dto.updated_at
  };
}

export function mapCandidateEducation(dto: CandidateEducationDto): CandidateEducation {
  return {
    id: dto.id,
    institution: dto.institution,
    degree: dto.degree,
    fieldOfStudy: dto.field_of_study,
    startYear: dto.start_year,
    endYear: dto.end_year,
    createdAt: dto.created_at,
    updatedAt: dto.updated_at
  };
}
