export type RecruiterProfile = {
  userId: string;
  companyId: string;
  firstName: string;
  lastName: string;
  jobTitle: string;
  phone: string;
  avatarFileId?: string;
  avatarUrl?: string;
  createdAt: string;
  updatedAt: string;
};

export type RecruiterProfileDto = {
  user_id: string;
  company_id: string;
  first_name: string;
  last_name: string;
  job_title: string;
  phone: string;
  avatar_file_id?: string;
  avatar_url?: string;
  created_at: string;
  updated_at: string;
};

export type UpdateRecruiterProfileRequest = {
  first_name: string;
  last_name: string;
  job_title: string;
  phone: string;
};

export function mapRecruiterProfile(dto: RecruiterProfileDto): RecruiterProfile {
  return {
    userId: dto.user_id,
    companyId: dto.company_id,
    firstName: dto.first_name,
    lastName: dto.last_name,
    jobTitle: dto.job_title,
    phone: dto.phone,
    avatarFileId: dto.avatar_file_id,
    avatarUrl: dto.avatar_url,
    createdAt: dto.created_at,
    updatedAt: dto.updated_at
  };
}
