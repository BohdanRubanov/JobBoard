"use client";

import { DashboardPageHeading } from "@/widgets/dashboard-shell";

import { NotificationsList } from "../../notifications/NotificationsContent";

export default function CandidateNotificationsPage() {
  return (
    <>
      <DashboardPageHeading title="Notifications" subtitle="Recent account and job-search updates." />
      <NotificationsList />
    </>
  );
}
