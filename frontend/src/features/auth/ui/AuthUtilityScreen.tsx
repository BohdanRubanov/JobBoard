import type { ReactNode } from "react";

import styles from "./AuthUtilityScreen.module.scss";

type AuthUtilityScreenProps = {
  children: ReactNode;
};

export function AuthUtilityScreen({ children }: AuthUtilityScreenProps) {
  return <main className={styles.screen}>{children}</main>;
}
