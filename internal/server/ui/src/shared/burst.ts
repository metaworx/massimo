// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/burst.ts
 *
 * One read where several ask. For a burst of events (burstReader): a part
 * that follows the server reads again what an event of the stream says
 * has changed, and several events at once make one read in flight and at
 * most one more after it, which reads everything the events meanwhile
 * asked for. For loads that ask for the same (sharedReader): one that
 * reads only what the page does not hold takes the read of it under way
 * instead of asking again. A read asked for in one session is not made
 * in the next, nor taken by it (shared/session.ts).
 */

import { session, stillSession } from "./session";

/**
 * burstReader makes the reader of a part: ask(what) asks for the reads
 * named, read(what) makes them, once at a time; what is asked for while a
 * read runs is read once after it, together, where shown() still says
 * the part's page is shown as that read starts.
 */
export function burstReader(read: (what: Set<string>) => Promise<unknown>, shown: () => boolean): (...what: string[]) => void {
  let running = false;
  let next: { n: number; what: Set<string> } | null = null;
  const go = async (what: Set<string>) => {
    if (!shown()) return; // the page left meanwhile: its showing reads everything anyway
    running = true;
    try {
      await read(what);
    } catch {
      // the read says its failure where it shows one; the next event reads again
    } finally {
      running = false;
    }
    const after = next;
    next = null;
    if (after && stillSession(after.n)) go(after.what);
  };
  return (...what) => {
    const n = session();
    if (running) {
      if (!next || !stillSession(next.n)) next = { n, what: new Set() };
      for (const w of what) next.what.add(w);
      return;
    }
    go(new Set(what));
  };
}

/** The reader of what more than one load asks for (sharedReader); T is what a read answers, where the loads take it from the read. */
export interface SharedReader<T = void> {
  /** fresh reads key now, whatever is under way: for a showing, or after a change, which a read asked for before may not hold. */
  fresh(key?: string): Promise<T>;
  /** take is the newest read of key under way, of this session, else a fresh one: for a load that reads only what the page does not hold. */
  take(key?: string): Promise<T>;
  /** forget leaves no read under way to be taken, after a change that they may not hold: the next take reads anew. Those who wait for one already still get what it answers. */
  forget(): void;
}

/**
 * sharedReader makes the reader of a thing that more than one load asks
 * for: read(key) reads it and keeps what it brings, or answers it to the
 * loads, and every load goes through the reader, fresh or take, so that a
 * load that wants it only where the page holds none yet does not ask
 * while its read is on the way, whichever of their requests is answered
 * first. A take of a read that fails rejects as the read does: each load
 * says or leaves a failure as it would its own. key names one of several
 * things of a kind (a Cube's serial, a device's path), left out where
 * there is one. The plain scripts reach it as MassimoParts.sharedReader.
 */
export function sharedReader<T = void>(read: (key: string) => Promise<T>): SharedReader<T> {
  const underWay = new Map<string, { n: number; done: Promise<T> }>();
  const fresh = (key = "") => {
    const run = { n: session(), done: read(key) };
    underWay.set(key, run);
    const over = () => {
      if (underWay.get(key) === run) underWay.delete(key);
    };
    run.done.then(over, over);
    return run.done;
  };
  return {
    fresh,
    take(key = "") {
      const run = underWay.get(key);
      return run && stillSession(run.n) ? run.done : fresh(key);
    },
    forget() {
      underWay.clear();
    },
  };
}
