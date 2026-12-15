import type { Role } from "./types";

export function roleFromPath(pathname: string): Role | null {
  if (pathname.startsWith("/employee")) {
    return "EMPLOYEE";
  }
  if (pathname.startsWith("/employer")) {
    return "EMPLOYER";
  }
  if (pathname.startsWith("/insurer")) {
    return "INSURER";
  }
  return null;
}
