"use client";

import { useT } from "@/shared/i18n";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

import { NotificationsList } from "../../notifications/NotificationsContent";

export default function RecruiterNotificationsPage() {
  const t = useT();
  return (
    <>
      <DashboardPageHeading title={t.recruiter.notifications.title} subtitle={t.recruiter.notifications.subtitle} />
      <NotificationsList />
    </>
  );
}
