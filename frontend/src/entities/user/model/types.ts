export type UserRole = "candidate" | "recruiter";

export type User = {
  id: string;
  email: string;
  role: UserRole;
  status: string;
  firstName?: string;
  lastName?: string;
  avatarFileId?: string;
  avatarUrl?: string;
  avatarFile?: {
    id: string;
    originalName: string;
    url?: string;
    mimeType: string;
    sizeBytes: number;
    purpose: string;
    createdAt: string;
  };
  emailVerifiedAt?: string;
};

export type UserDto = {
  id: string;
  email: string;
  role: UserRole;
  status: string;
  first_name?: string;
  last_name?: string;
  avatar_file_id?: string;
  avatar_url?: string;
  avatar_file?: {
    id: string;
    original_name: string;
    url?: string;
    mime_type: string;
    size_bytes: number;
    purpose: string;
    created_at: string;
  };
  email_verified_at?: string;
};

export function mapUser(dto: UserDto): User {
  return {
    id: dto.id,
    email: dto.email,
    role: dto.role,
    status: dto.status,
    firstName: dto.first_name || undefined,
    lastName: dto.last_name || undefined,
    avatarFileId: dto.avatar_file_id,
    avatarUrl: dto.avatar_url,
    avatarFile: dto.avatar_file
      ? {
          id: dto.avatar_file.id,
          originalName: dto.avatar_file.original_name,
          url: dto.avatar_file.url,
          mimeType: dto.avatar_file.mime_type,
          sizeBytes: dto.avatar_file.size_bytes,
          purpose: dto.avatar_file.purpose,
          createdAt: dto.avatar_file.created_at
        }
      : undefined,
    emailVerifiedAt: dto.email_verified_at
  };
}
