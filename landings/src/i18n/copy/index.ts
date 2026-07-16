/**
 * Copy registry. One entry per locale in ../languages.ts.
 *
 * `Record<LangCode, Copy>` is the point: add a locale to LangCode and this file
 * stops compiling until its copy module exists — the cheapest possible guard
 * against shipping a half-translated locale.
 */
import type { LangCode } from '../languages';
import type { Copy } from './types';
import { en } from './en';
import { ru } from './ru';

export const copies: Record<LangCode, Copy> = { en, ru };

export const getCopy = (locale: LangCode): Copy => copies[locale];

export type { Copy } from './types';
