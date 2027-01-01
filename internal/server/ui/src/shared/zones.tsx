// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/zones.tsx
 *
 * The time zones the page offers (AP Apartments v1.4, Block 4, D51-E): a
 * datalist of the names the browser knows (Intl.supportedValuesOf), which
 * a zone field of the apartment's form and of Maintenance names as its
 * list; the field takes any text, and the server, whose zone database is
 * its own, says whether it loads. The page does no zone arithmetic: it
 * only says, as the server's rule does, whether a zone names a place.
 */

/** zoneNames is the zone names the browser knows, sorted, none where it cannot list them. */
export function zoneNames(): string[] {
  try {
    return (Intl as unknown as { supportedValuesOf(key: string): string[] }).supportedValuesOf("timeZone");
  } catch {
    return [];
  }
}

/** zoneNamed says whether a zone is an "Area/Location" name outside Etc/, as the server counts a named zone; UTC, an offset, GMT and CET are not. */
export function zoneNamed(zone: string): boolean {
  const z = zone.trim();
  return /^[A-Za-z][A-Za-z_]*\/[A-Za-z0-9_+-]+(\/[A-Za-z0-9_+-]+)*$/.test(z) && !z.startsWith("Etc/");
}

/** ZoneList is the datalist a zone field names as its list, by id. */
export function ZoneList({ id }: { id: string }) {
  return <datalist id={id}>{zoneNames().map((z) => <option key={z} value={z} />)}</datalist>;
}
