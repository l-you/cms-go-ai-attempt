import { useQuery } from "@tanstack/react-query";
import type { Locale, PublicLocaleRegistryQuery } from "../../generated/graphql.ts";
import { isObject, jsonMediaType, requestOptions } from "../auth/browser-wire.ts";

const operation = /* GraphQL */ `
  query PublicLocaleRegistry {
    publicLocales {
      code
      displayName
      isDefault
    }
  }
`;

type LocaleOption = PublicLocaleRegistryQuery["publicLocales"][number];
type LocaleRegistry = Readonly<{ options: readonly LocaleOption[]; defaultCode: Locale }>;

const supportedLocales = [
  "EN_US",
  "UK_UA",
  "DE_DE",
  "HI_IN",
  "JA_JP",
  "RU_RU",
  "FR_FR",
  "ES_ES",
] as const satisfies readonly Locale[];

function isLocale(value: unknown): value is Locale {
  return supportedLocales.some((code) => code === value);
}

function parseRegistry(payload: unknown): LocaleRegistry {
  if (isObject(payload)) {
    const { data, errors } = payload;
    if (errors === undefined && isObject(data)) {
      const { publicLocales } = data;
      if (Array.isArray(publicLocales)) {
        return parseOptions(publicLocales);
      }
    }
  }
  throw new Error("Invalid locale registry");
}

function parseOptions(values: readonly unknown[]): LocaleRegistry {
  const options: LocaleOption[] = [];
  const seen = new Set<Locale>();
  let defaultCode: Locale | undefined;
  for (const value of values) {
    if (!isObject(value)) {
      throw new Error("Invalid locale definition");
    }
    const { code, displayName, isDefault } = value;
    if (
      !isLocale(code) ||
      seen.has(code) ||
      typeof displayName !== "string" ||
      displayName.trim() === "" ||
      typeof isDefault !== "boolean"
    ) {
      throw new Error("Invalid locale definition");
    }
    if (isDefault) {
      if (defaultCode !== undefined) {
        throw new Error("Duplicate default locale");
      }
      defaultCode = code;
    }
    seen.add(code);
    options.push({ code, displayName, isDefault });
  }
  if (defaultCode === undefined) {
    throw new Error("Missing default locale");
  }
  return { options, defaultCode };
}

async function readLocaleRegistry(signal: AbortSignal): Promise<LocaleRegistry> {
  const options = requestOptions(signal);
  options.headers.set("Content-Type", "application/json");
  const response = await fetch("/graphql", {
    ...options,
    method: "POST",
    body: JSON.stringify({ query: operation }),
  });
  const mime = jsonMediaType(response);
  if (
    !response.ok ||
    (mime !== "application/json" && mime !== "application/graphql-response+json")
  ) {
    throw new Error("Locale registry unavailable");
  }
  const payload: unknown = await response.json();
  return parseRegistry(payload);
}

function useLocaleRegistry() {
  return useQuery({
    queryKey: ["publicLocales"],
    queryFn: ({ signal }) => readLocaleRegistry(signal),
    retry: false,
  });
}

export type { LocaleRegistry };
export { isLocale, useLocaleRegistry };
