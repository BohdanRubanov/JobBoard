import type { UserRole } from "@/entities/user/model/types";

export function getDefaultAuthenticatedPath(role: UserRole): string {
  return role === "recruiter" ? "/recruiter" : "/candidate";
}
