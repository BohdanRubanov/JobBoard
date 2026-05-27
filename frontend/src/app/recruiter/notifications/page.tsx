"use client";

import { text } from "@/shared/text";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

import { NotificationsList } from "../../notifications/NotificationsContent";

export default function RecruiterNotificationsPage() {
  return (
    <>
      <DashboardPageHeading title={text.recruiter.notifications.title} subtitle={text.recruiter.notifications.subtitle} />
      <NotificationsList />
    </>
  );
}
