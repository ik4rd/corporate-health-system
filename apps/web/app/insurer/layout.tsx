import { ProtectedShell } from "@/components/protected-shell";

export default function InsurerLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return <ProtectedShell role="INSURER">{children}</ProtectedShell>;
}
