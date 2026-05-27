import { Suspense } from "react";

import { Loader } from "@/shared/ui";

import { JobsPage } from "./JobsPage";

export default function Page() {
  return (
    <Suspense fallback={<Loader label="Loading jobs" />}>
      <JobsPage />
    </Suspense>
  );
}
