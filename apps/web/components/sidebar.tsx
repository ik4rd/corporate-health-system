import { Icon } from "@/components/icons";
import { Logo } from "@/components/logo";
import { cn } from "@/lib/cn";
import { NAV_BY_ROLE, roleLabel } from "@/lib/config";
import type { Me } from "@/lib/types";

function SidebarNav({ me, pathname }: { me: Me; pathname: string }) {
  return (
    <nav aria-label={roleLabel(me.role)} className="flex-1 space-y-0.5 px-3">
      {NAV_BY_ROLE[me.role].map((item) => {
        const active =
          pathname === item.href || pathname.startsWith(`${item.href}/`);
        return (
          <a
            key={item.href}
            href={item.href}
            className={cn(
              "flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-300",
              active
                ? "bg-white/10 text-white"
                : "text-brand-100 hover:bg-white/5 hover:text-white",
            )}
            aria-current={active ? "page" : undefined}
          >
            <Icon name={item.icon} className="h-[18px] w-[18px]" />
            {item.label}
          </a>
        );
      })}
    </nav>
  );
}

export function Sidebar({ me, pathname }: { me: Me; pathname: string }) {
  return (
    <aside className="hidden w-60 shrink-0 flex-col bg-brand-900 text-brand-50 md:flex">
      <div className="flex items-center gap-2.5 px-5 pb-5 pt-6">
        <Logo />
        <span className="text-base font-semibold text-white">Wellora</span>
      </div>
      <div className="mx-4 mb-4 border-b border-white/10" />
      <div className="mx-5 mb-3 min-w-0">
        <p className="truncate text-sm font-medium text-white">{me.email}</p>
        <p className="mt-0.5 truncate text-xs text-brand-200">
          {me.organization.name}
        </p>
      </div>
      <SidebarNav me={me} pathname={pathname} />
    </aside>
  );
}

export function MobileNav({ me, pathname }: { me: Me; pathname: string }) {
  return (
    <nav
      aria-label={roleLabel(me.role)}
      className="flex gap-1 overflow-x-auto border-b border-slate-200 bg-white px-2 py-1.5 md:hidden"
    >
      {NAV_BY_ROLE[me.role].map((item) => {
        const active =
          pathname === item.href || pathname.startsWith(`${item.href}/`);
        return (
          <a
            key={item.href}
            href={item.href}
            className={cn(
              "flex shrink-0 items-center gap-1.5 rounded-md px-2.5 py-1.5 text-xs font-medium transition-colors",
              active
                ? "bg-brand-50 text-brand-800"
                : "text-slate-600 hover:bg-slate-50",
            )}
            aria-current={active ? "page" : undefined}
          >
            <Icon name={item.icon} className="h-4 w-4" />
            {item.label}
          </a>
        );
      })}
    </nav>
  );
}
