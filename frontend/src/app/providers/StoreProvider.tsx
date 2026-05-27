"use client";

import { Provider } from "react-redux";
import type { ReactNode } from "react";

import { store } from "@/app/store/store";

type StoreProviderProps = {
  children: ReactNode;
};

export function StoreProvider({ children }: StoreProviderProps) {
  return <Provider store={store}>{children}</Provider>;
}
