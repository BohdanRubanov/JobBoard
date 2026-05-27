import { createSlice, type PayloadAction } from "@reduxjs/toolkit";

import type { User } from "@/entities/user/model/types";

import type { AuthResult, AuthTokens } from "./types";

type AuthState = {
  accessToken: string | null;
  refreshToken: string | null;
  sessionId: string | null;
  currentUser: User | null;
  hydrated: boolean;
};

export type StoredAuthState = Omit<AuthState, "hydrated">;

function isStoredUser(value: unknown): value is User {
  if (typeof value !== "object" || value === null) {
    return false;
  }

  const candidate = value as Partial<User>;
  return (
    typeof candidate.id === "string" &&
    typeof candidate.email === "string" &&
    (candidate.role === "candidate" || candidate.role === "recruiter") &&
    typeof candidate.status === "string"
  );
}

function readStoredUser(): User | null {
  if (typeof window === "undefined") {
    return null;
  }

  const raw = window.localStorage.getItem("current_user");
  if (!raw) {
    return null;
  }

  try {
    const parsed: unknown = JSON.parse(raw);
    return isStoredUser(parsed) ? parsed : null;
  } catch {
    return null;
  }
}

function createInitialState(): AuthState {
  return {
    accessToken: null,
    refreshToken: null,
    sessionId: null,
    currentUser: null,
    hydrated: false
  };
}

const authSlice = createSlice({
  name: "auth",
  initialState: createInitialState(),
  reducers: {
    hydrateAuth: (state, action: PayloadAction<StoredAuthState>) => {
      state.accessToken = action.payload.accessToken;
      state.refreshToken = action.payload.refreshToken;
      state.sessionId = action.payload.sessionId;
      state.currentUser = action.payload.currentUser;
      state.hydrated = true;
    },
    setCurrentUser: (state, action: PayloadAction<User>) => {
      state.currentUser = action.payload;
      state.hydrated = true;

      if (typeof window !== "undefined") {
        window.localStorage.setItem("current_user", JSON.stringify(action.payload));
      }
    },
    setAuthResult: (state, action: PayloadAction<AuthResult>) => {
      state.currentUser = action.payload.user;
      state.accessToken = action.payload.tokens.accessToken;
      state.refreshToken = action.payload.tokens.refreshToken;
      state.sessionId = action.payload.tokens.sessionId;
      state.hydrated = true;

      if (typeof window !== "undefined") {
        window.localStorage.setItem("access_token", action.payload.tokens.accessToken);
        window.localStorage.setItem("refresh_token", action.payload.tokens.refreshToken);
        window.localStorage.setItem("session_id", action.payload.tokens.sessionId);
        window.localStorage.setItem("current_user", JSON.stringify(action.payload.user));
      }
    },
    setCredentials: (state, action: PayloadAction<AuthTokens>) => {
      state.accessToken = action.payload.accessToken;
      state.refreshToken = action.payload.refreshToken;
      state.sessionId = action.payload.sessionId;
      state.hydrated = true;

      if (typeof window !== "undefined") {
        window.localStorage.setItem("access_token", action.payload.accessToken);
        window.localStorage.setItem("refresh_token", action.payload.refreshToken);
        window.localStorage.setItem("session_id", action.payload.sessionId);
      }
    },
    clearCredentials: (state) => {
      state.accessToken = null;
      state.refreshToken = null;
      state.sessionId = null;
      state.currentUser = null;
      state.hydrated = true;

      if (typeof window !== "undefined") {
        window.localStorage.removeItem("access_token");
        window.localStorage.removeItem("refresh_token");
        window.localStorage.removeItem("session_id");
        window.localStorage.removeItem("current_user");
      }
    }
  }
});

export function readStoredAuthState(): StoredAuthState {
  if (typeof window === "undefined") {
    return {
      accessToken: null,
      refreshToken: null,
      sessionId: null,
      currentUser: null
    };
  }

  return {
    accessToken: window.localStorage.getItem("access_token"),
    refreshToken: window.localStorage.getItem("refresh_token"),
    sessionId: window.localStorage.getItem("session_id"),
    currentUser: readStoredUser()
  };
}

export const { hydrateAuth, setCurrentUser, setAuthResult, setCredentials, clearCredentials } = authSlice.actions;
export const authReducer = authSlice.reducer;
