import Link from "next/link";
import { notFound } from "next/navigation";

import { Button } from "@/shared/ui";

import { careerArticles, getCareerArticle } from "../articles";
import styles from "./CareerArticlePage.module.scss";

export default async function CareerArticlePage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  const article = getCareerArticle(slug);

  if (!article) {
    notFound();
  }
  const relatedArticles = careerArticles
    .filter((item) => item.slug !== article.slug && item.category === article.category)
    .concat(careerArticles.filter((item) => item.slug !== article.slug && item.category !== article.category))
    .slice(0, 3);

  return (
    <main className={styles.page}>
      <article className={`container ${styles.article}`}>
        <Link href="/career-advice" className={styles.backLink}>Back to career advice</Link>
        <header>
          <span>{article.category} · {article.readTime}</span>
          <h1>{article.title}</h1>
          <p>{article.summary}</p>
        </header>
        <nav className={styles.toc} aria-label="Article contents">
          <strong>In this guide</strong>
          {article.sections.map((section) => (
            <a key={section.heading} href={`#${section.heading.toLowerCase().replaceAll(" ", "-")}`}>
              {section.heading}
            </a>
          ))}
        </nav>
        <div className={styles.sections}>
          {article.sections.map((section) => (
            <section key={section.heading} id={section.heading.toLowerCase().replaceAll(" ", "-")}>
              <h2>{section.heading}</h2>
              <p>{section.body}</p>
            </section>
          ))}
        </div>
        <aside className={styles.related}>
          <h2>Related articles</h2>
          <div>
            {relatedArticles.map((related) => (
              <Link key={related.slug} href={`/career-advice/${related.slug}`}>
                <span>{related.category} · {related.readTime}</span>
                <strong>{related.title}</strong>
              </Link>
            ))}
          </div>
        </aside>
        <footer>
          <Button href="/jobs">Browse jobs</Button>
          <Button href="/career-advice" variant="secondary">More articles</Button>
        </footer>
      </article>
    </main>
  );
}
