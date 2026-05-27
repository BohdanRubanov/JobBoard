"use client";

import Image from "next/image";
import Link from "next/link";
import { useMemo, useState } from "react";

import { designAssets, wideIllustrationSize } from "@/shared/config/designAssets";
import { Button } from "@/shared/ui";

import { careerArticles, careerCategories } from "./articles";
import styles from "./CareerAdvicePage.module.scss";

export default function CareerAdvicePage() {
  const [query, setQuery] = useState("");
  const [category, setCategory] = useState("");

  const filteredArticles = useMemo(() => {
    const normalized = query.trim().toLowerCase();
    return careerArticles.filter((article) => {
      const matchesCategory = !category || article.category === category;
      const matchesQuery =
        !normalized ||
        article.title.toLowerCase().includes(normalized) ||
        article.summary.toLowerCase().includes(normalized) ||
        article.sections.some((section) => `${section.heading} ${section.body}`.toLowerCase().includes(normalized));
      return matchesCategory && matchesQuery;
    });
  }, [category, query]);

  const featured = filteredArticles.find((article) => article.featured) ?? filteredArticles[0];
  const rest = featured ? filteredArticles.filter((article) => article.slug !== featured.slug) : filteredArticles;

  return (
    <main className={styles.page}>
      <section className={`container ${styles.hero}`}>
        <div>
          <p className={styles.eyebrow}>Career advice</p>
          <h1>Sharper guidance for each stage of the job search.</h1>
          <p>Practical guides for resumes, interviews, salary negotiation, remote search, portfolios, and recruiter communication.</p>
        </div>
        <div className={styles.heroArtwork}>
          <Image
            src={designAssets.profileOnboarding}
            alt="Profile setup and career guidance illustration"
            width={wideIllustrationSize.width}
            height={wideIllustrationSize.height}
            className={styles.heroImage}
          />
          <div className={styles.heroPanel}>
            <span>Editorial library</span>
            <strong>{careerArticles.length}</strong>
            <p>Focused guides written around real candidate decisions.</p>
          </div>
        </div>
      </section>

      <section className={`container ${styles.filters}`} aria-label="Career advice filters">
        <input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Search articles" />
        <select value={category} onChange={(event) => setCategory(event.target.value)} aria-label="Article category">
          <option value="">All categories</option>
          {careerCategories.map((item) => <option key={item} value={item}>{item}</option>)}
        </select>
        <Button type="button" variant="secondary" onClick={() => {
          setQuery("");
          setCategory("");
        }}>
          Clear filters
        </Button>
      </section>

      <section className={`container ${styles.results}`}>
        {featured ? (
          <article className={styles.featured}>
            <div>
              <span>{featured.category} · {featured.readTime}</span>
              <h2>{featured.title}</h2>
              <p>{featured.summary}</p>
            </div>
            <Button href={`/career-advice/${featured.slug}`}>Read guide</Button>
          </article>
        ) : null}

        {filteredArticles.length === 0 ? (
          <div className={styles.empty}>
            <h2>No articles found</h2>
            <p>Try another keyword or category.</p>
          </div>
        ) : null}

        {rest.length > 0 ? (
          <div className={styles.grid}>
            {rest.map((article) => (
              <article key={article.slug} className={styles.card}>
                <span>{article.category} · {article.readTime}</span>
                <h2>{article.title}</h2>
                <p>{article.summary}</p>
                <Link href={`/career-advice/${article.slug}`}>Read article</Link>
              </article>
            ))}
          </div>
        ) : null}
      </section>
    </main>
  );
}
