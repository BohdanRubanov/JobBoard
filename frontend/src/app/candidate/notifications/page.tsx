"use client";

import { useT } from "@/shared/i18n";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

import { NotificationsList } from "../../notifications/NotificationsContent";

export default function CandidateNotificationsPage() {
  const t = useT();
  return (
    <>
      <DashboardPageHeading title={t.candidate.notifications.title} subtitle={t.candidate.notifications.subtitle} />
      <NotificationsList />
    </>
  );
}
