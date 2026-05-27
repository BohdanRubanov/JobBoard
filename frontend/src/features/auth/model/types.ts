import type { User, UserDto, UserRole } from "@/entities/user/model/types";

export type AuthTokens = {
  accessToken: string;
  accessTokenExpiresAt: number;
  refreshToken: string;
  refreshTokenExpiresAt: number;
  sessionId: string;
};

export type AuthTokensDto = {
  access_token: string;
  access_token_expires_at: number;
  refresh_token: string;
  refresh_token_expires_at: number;
  session_id: string;
};

export type AuthResult = {
  user: User;
  tokens: AuthTokens;
};

export type AuthResultDto = {
  user: UserDto;
  tokens: AuthTokensDto;
};

export type TwoFactorChallenge = {
  user: User;
  requires2FA: true;
  tempToken: string;
};

export type LoginResult = AuthResult | TwoFactorChallenge;

export type LoginResultDto = {
  user: UserDto;
  tokens?: AuthTokensDto;
  requires_2fa?: boolean;
  temp_token?: string;
};

export type RegisterRequest = {
  email: string;
  password: string;
  role: UserRole;
  first_name: string;
  last_name: string;
  company_name?: string;
};

export type LoginRequest = {
  email: string;
  password: string;
};

export type GoogleAuthRequest = {
  credential: string;
  role?: UserRole;
};

export type VerifyTwoFactorRequest = {
  temp_token: string;
  code: string;
};

export type ForgotPasswordRequest = {
  email: string;
};

export type ResetPasswordRequest = {
  token: string;
  new_password: string;
};

export type VerifyEmailRequest = {
  token: string;
};
