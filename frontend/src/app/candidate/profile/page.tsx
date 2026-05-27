"use client";

import { text } from "@/shared/text";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

import { CandidateProfileView } from "./CandidateProfileView";

export default function CandidateProfilePage() {
  return (
    <>
      <DashboardPageHeading
        title={text.candidate.profile.title}
        subtitle={text.candidate.profile.subtitle}
      />
      <CandidateProfileView />
    </>
  );
}
