/**
 * Simple i18n: returns Chinese text for English keys.
 * Falls back to key if no translation found.
 */
import zh from './zh-CN';

export function t(key: string, params?: Record<string, string | number>): string {
  let text = zh[key] ?? key;
  if (params) {
    for (const [k, v] of Object.entries(params)) {
      text = text.replace(`{${k}}`, String(v));
    }
  }
  return text;
}

/**
 * Translate with plural: tries key_N pattern first
 */
export function tn(key: string, count: number, params?: Record<string, string | number>): string {
  return t(key, { ...params, N: count });
}
