"use client";

import { text } from "@/shared/text";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

import { NotificationsList } from "../../notifications/NotificationsContent";

export default function CandidateNotificationsPage() {
  return (
    <>
      <DashboardPageHeading title={text.candidate.notifications.title} subtitle={text.candidate.notifications.subtitle} />
      <NotificationsList />
    </>
  );
}
