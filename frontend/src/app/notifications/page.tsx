"use client";

import { useAppSelector } from "@/app/store/hooks";
import { RequireAuthenticated } from "@/features/auth/ui";
import { DashboardShell } from "@/widgets/dashboard-shell";

import { text } from "@/shared/text";

import { NotificationsList } from "./NotificationsContent";

function NotificationsContent() {
  const role = useAppSelector((state) => state.auth.currentUser?.role ?? "candidate");

  return (
    <DashboardShell
      role={role}
      title={role === "recruiter" ? text.recruiter.notifications.title : text.candidate.notifications.title}
      subtitle={role === "recruiter" ? text.recruiter.notifications.subtitle : text.candidate.notifications.subtitle}
    >
      <NotificationsList />
    </DashboardShell>
  );
}

export default function NotificationsPage() {
  return (
    <RequireAuthenticated>
      <NotificationsContent />
    </RequireAuthenticated>
  );
}
