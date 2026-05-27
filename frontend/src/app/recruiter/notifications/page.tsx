"use client";

import { DashboardPageHeading } from "@/widgets/dashboard-shell";

import { NotificationsList } from "../../notifications/NotificationsContent";

export default function RecruiterNotificationsPage() {
  return (
    <>
      <DashboardPageHeading title="Notifications" subtitle="Recent hiring and account activity." />
      <NotificationsList />
    </>
  );
}
