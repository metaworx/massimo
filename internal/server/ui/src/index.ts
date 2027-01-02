// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/index.ts
 *
 * The entry point of the page's parts (AP UiParts), which make ui bundles
 * into ui/parts.js, loaded after the plain scripts. The plain code reaches
 * a part through window.MassimoParts.<region>: each region that becomes a
 * part registers its functions there (shared/region.ts register) and is
 * imported here (docs/ui-internals.md, "How the page is built"). What every part
 * shares is in shared/; the plain globals a part calls are declared in
 * plain/, a file per script.
 */

import "./shared/data"; // first: the page's data are signals before any part draws from them
import { holdClock, minuteTick, releaseClock } from "./shared/clock";
import type { ClockKind } from "./shared/clock";
import { signedOut as adminSignedOut } from "./admin";
import type { UsersPart } from "./admin";
import { serverEvent as backupsEvent, signedOut as backupsSignedOut } from "./backups";
import type { BackupsPart } from "./backups";
import "./chrome";
import type { ChromePart } from "./chrome";
import { serverEvent as cubesEvent, signedOut as cubesSignedOut } from "./cubes";
import type { CubesPart } from "./cubes";
import { serverEvent as headerEvent, signedOut as headerSignedOut } from "./header";
import { signedOut as houseSignedOut } from "./house";
import type { HousePart } from "./house";
import type { HeaderPart } from "./header";
import "./leaving";
import type { LeavingPart } from "./leaving";
import { serverEvent as logEvent, signedOut as logSignedOut } from "./log";
import type { LogPart } from "./log";
import { signedOut as notifySignedOut } from "./notify";
import type { NotifyPart } from "./notify";
import { signedOut as prefsSignedOut } from "./prefs";
import { signedOut as profileSignedOut } from "./profile";
import "./rooms";
import type { RoomsPart } from "./rooms";
import { signedOut as apartmentsSignedOut } from "./apartments";
import { signedOut as integrationsSignedOut } from "./integrations";
import { signedOut as mailSignedOut } from "./mail";
import { signedOut as signinSignedOut } from "./signin";
import { signedOut as staysSignedOut } from "./stays";
import type { StaysPart } from "./stays";
import type { SignInPart } from "./signin";
import { serverEvent as softwareEvent, signedOut as softwareSignedOut } from "./software";
import { serverEvent as maintenanceEvent, signedOut as maintenanceSignedOut } from "./maintenance";
import { serverEvent as serverBackupsEvent, signedOut as serverBackupsSignedOut } from "./serverbackups";
import { serverEvent as sysinfoEvent, signedOut as sysinfoSignedOut } from "./sysinfo";
import type { ServerEvent } from "./model/event";
import type { SoftwarePart } from "./software";
import { sharedReader } from "./shared/burst";
import { forgetForms } from "./shared/forms";
import { forgetLabels } from "./shared/names";
import { helpHost } from "./shared/help";
import { apiDurationLabel } from "./shared/duration";
import { languageChanged } from "./shared/lang";
import { pagesPart } from "./shared/pages";
import { iconsChanged } from "./shared/look";
import { closePopups, closeTopPopup } from "./shared/popup";
import { parts, register } from "./shared/region";
import { forgetRepairs } from "./shared/repair";
import { forgetLives } from "./shared/lives";
import { resultIn, resultOut } from "./shared/result";
import { commonPasswords, hostWord, passwordProblem } from "./shared/password";
import { sha1Hex } from "./shared/sha1";
import { accountPath, loadIdentities } from "./shared/account";
import { setWebHost } from "./shared/host";
import { takenCodes } from "./shared/taken";
import { me } from "./shared/me";
import { askCode, askPassword, closeAsk } from "./shared/passwordask";
import type { Passed, Step } from "./shared/second";
import { askHandover } from "./signin/Handover";
import { askInvitation, closeInvitation } from "./signin/Invitation";
import { askUnlock, closeUnlock } from "./signin/Unlock";
import { suggestPassword } from "./shared/suggest";
import { newSession, session, stillSession } from "./shared/session";
import { fmtShortTime, speedHost, fmtWhen } from "./shared/time";
import { type ToastPart, toastParts } from "./shared/toast";
import { mountToasts } from "./shared/toasts";
import { shownHost, stayHost } from "./shared/toaststore";
import { mountTooltip } from "./shared/tooltip";

/** The parts the plain code calls, by region. */
export interface MassimoParts {
  /** The messages at the page's foot (shared/toast.ts), which showToast of components.js calls. */
  toast: ToastPart;
  /** A line of the plain page, in its element (shared/result.tsx resultIn; showResult of components.js calls it): the text, a × where the outcome has one, a time where it has one. */
  result: typeof resultIn;
  /** Lets go of a line's element that leaves the page (shared/result.tsx resultOut; dropResult of components.js calls it). */
  resultOut: typeof resultOut;
  /** The page's language changed (app.js applyLanguage): every part draws its texts again. */
  language(): void;
  /** The icons chosen for the window and the radio changed (theme.js redrawSigns): every sign draws them again. */
  icons(): void;
  /** The page's minute, at once (shared/clock.ts minuteNow): the ages and the log's time range follow it; the UI tests' handle of the clock. */
  minute(): void;
  /**
   * The page's clock signals held while a UI test counts what the page
   * draws by itself (shared/clock.ts holdClock, tools/ui-test held_timers):
   * hold notes the minute's tick and an open window's next time, of the
   * kinds given, without raising them; release raises each that came due
   * meanwhile, once. Each says false where it did nothing.
   */
  clock: { hold(kinds: ClockKind[]): boolean; release(): boolean };
  /**
   * A sign-out, or another user's sign-in after a 401 (login.js
   * forgetSession): every floating box closed (shared/popup.ts: a menu, a tip,
   * a room's SET list with what is typed in it), the password's ask answered
   * none (shared/passwordask.tsx), every form's drafts and
   * marks forgotten (shared/forms.ts), every box of repairs
   * (shared/repair.tsx), and
   * every Cube's pairing and rooms (cubes/), and System settings' lists
   * with what is typed in their new items' forms (admin/) and the
   * integrations with the readings of an approval (integrations/), and
   * every Cube's backups with a restore shown (backups/), and Software
   * update's reading while the helper works, its question and the
   * channel's setting (software/), and Maintenance's following of a
   * restart or a reboot, its questions, the delay typed and its settings
   * (maintenance/), and the server's backups with a key made's secret
   * part, the targets' forms and the folds (serverbackups/), and System
   * info with its readings and its clock
   * (sysinfo/), and who was in (shared/me.ts) with My profile's user, its
   * link shown and its messages (profile/), the passwords typed there
   * going with its part, and the scheme editor with its draft (prefs/),
   * and the notifications' rules, devices, the name typed and a save
   * still waiting (notify/), and the user's stays (stays/), and the log's lines, the filter typed, its
   * users, the commands' details and every Cube's rooms (log/), and the
   * sign-in card's choice still waited for and its lines, with what the
   * notice of failed sign-ins settled and whose hiding it read (signin/).
   */
  signedOut(): void;
  /** The session's number now, which a plain load takes before its request (app.js, rooms.js, login.js; shared/session.ts). */
  session(): number;
  /** Whether the number a plain load took is still the session's: an answer after a sign-out does nothing (UiParts D212). */
  stillSession(n: number): boolean;
  /** The path of a call on a user's account (shared/account.ts accountPath): login.js sends its password registration and upgrade through it (AP Apartments v1.5, Block 10, part 10c). */
  accountPath(name: string, rest?: string, own?: boolean): string;
  /** The reader of what more than one plain load asks for, so that none asks while its read is on the way (shared/burst.ts): app.js' devices' configurations and Cubes' daylight-saving rules, providers.js' providers. */
  sharedReader: typeof sharedReader;
  /**
   * A server's event of the stream (app.js connectEvents): Software update, Maintenance, Server backups and System info read
   * again what it says has changed while their page is shown, and a
   * Cube's log shown loads again at a resync (log/); a window limit set
   * reads the rooms again on every page (maintenance/, AP ServerLimits).
   */
  serverEvent(ev: ServerEvent): void;
  /** The rule a new password is held to (shared/password.tsx): "too_short", "too_long", "common", "context" or "" for one it takes, as Go's internal/password answers its testdata/cases.json; the UI test gives it every case. */
  passwordProblem: typeof passwordProblem;
  /**
   * The app's Back on a server's page asks this (AP AppPages v1.4, Block 15: the app runs it in the page shown): the box
   * opened last closed as Escape does, the ☰ and the ⋯ among them, a modal dialog that joined and a question, true where there
   * was one, a held box counting as found and staying (shared/popup.ts closeTopPopup).
   */
  closeTop: typeof closeTopPopup;
  /** The list of common passwords, fetched once (shared/password.tsx); the UI test loads it before it gives the rule its cases. */
  commonPasswords: typeof commonPasswords;
  /** The SHA-1 of a text's UTF-8 bytes in hex (shared/sha1.ts), as Go's internal/password hashes; the UI test gives it every text of cases.json's hashes. */
  sha1Hex: typeof sha1Hex;
  /** The server's name a host gives (shared/password.tsx), as Go's password.HostWord answers the hosts of its testdata/cases.json; the UI test gives it every host. */
  hostWord: typeof hostWord;
  /** A suggested password (shared/suggest.ts): five words of EFF's list or twenty characters, drawn again where the rule given refuses it; the UI test draws a thousand. */
  suggestPassword: typeof suggestPassword;
  /** The password asked again before a change that gives access (shared/passwordask.tsx): the dialog for a refusal password_needed's params, answering its proof, null for none (app.js api, apiRaw). */
  askPassword: typeof askPassword;
  /** The code of a second factor asked in the same dialog (shared/passwordask.tsx): what the code of a pending step gave, null for Cancel (login.js signIn). */
  askCode: typeof askCode;
  /** The dialog that unlocks the session or sets a second factor up: true once done (signin/Unlock.tsx). */
  askUnlock: typeof askUnlock;
  /** "Continue as <name>?" for a page opened with a session handed over: take runs on Continue; with refused, the box's words why not, instead (signin/Handover.tsx; login.js takeHandover). */
  askHandover: typeof askHandover;
  askInvitation: typeof askInvitation;
  closeInvitation: typeof closeInvitation;
  /** A duration as the API writes it ("2m") named as the page's lists name it ("2 min", shared/duration.ts): a refusal's durations (app.js refusalText). */
  apiDuration: typeof apiDurationLabel;
  /** An API time as date and time, in the page's language (shared/time.ts fmtWhen): a refusal's instants (app.js refusalText). */
  fmtWhen: typeof fmtWhen;
  /** An instant (ms) as day, month and time, in the page's language (shared/time.ts fmtShortTime): app.js' linkText. */
  fmtShortTime: typeof fmtShortTime;
  /** The pages of the main area: which is shown, its address, who may open it (shared/pages.ts; app.js, home.js, login.js and header.js call it). */
  pages: typeof pagesPart;
  /** The Cubes' backups: Cube settings' box and Maintenance's fold per Cube in Cube backups (backups/). */
  backups: BackupsPart;
  /** Where the page's chrome says that settings are unsaved: a section's pill, ☰'s mark joined with the log's, a menu item's disk (chrome/). */
  chrome: ChromePart;
  /** System settings → Cubes and Cube settings (cubes/). */
  cubes: CubesPart;
  /** The header: the problems, the age, the server's sign, the certificate's line, the home notice (header/). */
  header: HeaderPart;
  /** The house-wide settings: each Cube's run, its events and the dialog of its review and progress (house/). */
  house: HousePart;
  /** Leaving the page, and signing out, while a settings form has changes not saved: the dialog that lists them (leaving/). */
  leaving: LeavingPart;
  /** The log: its lines, its choices, its address and its open alerts (log/; app.js' loads, poll, stream and language call it, and the UI tests read its state, its alerts and its matches). */
  log: LogPart;
  /** 👤 → Notifications: the rules, this browser and the devices (notify/). */
  notify: NotifyPart;
  /** The rooms: a tile per room with its device list (rooms/). */
  rooms: RoomsPart;
  /** Maintenance → Software update (software/). */
  software: SoftwarePart;
  /** A user bounded by a stay: what Rooms says where it is in no apartment, and 👤 → My stays (stays/). */
  stays: StaysPart;
  /** System settings → Users: the password sign-in and a panel per user (admin/). */
  users: UsersPart;
  /** The sign-in's card, what askLogin of login.js hands it and the app's status for it (signin/). */
  signIn: SignInPart;
}

declare global {
  interface Window {
    /** The page's parts, registered when ui/parts.js runs. */
    MassimoParts: MassimoParts;
  }
}

helpHost(helpOpen); // the page keeps the explanations shown (app.js); the parts and the plain buttons share its set
// the reading speed and "Messages stay until closed" are the settings in effect (app.js)
speedHost(() => state.settings.readingSpeed);
stayHost(() => state.settings.toastStay);
shownHost(() => state.settings.toastShown);
// The TOTP codes the server took from this page a moment ago (AP AppPages v1.4, Block 17, D31-D): the page's memory, lost at a reload,
// and in the app the bridge's, which a connect page's Store login shares; an app before the calls leaves the page its own.
const takenHere = takenCodes();
// The password's dialog and the second step's forms ask the page's scripts through this host (shared/host.ts);
// the apps' connect page passes its own with each ask.
setWebHost({
  prove: (user, password, second) => signIn(user, password, "proof", second),
  send: (body) => apiRequest<Passed | Step>("POST", "api/v1/login/second", body, { auth: false }),
  askManager: (pending) => apiRequest("POST", "api/v1/login/second/ask", { pending }, { auth: false }),
  oneTimeCode: (code, factorCode) => apiRequest("POST", "api/v1/me/second-factor", { code, proof: true, factor_code: factorCode }),
  factor: () => !!me.peek()?.user?.second_factor,
  skew: () => serverSkew,
  signedOut: () => !me.peek(),
  inApp: () => !!appBridge(),
  codeTaken: async (code) => {
    const b = appBridge();
    if (b?.codeTaken) {
      try {
        await b.codeTaken(code);
        return;
      } catch {
        // the app's record is out of reach: this page's own serves
      }
    }
    takenHere.took(code);
  },
  codeWasTaken: async (code) => {
    const b = appBridge();
    if (b?.codeWasTaken) {
      try {
        return (await b.codeWasTaken(code)) === true;
      } catch {
        // as above
      }
    }
    return takenHere.wasTaken(code);
  },
  endSession: (token) => endSession(token),
  passwordAt: (pending, password) => passwordAtStep<Passed | Step>(pending, password),
  loadMe: () => {
    loadMe();
  },
  setFirstPassword: async (user, password) => {
    await apiRequest("PUT", accountPath(user), await registerPassword(user, password));
  },
  providers: async (user) => {
    const [ids, enabled] = await Promise.all([loadIdentities(user), loadLoginProviders()]);
    return enabled.filter((p) => ids.some((i) => i.provider === p.key));
  },
  startProvider: (key) => startProvider(key),
  startAtStep: async (pending, key) =>
    (await apiRequest<{ url: string }>("POST", "api/v1/login/second", { pending, provider: key, redirect: pageBase() }, { auth: false })).url,
  keepsStep: () => keepsStep(),
  leaveForStep: (pending, url) => {
    if (!keepStep(pending)) return false;
    location.assign(url);
    return true;
  },
  forgetStep: () => forgetStep(), // login.js
});
register("language", languageChanged);
register("icons", iconsChanged);
register("minute", minuteTick);
register("clock", { hold: holdClock, release: releaseClock });
register("pages", pagesPart);
register("closeTop", closeTopPopup);
register("passwordProblem", passwordProblem);
register("commonPasswords", commonPasswords);
register("sha1Hex", sha1Hex);
register("hostWord", hostWord);
register("suggestPassword", suggestPassword);
register("apiDuration", apiDurationLabel);
register("fmtWhen", fmtWhen);
register("fmtShortTime", fmtShortTime);
register("toast", toastParts);
register("result", resultIn);
register("resultOut", resultOut);
register("askPassword", askPassword);
register("askCode", askCode);
register("askUnlock", askUnlock);
register("askHandover", askHandover);
register("askInvitation", askInvitation);
register("closeInvitation", closeInvitation);
register("serverEvent", (ev: ServerEvent) => {
  logEvent(ev);
  softwareEvent(ev);
  maintenanceEvent(ev);
  cubesEvent(ev);
  serverBackupsEvent(ev);
  sysinfoEvent(ev);
  backupsEvent(ev);
  headerEvent(ev);
});
register("session", session);
register("stillSession", stillSession);
register("accountPath", accountPath);
register("sharedReader", sharedReader);
register("signedOut", () => {
  newSession(); // first: an answer still on its way for the user who was is dropped
  closePopups();
  closeAsk();
  closeUnlock();
  forgetForms("");
  forgetLabels();
  forgetRepairs();
  forgetLives();
  cubesSignedOut();
  headerSignedOut();
  adminSignedOut();
  integrationsSignedOut();
  mailSignedOut();
  apartmentsSignedOut();
  backupsSignedOut();
  houseSignedOut();
  softwareSignedOut();
  maintenanceSignedOut();
  serverBackupsSignedOut();
  sysinfoSignedOut();
  profileSignedOut();
  prefsSignedOut();
  notifySignedOut();
  staysSignedOut();
  logSignedOut();
  // the sign-in card last: the session's number and who was in go first (D211), the regions' data after
  // them, and only then the card's own lines, which the next opening shows
  signinSignedOut();
});
window.MassimoParts = parts as unknown as MassimoParts;
mountToasts();
mountTooltip();
toastsReady(); // the calls made before the parts ran (components.js)
