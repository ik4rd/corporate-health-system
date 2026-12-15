import type { SVGProps } from "react";

const paths = {
  dashboard: "M4 13h6V4H4v9Zm0 7h6v-5H4v5Zm10 0h6V11h-6v9Zm0-16v5h6V4h-6Z",
  profile: "M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8Zm-7 8a7 7 0 0 1 14 0",
  survey: "M9 4h6v3H9V4Zm-4 3h3m8 0h3v13H5V7Zm3 5h8M8 16h5",
  activity: "M3 12h3l2-5 3 10 2-6 2 3h6",
  risk: "M12 3 3 8v8l9 5 9-5V8l-9-5Zm0 5v5m0 3v.5",
  recommendations:
    "M9 18h6m-5 3h4M12 3a6 6 0 0 0-4 10.5V16h8v-2.5A6 6 0 0 0 12 3Z",
  analytics: "M4 20V10m5 10V4m5 16v-7m5 7V7",
  cohorts:
    "M9 11a3 3 0 1 0 0-6 3 3 0 0 0 0 6Zm7 0a3 3 0 1 0 0-6 3 3 0 0 0 0 6ZM3 20a6 6 0 0 1 12 0m1-3a6 6 0 0 1 5 3",
  trends: "M4 17l5-5 4 3 7-8m0 0h-4m4 0v4",
  quality: "M12 3 4 6v6c0 5 3.5 8 8 9 4.5-1 8-4 8-9V6l-8-3Zm-3 9 2 2 4-4",
  programs: "M4 7h16M4 12h16M4 17h10m4 0 2 2 3-3",
  scenario: "M4 4h16v12H4V4Zm4 16h8m-4-4v4M8 12l3-3 2 2 3-4",
  logout: "M15 12H4m4-4-4 4 4 4m3-11h6a1 1 0 0 1 1 1v12a1 1 0 0 1-1 1h-6",
  info: "M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18Zm0-13h.01M11 12h1v5h1",
} as const;

export type IconName = keyof typeof paths;

export function Icon({
  name,
  filled = false,
  ...props
}: SVGProps<SVGSVGElement> & { name: IconName; filled?: boolean }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill={filled ? "currentColor" : "none"}
      stroke="currentColor"
      strokeWidth={1.7}
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      {...props}
    >
      <path d={paths[name]} />
    </svg>
  );
}
