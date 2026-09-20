/**
 * Subtitle provider settings hooks
 */

import { createSettingsHooks } from "./factory";

// --- Types ---

interface SubdlSettings {
  api_key: string;
  has_builtin: boolean;
}

interface DeepLSettings {
  api_key: string;
}

/** Empty string means AI translation is not configured. */
export type AITranslationProvider =
  | ""
  | "openai_compatible"
  | "gemini_compatible"
  | "anthropic_compatible";

interface AITranslationSettings {
  provider: AITranslationProvider;
  api_key: string;
  base_url: string;
  model: string;
}

interface AutoSubSettings {
  languages: string;
}

interface AutoTranslateSettings {
  enabled: boolean;
  languages: string;
}

// --- Hooks ---

export const [useSubdlSettings, useUpdateSubdlSettings] = createSettingsHooks<
  SubdlSettings,
  { api_key: string }
>("subdl");

export const [useDeepLSettings, useUpdateDeepLSettings] =
  createSettingsHooks<DeepLSettings>("deepl");

export const [useAITranslationSettings, useUpdateAITranslationSettings] =
  createSettingsHooks<AITranslationSettings>("ai-translation");

export const [useAutoSubSettings, useUpdateAutoSubSettings] =
  createSettingsHooks<AutoSubSettings>("auto-subtitles");

export const [useAutoTranslateSettings, useUpdateAutoTranslateSettings] =
  createSettingsHooks<AutoTranslateSettings>("auto-translate");
