export function isEmail(value: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value.trim());
}

export function isNonEmpty(value: string): boolean {
  return value.trim().length > 0;
}

export function isMinLength(value: string, length: number): boolean {
  return value.length >= length;
}

export function isAllowedRole(value: string): value is "candidate" | "recruiter" {
  return value === "candidate" || value === "recruiter";
}

export function hasLetter(value: string): boolean {
  return /[A-Za-z]/.test(value);
}

export function hasDigit(value: string): boolean {
  return /\d/.test(value);
}
