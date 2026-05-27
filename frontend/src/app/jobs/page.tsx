import { Suspense } from "react";

import { text } from "@/shared/text";
import { Loader } from "@/shared/ui";

import { JobsPage } from "./JobsPage";

export default function Page() {
  return (
    <Suspense fallback={<Loader label={text.common.loading} />}>
      <JobsPage />
    </Suspense>
  );
}
