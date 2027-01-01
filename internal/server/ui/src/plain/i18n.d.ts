// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/plain/i18n.d.ts
 *
 * The globals of the plain script ui/i18n.js that the parts call, as
 * TypeScript sees them: the texts of the page's language. A file per
 * plain script, each naming only what a part calls; it goes with its
 * script's last caller among the parts.
 */

import type { TagPart } from "../shared/toaststore";

declare global {
  /** The page's language (i18n.lang); applyLanguage tells the parts of a change (shared/lang.ts). */
  const i18n: { lang: string; setting: string };
  /** The translation tables by language code; "en" is the source text. */
  const I18N: Record<string, Record<string, string>>;
  /** The text of a key in the page's language, {name} filled from params. */
  function t(key: string, params?: Record<string, string | number>): string;
  /** t() of a text with tags (<b>, <i>, <code>, <br>), in parts, as a message at the page's foot takes it. */
  function tTags(key: string, params?: Record<string, string | number>): TagPart[];
  /** t() with elements among params, for a link inside a sentence: the text in parts, each element in its placeholder's place. */
  function tNodes(key: string, params?: Record<string, string | number | Node>): (Node | string)[];
  /** Applies a setting, "auto" or a language code, once English and the language are loaded; rejected where the language cannot be loaded. */
  function setLanguage(setting: string): Promise<void>;
  /** Fills the static texts of a document or template: the data-i18n texts and attributes. */
  function applyI18n(root: Document | Element): void;
  /** The plural form of a key for n, {n} filled. */
  function tn(key: string, n: number, params?: Record<string, string | number>): string;
  /** The languages the settings offer, by their own name. */
  const LANGUAGE_NAMES: Record<string, string>;
  /** The codes of the languages with a translation table. */
  function languages(): string[];
  /** The first of the browser's preferred languages the page offers, else en. */
  function browserLanguage(): string;
  /** The note of a machine translation in the page's language and in English, null for a language reviewed. */
  function machineNote(): string[] | null;
  /** A number with digits decimals in the page's language. */
  function fmtNum(v: number, digits: number): string;
}

export {};
