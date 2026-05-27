"use client";

import { createContext, useContext, useEffect, useState, type ReactNode } from "react";

import en, { type Translations, type TranslationShape } from "./translations/en";
import uk from "./translations/uk";

type Language = "en" | "uk";

const STORAGE_KEY = "preferred_language";

const dictionaries: Record<Language, TranslationShape> = { en, uk };

type LanguageContextValue = {
  lang: Language;
  setLang: (lang: Language) => void;
  t: Translations;
};

const LanguageContext = createContext<LanguageContextValue>({
  lang: "en",
  setLang: () => undefined,
  t: en,
});

export function LanguageProvider({ children }: { children: ReactNode }) {
  const [lang, setLangState] = useState<Language>("en");

  useEffect(() => {
    const stored = localStorage.getItem(STORAGE_KEY);
    if (stored === "en" || stored === "uk") {
      setLangState(stored);
    }
  }, []);

  function setLang(next: Language) {
    setLangState(next);
    localStorage.setItem(STORAGE_KEY, next);
  }

  return (
    <LanguageContext.Provider value={{ lang, setLang, t: dictionaries[lang] as Translations }}>
      {children}
    </LanguageContext.Provider>
  );
}

export function useLanguage() {
  return useContext(LanguageContext);
}

export function useT(): Translations {
  return useContext(LanguageContext).t;
}
