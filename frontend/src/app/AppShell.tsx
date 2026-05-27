"use client";

import { usePathname } from "next/navigation";
import type { ReactNode } from "react";

import { Footer } from "@/widgets/footer";
import { PublicHeader } from "@/widgets/public-header";

type AppShellProps = {
  children: ReactNode;
};

export function AppShell({ children }: AppShellProps) {
  const pathname = usePathname();
  const isAuthPage = pathname?.startsWith("/auth") ?? false;
  const isAdminPage = pathname?.startsWith("/admin") ?? false;
  const showFooter = pathname === "/" || pathname === "/404";

  return (
    <div className="page-shell">
      {!isAuthPage && !isAdminPage ? <PublicHeader /> : null}
      <main className="page-main">{children}</main>
      {showFooter ? <Footer /> : null}
    </div>
  );
}
