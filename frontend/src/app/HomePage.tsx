"use client";

import Image from "next/image";
import Link from "next/link";
import { useRouter } from "next/navigation";

import { useAppSelector } from "@/app/store/hooks";
import { useListCompaniesQuery } from "@/entities/company/api/companiesApi";
import type { Company } from "@/entities/company/model/types";
import {
  useGetHomeStatsQuery,
  useListCategoryStatsQuery,
  useListSalaryInsightsQuery,
  useListVacanciesQuery
} from "@/entities/vacancy/api/vacanciesApi";
import type { Vacancy } from "@/entities/vacancy/model/types";
import {
  formatPublishedDate,
  formatVacancySalary,
  formatVacancyLocation
} from "@/entities/vacancy/model/format";
import { getApiErrorMessage } from "@/shared/api/error";
import { text } from "@/shared/text";
import { Button, CompanyLogo, ErrorState, Skeleton } from "@/shared/ui";
import { SearchBar } from "@/shared/ui/SearchBar";

import { careerArticles } from "./career-advice/articles";
import styles from "./HomePage.module.scss";

/* ── SVG icons ─────────────────────────────────────── */

function BriefcaseIcon() {
  return (
    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <rect x="2" y="7" width="20" height="14" rx="2" ry="2" />
      <path d="M16 7V5a2 2 0 0 0-2-2h-4a2 2 0 0 0-2 2v2" />
    </svg>
  );
}

function BuildingIcon() {
  return (
    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z" />
      <polyline points="9 22 9 12 15 12 15 22" />
    </svg>
  );
}

function ChartIcon() {
  return (
    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <polyline points="22 12 18 12 15 21 9 3 6 12 2 12" />
    </svg>
  );
}

function BookOpenIcon() {
  return (
    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M2 3h6a4 4 0 0 1 4 4v14a3 3 0 0 0-3-3H2z" />
      <path d="M22 3h-6a4 4 0 0 0-4 4v14a3 3 0 0 1 3-3h7z" />
    </svg>
  );
}

function ArrowRightIcon() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M5 12h14M12 5l7 7-7 7" />
    </svg>
  );
}

function PlayCircleIcon() {
  return (
    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <circle cx="12" cy="12" r="10" />
      <polygon points="10 8 16 12 10 16 10 8" />
    </svg>
  );
}

/* ── Inline compact job row ─────────────────────────── */

function CompactJobRow({ vacancy }: { vacancy: Vacancy }) {
  const salary = formatVacancySalary(vacancy);
  const location = formatVacancyLocation(vacancy);
  const postedAt = formatPublishedDate(vacancy.publishedAt);

  return (
    <Link href={`/jobs/${vacancy.id}`} className={styles.jobRow}>
      <CompanyLogo name={vacancy.company.name} logoUrl={vacancy.company.logoUrl} size="sm" className={styles.jobInitial} />
      <span className={styles.jobInfo}>
        <strong className={styles.jobTitle}>{vacancy.title}</strong>
        <span className={styles.jobMeta}>
          {vacancy.company.name}
          {location ? ` · ${location}` : ""}
        </span>
      </span>
      <span className={styles.jobRight}>
        {salary ? <span className={styles.jobSalary}>{salary}</span> : null}
        {postedAt ? <span className={styles.jobPosted}>{postedAt}</span> : null}
      </span>
    </Link>
  );
}

/* ── Category icon map ─────────────────────────────── */

function CategoryIcon({ categoryKey }: { categoryKey: string }) {
  const icons: Record<string, string> = {
    engineering: "⚙️",
    design: "🎨",
    marketing: "📢",
    sales: "💼",
    finance: "💰",
    operations: "🔧",
    data: "📊",
    hr: "👥",
    product: "📦",
    legal: "⚖️",
    healthcare: "🏥",
    education: "📚"
  };
  return <span className={styles.catEmoji} aria-hidden="true">{icons[categoryKey] ?? "🗂️"}</span>;
}

/* ── How It Works steps ────────────────────────────── */

function SearchIcon() {
  return (
    <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <circle cx="11" cy="11" r="8" />
      <path d="m21 21-4.35-4.35" />
    </svg>
  );
}

function FileTextIcon() {
  return (
    <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" />
      <polyline points="14 2 14 8 20 8" />
      <line x1="16" y1="13" x2="8" y2="13" />
      <line x1="16" y1="17" x2="8" y2="17" />
      <polyline points="10 9 9 9 8 9" />
    </svg>
  );
}

function CheckCircleIcon() {
  return (
    <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M22 11.08V12a10 10 0 1 1-5.93-9.14" />
      <polyline points="22 4 12 14.01 9 11.01" />
    </svg>
  );
}

const howItWorksIconBgs = ["#fff0ea", "#e8fbf8", "rgba(74, 18, 63, 0.08)"] as const;
const howItWorksIconColors = ["var(--color-coral-dark)", "var(--color-teal-deep)", "var(--color-wine)"] as const;
const howItWorksIcons = [<SearchIcon />, <FileTextIcon />, <CheckCircleIcon />] as const;

/* ── Auth-aware bottom CTA ──────────────────────────── */

function CtaBanner() {
  const currentUser = useAppSelector((state) => state.auth.currentUser);
  const hydrated = useAppSelector((state) => state.auth.hydrated);

  if (!hydrated) return null;

  if (currentUser?.role === "candidate") {
    return (
      <section className={`container ${styles.ctaSection}`}>
        <div className={styles.ctaCard}>
          <div className={styles.ctaCopy}>
            <h2 className={styles.ctaH2}>{text.home.cta.candidateTitle}</h2>
            <p className={styles.ctaText}>{text.home.cta.candidateDesc}</p>
          </div>
          <div className={styles.ctaActions}>
            <Button href="/jobs" size="lg">{text.home.cta.browseJobs}</Button>
            <Button href="/candidate/saved-jobs" variant="secondary" size="lg">{text.home.cta.savedJobs}</Button>
          </div>
        </div>
      </section>
    );
  }

  if (currentUser?.role === "recruiter") {
    return (
      <section className={`container ${styles.ctaSection}`}>
        <div className={styles.ctaCard}>
          <div className={styles.ctaCopy}>
            <h2 className={styles.ctaH2}>{text.home.cta.recruiterTitle}</h2>
            <p className={styles.ctaText}>{text.home.cta.recruiterDesc}</p>
          </div>
          <div className={styles.ctaActions}>
            <Button href="/recruiter/vacancies/create" size="lg">{text.home.cta.postVacancy}</Button>
            <Button href="/recruiter" variant="secondary" size="lg">{text.home.cta.myDashboard}</Button>
          </div>
        </div>
      </section>
    );
  }

  return (
    <section className={`container ${styles.ctaSection}`}>
      <div className={`${styles.ctaCard} ${styles.ctaGuest}`}>
        <div className={styles.ctaCopy}>
          <h2 className={styles.ctaH2}>{text.home.cta.guestTitle}</h2>
          <p className={styles.ctaText}>{text.home.cta.guestDesc}</p>
        </div>
        <div className={styles.ctaActions}>
          <Button href="/auth/sign-up" size="lg">{text.home.cta.createAccount}</Button>
          <Button href="/auth/sign-up?role=recruiter" variant="secondary" size="lg">{text.home.cta.postJob}</Button>
        </div>
      </div>
    </section>
  );
}

/* ── Pastel palette for categories ─────────────────── */

const catPastels = [
  { bg: "#FFF0EA", color: "#C2410C" },
  { bg: "#EFF6FF", color: "#1D4ED8" },
  { bg: "#F0FDF4", color: "#15803D" },
  { bg: "#FDF4FF", color: "#7E22CE" },
  { bg: "#FFFBEB", color: "#B45309" },
  { bg: "#F0FDFA", color: "#0F766E" },
  { bg: "#FFF1F2", color: "#BE123C" },
  { bg: "#F8FAFC", color: "#475569" }
];

/* ── Main page ─────────────────────────────────────── */

export function HomePage() {
  const router = useRouter();
  const { data, isLoading: jobsLoading, error: jobsError, refetch } = useListVacanciesQuery({ limit: 6, sort: "newest" });
  const { data: companiesData, isLoading: companiesLoading } = useListCompaniesQuery({ limit: 6 });
  const { data: salaryData, isLoading: salariesLoading } = useListSalaryInsightsQuery({ limit: 1 });
  const { data: categoryStats, isLoading: categoriesLoading, error: categoriesError } = useListCategoryStatsQuery();
  const { data: homeStats, isLoading: statsLoading, isError: statsError } = useGetHomeStatsQuery();

  const howItWorksSteps = [
    { number: "01", icon: howItWorksIcons[0], title: text.home.howItWorks.step1Title, description: text.home.howItWorks.step1Desc, iconBg: howItWorksIconBgs[0], iconColor: howItWorksIconColors[0] },
    { number: "02", icon: howItWorksIcons[1], title: text.home.howItWorks.step2Title, description: text.home.howItWorks.step2Desc, iconBg: howItWorksIconBgs[1], iconColor: howItWorksIconColors[1] },
    { number: "03", icon: howItWorksIcons[2], title: text.home.howItWorks.step3Title, description: text.home.howItWorks.step3Desc, iconBg: howItWorksIconBgs[2], iconColor: howItWorksIconColors[2] },
  ];

  const popularSearches = [
    { label: "UI/UX Designer", q: "UI/UX Designer" },
    { label: "Data Analyst", q: "Data Analyst" },
    { label: "Software Engineer", q: "Software Engineer" },
    { label: "Marketing Manager", q: "Marketing Manager" }
  ];

  function handleSearch({ q, city }: { q: string; city: string }) {
    const params = new URLSearchParams();
    if (q) params.set("q", q);
    if (city) params.set("city", city);
    const query = params.toString();
    router.push(query ? `/jobs?${query}` : "/jobs");
  }

  /* salary preview stat label */
  const avgSalary = salaryData?.items[0];

  return (
    <div className={styles.page}>

      {/* ══════ HERO ══════════════════════════════════ */}
      <section className={styles.heroSection}>
        <div className={`container ${styles.heroGrid}`}>

          {/* Left copy */}
          <div className={styles.heroCopy}>
            <p className={styles.eyebrow}>
              <span className={styles.eyebrowDot} aria-hidden="true" />
              {text.home.eyebrow}
            </p>

            <h1 className={styles.heroH1}>
              {text.home.heroH1}{" "}
              <em className={styles.heroItalic}>{text.home.heroItalic}</em>
            </h1>

            <p className={styles.heroSub}>
              {text.home.heroSub}
            </p>

            <div className={styles.searchWrap}>
              <SearchBar onSubmit={handleSearch} />
            </div>

            <div className={styles.popularRow}>
              <span className={styles.popularLabel}>{text.home.popular}</span>
              {popularSearches.map((s) => (
                <Link
                  key={s.q}
                  href={`/jobs?q=${encodeURIComponent(s.q)}`}
                  className={styles.popularChip}
                >
                  {s.label}
                </Link>
              ))}
            </div>

            <Link href="/career-advice" className={styles.resourcesCta}>
              <span className={styles.playIconWrap}>
                <PlayCircleIcon />
              </span>
              {text.home.exploreResources}
            </Link>
          </div>

          {/* Right illustration */}
          <div className={styles.heroVisual} aria-hidden="true">
            <span className={styles.decoBlob1} />
            <span className={styles.decoBlob2} />
            <Image
              src="/design/hero_woman_walking_right.png"
              alt="Woman walking confidently towards a bright career future"
              width={640}
              height={500}
              priority
              className={styles.heroImg}
            />
          </div>
        </div>
      </section>

      {/* ══════ STATS STRIP ═══════════════════════════ */}
      <div className={styles.statsWrap}>
        <div className={`container ${styles.statsStrip}`}>

          <div className={styles.statItem}>
            <span className={`${styles.statIconWrap} ${styles.iconCoral}`}>
              <BriefcaseIcon />
            </span>
            <div className={styles.statText}>
              <strong>
                {statsLoading ? "…" : statsError ? "—" : homeStats!.publishedRoles.toLocaleString()}
              </strong>
              <span>{text.home.stats.activeJobs}</span>
            </div>
          </div>

          <span className={styles.statDivider} aria-hidden="true" />

          <div className={styles.statItem}>
            <span className={`${styles.statIconWrap} ${styles.iconTeal}`}>
              <BuildingIcon />
            </span>
            <div className={styles.statText}>
              <strong>
                {statsLoading ? "…" : statsError ? "—" : homeStats!.companiesHiring.toLocaleString()}
              </strong>
              <span>{text.home.stats.hiringCompanies}</span>
            </div>
          </div>

          <span className={styles.statDivider} aria-hidden="true" />

          <div className={styles.statItem}>
            <span className={`${styles.statIconWrap} ${styles.iconGold}`}>
              <ChartIcon />
            </span>
            <div className={styles.statText}>
              <strong>
                {statsLoading ? "…" : statsError ? "—" : homeStats!.salaryBenchmarks.toLocaleString()}
              </strong>
              <span>{text.home.stats.salaryBenchmarks}</span>
            </div>
          </div>

          <span className={styles.statDivider} aria-hidden="true" />

          <div className={styles.statItem}>
            <span className={`${styles.statIconWrap} ${styles.iconPlum}`}>
              <BookOpenIcon />
            </span>
            <div className={styles.statText}>
              <strong>{careerArticles.length}</strong>
              <span>{text.home.stats.careerGuides}</span>
            </div>
          </div>

        </div>
      </div>

      {/* ══════ THREE-COLUMN SECTION ══════════════════ */}
      <section className={`container ${styles.threeCol}`}>

        {/* Col 1: Latest Job Openings */}
        <div className={styles.colCard}>
          <div className={styles.colHeader}>
            <h2 className={styles.colTitle}>{text.home.latestJobs}</h2>
            <Link href="/jobs" className={styles.viewAll}>
              {text.home.viewAllJobs} <ArrowRightIcon />
            </Link>
          </div>

          <div className={styles.jobList}>
            {jobsLoading ? (
              <Skeleton rows={5} />
            ) : jobsError ? (
              <ErrorState
                message={getApiErrorMessage(jobsError)}
                action={
                  <button type="button" onClick={() => refetch()} className={styles.retryBtn}>
                    {text.common.retry}
                  </button>
                }
              />
            ) : data && data.items.length > 0 ? (
              data.items.map((vacancy) => (
                <CompactJobRow key={vacancy.id} vacancy={vacancy} />
              ))
            ) : (
              <p className={styles.emptyMsg}>{text.home.noJobsYet}</p>
            )}
          </div>
        </div>

        {/* Col 2: Browse by Category */}
        <div className={styles.colCard}>
          <div className={styles.colHeader}>
            <h2 className={styles.colTitle}>{text.home.browseByCategory}</h2>
            <Link href="/jobs" className={styles.viewAll}>
              {text.home.viewAll} <ArrowRightIcon />
            </Link>
          </div>

          <div className={styles.catGrid}>
            {categoriesLoading ? (
              <Skeleton rows={4} />
            ) : categoriesError ? (
              <ErrorState message={text.home.couldNotLoadCategories} />
            ) : categoryStats && categoryStats.length > 0 ? (
              categoryStats.slice(0, 6).map((cat, i) => {
                const palette = catPastels[i % catPastels.length];
                return (
                  <Link
                    key={cat.key}
                    href={`/jobs?category=${encodeURIComponent(cat.key)}`}
                    className={styles.catCard}
                    style={{ "--cat-bg": palette.bg, "--cat-color": palette.color } as React.CSSProperties}
                  >
                    <CategoryIcon categoryKey={cat.key} />
                    <span className={styles.catInfo}>
                      <strong>{cat.label}</strong>
                      <small>{cat.openCount} {cat.openCount === 1 ? text.home.openRolesSingular : text.home.openRolesPlural}</small>
                    </span>
                  </Link>
                );
              })
            ) : null}
          </div>
        </div>

        {/* Col 3: Top Employers */}
        <div className={styles.colCard}>
          <div className={styles.colHeader}>
            <h2 className={styles.colTitle}>{text.home.topEmployers}</h2>
            <Link href="/companies" className={styles.viewAll}>
              {text.home.viewAll} <ArrowRightIcon />
            </Link>
          </div>

          <div className={styles.employersGrid}>
            {companiesLoading ? (
              <Skeleton rows={3} />
            ) : companiesData && companiesData.items.length > 0 ? (
              companiesData.items.map((company: Company) => (
                <Link
                  key={company.id}
                  href={`/companies/${company.id}`}
                  className={styles.employerTile}
                  title={company.name}
                >
                  <CompanyLogo name={company.name} logoUrl={company.logoUrl} size="sm" className={styles.employerInitial} />
                  <span className={styles.employerName}>{company.name}</span>
                  {company.openVacanciesCount > 0 ? (
                    <span className={styles.employerCount}>
                      {company.openVacanciesCount} {company.openVacanciesCount === 1 ? text.home.openRolesSingular : text.home.openRolesPlural}
                    </span>
                  ) : null}
                </Link>
              ))
            ) : (
              <p className={styles.emptyMsg}>{text.home.noCompanies}</p>
            )}
          </div>
        </div>

      </section>

      {/* ══════ PROMO CARDS ═══════════════════════════ */}
      <section className={`container ${styles.promoSection}`}>

        {/* Salary Guide */}
        <Link href="/salaries" className={`${styles.promoCard} ${styles.salaryPromo}`}>
          <div className={styles.promoContent}>
            <p className={styles.promoEyebrow}>{text.home.salaryGuide.eyebrow}</p>
            <h3 className={styles.promoH3}>{text.home.salaryGuide.title}</h3>
            <p className={styles.promoText}>
              {text.home.salaryGuide.desc}
            </p>
            {!salariesLoading && avgSalary ? (
              <div className={styles.salaryMiniCard}>
                <span className={styles.salaryMiniRole}>{avgSalary.roleTitle}</span>
                <strong className={styles.salaryMiniValue}>
                  {new Intl.NumberFormat("en-US", { style: "currency", currency: avgSalary.currency || "USD", maximumFractionDigits: 0 }).format(avgSalary.averageMin)}
                  {" – "}
                  {new Intl.NumberFormat("en-US", { style: "currency", currency: avgSalary.currency || "USD", maximumFractionDigits: 0 }).format(avgSalary.averageMax)}
                </strong>
              </div>
            ) : null}
            <span className={styles.promoCta}>
              {text.home.salaryGuide.cta} <ArrowRightIcon />
            </span>
          </div>
          <div className={styles.salaryDecoChartWrap} aria-hidden="true">
            <svg className={styles.salaryDecoChart} viewBox="0 0 200 80" fill="none">
              <polyline
                points="0,70 30,55 60,62 90,38 120,45 150,22 180,30 200,14"
                stroke="rgba(255,255,255,0.35)"
                strokeWidth="2.5"
                fill="none"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
              <polyline
                points="0,70 30,55 60,62 90,38 120,45 150,22 180,30 200,14"
                stroke="rgba(255,255,255,0.12)"
                strokeWidth="8"
                fill="none"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            </svg>
          </div>
        </Link>

        {/* Career Resources */}
        <Link href="/career-advice" className={`${styles.promoCard} ${styles.resourcesPromo}`}>
          <div className={styles.promoContent}>
            <p className={styles.promoEyebrow}>{text.home.careerResources.eyebrow}</p>
            <h3 className={styles.promoH3}>{text.home.careerResources.title}</h3>
            <p className={styles.promoText}>
              {careerArticles.length} {text.home.careerResources.desc}
            </p>
            <span className={styles.promoCta}>
              {text.home.careerResources.cta} <ArrowRightIcon />
            </span>
          </div>
          <div className={styles.resourcesDecoWrap} aria-hidden="true">
            <span className={styles.resourcesDeco1} />
            <span className={styles.resourcesDeco2} />
            <span className={styles.resourcesDeco3} />
          </div>
        </Link>

      </section>

      {/* ══════ HOW IT WORKS ══════════════════════════ */}
      <section className={`container ${styles.howSection}`}>
        <div className={styles.howHeader}>
          <p className={styles.howEyebrow}>{text.home.howItWorks.eyebrow}</p>
          <h2 className={styles.howH2}>{text.home.howItWorks.title}</h2>
        </div>
        <div className={styles.howSteps}>
          {howItWorksSteps.map((step) => (
            <div key={step.number} className={styles.howStep}>
              <div
                className={styles.howIconWrap}
                style={{ background: step.iconBg, color: step.iconColor }}
              >
                {step.icon}
              </div>
              <span className={styles.howNumber} aria-hidden="true">{step.number}</span>
              <h3 className={styles.howStepTitle}>{step.title}</h3>
              <p className={styles.howStepDesc}>{step.description}</p>
            </div>
          ))}
        </div>
      </section>

      {/* ══════ BOTTOM CTA ════════════════════════════ */}
      <CtaBanner />

    </div>
  );
}
