import type { ReactNode } from "react";
import Image from "next/image";

import { designAssets, wideIllustrationSize } from "@/shared/config/designAssets";
import { text } from "@/shared/text";

import styles from "./AuthSplitScreen.module.scss";

type AuthSplitScreenProps = {
  title: string;
  description: string;
  benefits: Array<{
    title: string;
    description: string;
  }>;
  children: ReactNode;
};

export function AuthSplitScreen({ title, description, benefits, children }: AuthSplitScreenProps) {
  return (
    <main className={styles.screen}>
      <section className={styles.marketing}>
        <div className={styles.brand}>
          <span aria-hidden="true">
            <svg viewBox="0 0 24 24" focusable="false">
              <path d="M9 7V5.8C9 4.8 9.8 4 10.8 4h2.4C14.2 4 15 4.8 15 5.8V7" />
              <path d="M6.5 7h11A1.5 1.5 0 0 1 19 8.5v8A1.5 1.5 0 0 1 17.5 18h-11A1.5 1.5 0 0 1 5 16.5v-8A1.5 1.5 0 0 1 6.5 7Z" />
              <path d="M9 11v3M15 11v3" />
            </svg>
          </span>
          <strong>JobBoard</strong>
        </div>
        <div className={styles.copy}>
          <h1>{title}</h1>
          <p>{description}</p>
        </div>
        <div className={styles.illustration} aria-hidden="true">
          <Image
            src={designAssets.profileOnboarding}
            alt=""
            width={wideIllustrationSize.width}
            height={wideIllustrationSize.height}
            priority
          />
        </div>
        <div className={styles.benefits}>
          {benefits.map((benefit) => (
            <div key={benefit.title}>
              <strong>{benefit.title}</strong>
              <span>{benefit.description}</span>
            </div>
          ))}
        </div>
        <p className={styles.note}>{text.auth.secureNote}</p>
      </section>

      <section className={styles.formSide}>{children}</section>
    </main>
  );
}
