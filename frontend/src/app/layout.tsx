import type { Metadata } from "next";
import { Playfair_Display } from "next/font/google";
import type { ReactNode } from "react";

import { AppShell } from "@/app/AppShell";
import { AppProviders } from "@/app/providers/AppProviders";

import "./styles/globals.scss";

const playfair = Playfair_Display({
  subsets: ["latin"],
  variable: "--font-serif",
  style: ["normal", "italic"],
  display: "swap"
});

export const metadata: Metadata = {
  title: "JobBoard",
  description: "Платформа для пошуку роботи кандидатами та рекрутерами"
};

type RootLayoutProps = {
  children: ReactNode;
};

export default function RootLayout({ children }: RootLayoutProps) {
  return (
    <html lang="uk" className={playfair.variable}>
      <body>
        <AppProviders>
          <AppShell>{children}</AppShell>
        </AppProviders>
      </body>
    </html>
  );
}
