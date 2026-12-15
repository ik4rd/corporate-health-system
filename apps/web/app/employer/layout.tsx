import { ProtectedShell } from "@/components/protected-shell";

export default function EmployerLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return <ProtectedShell role="EMPLOYER">{children}</ProtectedShell>;
}
