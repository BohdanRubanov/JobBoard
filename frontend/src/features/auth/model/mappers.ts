import { mapUser } from "@/entities/user/model/types";

import type { AuthResult, AuthResultDto, AuthTokens, AuthTokensDto, LoginResult, LoginResultDto } from "./types";

export function mapAuthTokens(dto: AuthTokensDto): AuthTokens {
  return {
    accessToken: dto.access_token,
    accessTokenExpiresAt: dto.access_token_expires_at,
    refreshToken: dto.refresh_token,
    refreshTokenExpiresAt: dto.refresh_token_expires_at,
    sessionId: dto.session_id
  };
}

export function mapAuthResult(dto: AuthResultDto): AuthResult {
  return {
    user: mapUser(dto.user),
    tokens: mapAuthTokens(dto.tokens)
  };
}

export function mapLoginResult(dto: LoginResultDto): LoginResult {
  if (dto.requires_2fa) {
    return {
      user: mapUser(dto.user),
      requires2FA: true,
      tempToken: dto.temp_token ?? ""
    };
  }

  if (!dto.tokens) {
    throw new Error("Login response did not include tokens.");
  }

  return {
    user: mapUser(dto.user),
    tokens: mapAuthTokens(dto.tokens)
  };
}
