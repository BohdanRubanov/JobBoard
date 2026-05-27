"use client";

import { DashboardPageHeading } from "@/widgets/dashboard-shell";

import { CandidateProfileView } from "./CandidateProfileView";

export default function CandidateProfilePage() {
  return (
    <>
      <DashboardPageHeading
        title="Candidate profile"
        subtitle="Review the profile recruiters see when you apply."
      />
      <CandidateProfileView />
    </>
  );
}
