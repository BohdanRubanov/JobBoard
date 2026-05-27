"use client";

import { useAppSelector } from "@/app/store/hooks";
import { RequireAuthenticated } from "@/features/auth/ui";
import { DashboardShell } from "@/widgets/dashboard-shell";

import { NotificationsList } from "./NotificationsContent";

function NotificationsContent() {
  const role = useAppSelector((state) => state.auth.currentUser?.role ?? "candidate");

  return (
    <DashboardShell role={role} title="Notifications" subtitle="Recent account and hiring activity will appear here.">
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
