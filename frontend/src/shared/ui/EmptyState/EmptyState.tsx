import type { ReactNode } from "react";
import Image from "next/image";

import { Card } from "@/shared/ui/Card";

import styles from "./EmptyState.module.scss";

export type EmptyStateProps = {
  title: string;
  description?: string;
  action?: ReactNode;
  imageSrc?: string;
  imageAlt?: string;
};

export function EmptyState({ title, description, action, imageSrc, imageAlt = "" }: EmptyStateProps) {
  return (
    <Card className={styles.state}>
      {imageSrc ? (
        <Image className={styles.image} src={imageSrc} alt={imageAlt} width={320} height={240} />
      ) : (
        <div className={styles.icon} aria-hidden="true" />
      )}
      <h2>{title}</h2>
      {description ? <p>{description}</p> : null}
      {action ? <div>{action}</div> : null}
    </Card>
  );
}
