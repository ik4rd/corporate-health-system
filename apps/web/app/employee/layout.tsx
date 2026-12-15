import { ProtectedShell } from "@/components/protected-shell";

export default function EmployeeLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return <ProtectedShell role="EMPLOYEE">{children}</ProtectedShell>;
}
