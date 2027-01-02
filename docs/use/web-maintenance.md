# Looking after the server in the web UI

The Maintenance page and the maintenance mode.

## Maintenance

☰ → **Maintenance** keeps the server itself going,
in five cards as wide as the page,
**Software update**, **Maintenance**, **Limits**,
**Server backups** and **Cube backups**, the two backup cards together,
under the page's row with **Sections** at its right end, as System settings has.
It is for every role that has System settings,
Software update being for all of them, and for one with `backup`, `update`,
`restart`, `reboot`, `settings`, `backup.server`, `backup.retry`
or `factory.reset` alone;
a viewer has no such entry in ☰.
The server's sign, when it says an update is out, opens it at Software update.

- **Software update**:
  the running version, the update channel and whether a newer release is out.
  A holder of `settings` chooses the channel there:
  the build's own flavour, or devel, nightly, alpha, beta, rc or stable,
  each taking its own releases and those of every more stable one.
  The choice is the setting `update.channel`, none for the build's flavour
  (`docs/api-v1.md`, "GET and PUT /api/v1/settings"),
  and the release check asks again at once.
  On a box apt updates, the first choice is apt's suite,
  and another channel is the one the next update switches apt's source to:
  the note says so, and nothing is downgraded.
  Where something else decides the channel, it is shown fixed, with the reason:
  brew's formula, which another channel's formula replaces
  (the rolling ones from the tap `metaworx/massimo-rolling`);
  or `MASSIMO_UPDATE_CHANNEL`, until it is removed.
  Under it **Automatic updates**, for a holder of `settings`,
  saved at once as the channel is:
  **Off**, the default, says updates are installed only when someone starts one;
  **At night** names its window and shows it, its start and its end
  as two times on the server's clock, 03:00 to 05:00 unless changed,
  each saved as its field is left changed;
  a window the server refuses, one shorter than 30 minutes,
  goes back, and the note says why.
  Under the window, "Next try: 25.11.2026, 03:00, the server's time",
  where an update is due, on the server's clock whatever this browser's zone;
  while the server's next start refuses the settings file,
  "The next try waits until the settings file is fixed:
  the server's next start refuses it." in its place.
  At night the server installs the update itself inside the window,
  once a night, while no command waits for the radio
  and the next start takes the settings file;
  a file fixed inside the window lets it come that night (`docs/api-v1.md`,
  "GET /api/v1/update?refresh=1").
  Where updates cannot be started from here, the choice is off, with the reason.
  Under the version lines the automatic update's question, as under the header,
  with the same three answers, Install now asking first there too
  while the next start refuses the settings file.
  On a box with the update helper installed (docs/admin/updates.md, "From the web UI"),
  **Update** (with `update`) asks first, then installs it and restarts the server.
  If the new version does not come up, the old one is put back.
  Before it installs, the server takes a backup of itself, kept 30 days,
  which a line under the version says where an update is out (`docs/store.md`,
  "Before an update");
  without a key for the server's backups,
  the line says that an update goes on without one.
  While the backup runs the line under the notes says
  "Backing up the server before the update to v0.17.0 …",
  and both buttons are off, as while the helper works;
  a start that failed after it, at the helper, says why there.
  Where the backup failed, the update does not start:
  the line says why,
  and **Update without a backup** (with `update`) asks as Update does,
  its question saying that no backup is taken first;
  Update tries the backup again.
  While the server's next start refuses the settings file,
  Update's question ends with the sentence that the server stays down
  until the file is fixed, as the restart's and the reboot's do:
  the old version would not start either.
  Update reads that at the press, turning meanwhile,
  and asks once the answer is in (`GET /api/v1/restart`,
  which a holder of `update` reads without `restart`);
  a failed read asks as before.
  On a box the Debian package installed it says "Installed by apt",
  the channel is the suite of the apt source,
  and **Update** has the package's helper run apt; nothing is put back there,
  and the last update says how to go back (docs/install/debian.md,
  "Debian package").
  Under Homebrew's service it says "Installed by brew",
  and **Update** runs `brew upgrade` as the service's user (docs/install/macos.md,
  "Homebrew").
  There a release is offered once apt's index or brew's tap has it:
  one out on GitHub that the source has not yet, without **Update**,
  reads "v0.16.0-alpha.2 is out; apt has it not yet",
  and a source that cannot be read says why.
  Every error the section shows,
  why the release check or the package source failed,
  why updates cannot be started from here,
  a package manager's reason among them,
  why a start failed and why its backup did,
  is said in the page's language by its code,
  an error from outside the server by its cause with the English text in brackets,
  and one without a code in the server's words (`docs/api-v1.md`, "Errors").
  A version the helper found nothing to install for,
  "apt has nothing newer yet",
  is held back without **Update** until a check finds it (`docs/api-v1.md`,
  "GET /api/v1/update?refresh=1").
  While the helper works, **Check for updates** and **Update** are greyed out,
  also after a reload of the page, until it reports that it is done.
  **Last updates** lists the last three under the version lines, the date first,
  then the version with its channel in brackets, then who started it,
  "automatically" for one the server started at night,
  or "outside Massimo" with apt or brew where Massimo did not start it,
  then the server's backup it took first, or that it took none: "24.11.2026,
  15:53 · v0.16.0-alpha.1 (devel) · by Anna · backup 54277e08f80e first".
  The version is the one reached, the one apt chose where it is another,
  or the one asked for with "under way" while the update runs;
  the channel is the one the update asked for,
  or, from outside, the one the box followed at the start that found it.
  One the helper ended without its version says how it ended,
  "nothing to install" where apt had nothing newer,
  from the page's next reading, not the next start;
  one it rolled back says "failed and rolled back" after the version reached
  (`docs/api-v1.md`, "GET /api/v1/update?refresh=1").
  The section is drawn in place as a check comes in,
  the header's every half hour, Check for updates,
  the reading while the helper works and Maintenance shown again:
  a line selected stays selected,
  the channel's choice and Update's question stay;
  the question goes where a check finds another release than the one it named,
  the focus back on Update,
  so that it never names a release the page knows to be gone,
  and Update then names the newer one.
  Yes asks the server to install its newest, which it checks again,
  and the line under the versions names the release the server says it asked for.
  The channel is saved as it is chosen and stays on while its request runs,
  so that the focus stays on it and another choice goes out at once;
  the release check on the channel follows outside it,
  and a later choice's check supersedes an earlier one's.
  A sign-out ends the reading while the helper works and takes the question back;
  the next user who opens Maintenance reads it again.
  While Maintenance is shown,
  the section follows the server's events (`docs/api-v1.md`, "GET /api/v1/events"),
  each read drawn in place:

  | Event | When the server sends it | What Software update reads |
  |---|---|---|
  | `resync` | the stream opened again with no replay: after the server's restart, an update's among them | the versions, the helper's state and the last updates (`GET /api/v1/update`), and the setting |
  | `change` of `update.channel`, `update.auto` or `update.auto_window` | the channel, the automatic update or its window set, from any browser | the same |
  | `update` | an update asked for from another browser | nothing at once: the page takes Update's question back and follows it as its own, the reading every 3 s with its 30 s of grace; an event more than a minute old by the server's clock, replayed after a gap of the stream, reads the versions once |

  The server's start and an update's end are written before any stream opens,
  and a stream opened again gets a `resync` with no replay:
  the page learns of them by the `resync`.
  An update this page follows, from its request on and while it reads every 3 s,
  reads at its own pace: an event then reads the versions not at all.
  An event's read of the channel waits while this page's own change of it is under way
  and is made once when it has ended,
  and its answer shows nothing where a choice was made meanwhile.
  Whoever started an update,
  a read that finds the helper at work greys the buttons out,
  and a refused request of this page leaves them so while the reading goes on.
  One `resync` reads the settings twice,
  once for the channel and once for Maintenance's card,
  as showing Maintenance does: two regions do not share their reads.
  A page not shown reads nothing; showing it reads everything, as before.
  Events that come together make one read, and one more after it for those
  that came while it ran.
- **Maintenance** (with `restart`,
  which `update` and `reboot` include (docs/api-v1.md, "Authentication"),
  `reboot` for its reboot, or `settings` for its announcement,
  its time zone, its Cube intervals and its last two parts), in this order:
  **Announce on the LAN**, **Cubes loaded at once**,
  **Time zone** (with `settings`; AP Apartments v1.4, Block 4, D51-E): a text field
  (`#server-zone`) with the zone names the browser knows as its list,
  saved when the field is left or Enter is pressed, its line saying "Saved: {zone}."
  (emptied, it is sent as null and the server writes the system's own zone,
  which the line names),
  disabled until the setting is read; the line under it says what the zone is for,
  and, where the zone names no place (UTC, an offset, GMT, `Etc/…`, CET),
  a **warning** notice that the zone then names no place, so the server cannot know
  the place's rules, summer time among them,
  as the log's alert `time_zone` says (`docs/api-v1.md`, "GET and PUT /api/v1/settings");
  a name Go does not load is refused in the page's language (`setting_zone_bad`);
  **Languages for names** (with `settings`; AP Apartments v1.4, Block 6, D20-A):
  a checkbox for each of the six languages (`#label-languages`), none chosen by default,
  saved at once at each change,
  its line saying "Saved: {languages}."
  (the languages' own names, "none" for an empty list),
  disabled until the setting is read;
  the list is kept in the fixed order whichever box was chosen first,
  and given to the page (`me.label_languages`) as it is saved,
  so that the name fields show their translations at once;
  taking a language off deletes no label (`labels.languages`, `docs/api-v1.md`);
  the Cube intervals with **Refresh the Cubes** after the refresh's,
  **Settings file**, **Restart** and **Reboot the computer**,
  each under a bold title:
  **Restart the server** asks first and restarts the server through its
  service manager (`docs/api-v1.md`, "POST /api/v1/restart");
  the page then asks `/healthz` every two seconds until the server reports a new start,
  reads the data again and says when it started,
  or says after two minutes that it has not come back.
  Where the server cannot be restarted from this page the button is missing
  and the server's reason is shown,
  such as a server in a terminal or an open server asked from elsewhere than the box.
  The settings of the settings file that changed since the start and apply only
  at the next one are listed under it, by name, and counted in the card's head,
  with the card's own settings that wait for it.
  Under them, where the server's last read of the settings file found
  that the next start refuses something, the card says so,
  edged in the warning's colour, with a line each:
  the settings that changed, by name,
  and the refusal's text in the page's language by its code (`refusalText`;
  AP ErrorCauses, D2-A),
  the start's own English text where it has none;
  either may quote a value, a secret's named by its variable.
  The file's refusal stands alone, without a setting,
  where it does not parse or cannot be read (`docs/api-v1.md`,
  "GET /api/v1/restart, POST /api/v1/restart"):
  a line that is not `KEY=VALUE`, UTF-16 text and a line too long to read
  are said with the file and the line's number,
  and a certificate and a key that do not load by their settings,
  the check's English text in brackets (AP ErrorCauses, D6-A).
  It stands there, beside what waits for the next start and above the reboot,
  because a restart, an update or a reboot then leaves the server down
  until the file is fixed:
  the owner reads it where the restart is asked for.
  Meanwhile the card's head says so in a badge of its own, amber,
  **next start fails**, beside the count of what waits, where something does,
  also while the card is folded;
  and the restart's question and the reboot's,
  which otherwise promise a server back,
  end with a sentence of their own:
  the server's next start refuses the settings file as it is,
  and the server does not come back until the file is fixed.
  The card reads what the next start refuses only with `restart`,
  which `reboot` includes,
  so the reboot's question says it to every holder of `reboot`
  but where `restart` is disabled for every role.
  The notice blocks nothing, and the restart is offered all the same;
  a read that finds nothing refused, Reload now's among them,
  takes it away, with the badge and the sentence.
  **Announce on the LAN** (with `settings`) chooses **Automatic**,
  **On** or **Off** for the setting `announce`:
  the announcement by mDNS for `massimo discover`, the apps and Home Assistant,
  Automatic on unless the server listens on the loopback,
  as behind a reverse proxy.
  The line under it, which the list names as its description,
  says whether the server announces itself now,
  or that a change waits for the next restart;
  where `-announce`, `MASSIMO_ANNOUNCE` or the app that carries the server
  decides, the choice is read-only and names it, the app in words of the
  page's language (`docs/api-v1.md`,
  "GET and PUT /api/v1/settings").
  **Cubes loaded at once** (with `settings`) chooses **Automatic**, **All**
  or **One** for the setting `page.cubes_loaded` (below, "One Cube at a time");
  **Automatic** says what it is on this server,
  and the page follows a change at once.
  **Poll the Cubes every**,
  **Refresh the Cubes every** and **Look for Cubes every** (with `settings`)
  choose the intervals `poll_interval` (10 s to 1 h, 10 s by default),
  `refresh_interval` (Off, 30 min to 7 days,
  6 h by default) and `discover_interval` (Off, 1 min to 1 day,
  30 min by default) from a list of steps,
  and **Re-read the radio budget after a hold every** the duty cycle's hold
  `duty_wait` (1 min to 1 h, 10 min by default).
  Each is the list of steps the Limits card's rows are (below):
  first **Default** with the server's value, "Default (6 hr)",
  which is sent as none, so that the store keeps no copy of it,
  then the steps, the default's own among them, which the store then holds;
  a value set through the API that is none of them is listed as well.
  The line under each, which the list names as its description,
  says what it does: the device list asked for,
  which costs the Cube no radio time;
  a new connection that reads everything the Cube holds;
  the search for Cubes on the LAN;
  how long radio commands wait at a used-up duty cycle before the Cube's budget
  is read again.
  It then gives this run's value,
  or says that a change waits for the next restart; where `-poll`,
  `-refresh` or `-discover-interval` decides,
  the choice is read-only and names the flag.
  **Refresh the Cubes** (with `restart`,
  so that a manager has it without the intervals)
  reads every Cube the server serves again at once, one after the other,
  with **Refresh now** (`POST /api/v1/cubes/{sn}/refresh` for each):
  a new connection that reads everything the Cube holds,
  what its devices and their batteries last reported among it,
  and nothing goes by radio.
  The button turns until the last Cube has answered,
  and under the row each Cube's line says, as its answer comes,
  that it was read again and when, or the error;
  then the page reads its data again.
  Showing Maintenance again takes the lines back, but not while a run goes on,
  and a sign-out ends the run with nothing shown.
  **Settings file** names the file and when the server last read it;
  **Reload now** reads it again at once, as SIGHUP does (`docs/api-v1.md`,
  "POST /api/v1/reload"), and says what changed,
  or why the file was not read, in the page's language where the server knows
  the kind of the error (AP ErrorCauses, D6-A).
  **Reboot the computer** (with `reboot`, the owner's) has a delay in seconds,
  60 to begin with, 0 to 3600, and asks first,
  naming the delay, before it asks the server (`docs/api-v1.md`,
  "GET /api/v1/reboot, …");
  while the reboot waits the row says when it comes,
  and **Take the reboot back** takes it back;
  from its time the page follows `/healthz` as for the restart,
  for up to five minutes,
  and says when the computer is back, that it has not come back,
  or why the reboot failed while the old server still answers.
  Where the computer cannot be rebooted from here
  the delay and the button are missing and the server's reason is shown:
  the switch is off, the helper is not installed, a server in a terminal
  (`docs/admin/updates.md`, "Rebooting from the web UI").
  **Factory reset of a Cube** (with `factory.reset`, the owner's)
  has the Cube to choose and **Factory reset …**,
  off for a Cube the server is not connected to.
  It asks under the row, naming the Cube:
  its rooms, devices and programmes are lost, make a backup first,
  and type the Cube's serial, the button off until it is typed;
  **Cancel** takes the question back.
  The row says that the Cube answered that it accepts the reset,
  which it says only where the Cube answered `A:`,
  or why not (`docs/api-v1.md`, "Factory reset").
  A user limited to apartments has no such row, and with an apartment
  chosen neither is it drawn.
  The card is drawn in place each time Maintenance is shown and after each of its changes:
  the delay typed, a question and the focus stay.
  The announcement and the intervals are saved as they are chosen,
  each staying on with the choice in it while its request, the PUT alone, runs,
  so that the focus stays on it,
  and showing what is stored once it has answered.
  The line under each then says "Saved:" with the choice as its list names it,
  "Saved: 1 hr.", "Saved: On.", in green, and goes by itself once read
  ([Toasts](web-basics.md#toasts));
  a change that failed says why, in red, and stays until the next choice,
  which starts with the line empty, so that a screen reader is told of each.
  The line keeps its place while it is empty,
  so that no row below it moves at a save, while it runs, or at its fade,
  and stands a little below the line that says what the row does,
  apart from it, not only by its colour.
  A read of the settings that fails says so on each of these rows,
  but on one whose line says already that its own change failed;
  the next read that succeeds takes that back.
  The restart's question goes where the restart is no longer offered,
  the reboot's where the reboot is not, or a reboot waits, asked for elsewhere.
  A sign-out ends the following of a restart or a reboot,
  takes the questions back and forgets the delay typed.
  While Maintenance is shown, the card follows the server's events too:

  | Event | When the server sends it | What Maintenance reads |
  |---|---|---|
  | `change` of `announce`, an interval or a limit | the setting set, from any browser | the settings (`GET /api/v1/settings`), Limits' with them; for a window limit or a stale threshold the rooms too, whatever page is shown |
  | `settings_read` | the settings file read again: changed on disk, SIGHUP, Reload now; and at the start, after `server_started`, where the start found notes on the file | at `info` nothing: the event names what waits for the next start, its time is when the file was read, and the next start refuses nothing, so the card takes a refusal away; at `warn` the restart's row (`GET /api/v1/restart`): the read found the next start refuses something, or a note on the file, and the row names what the next start refuses, never a note |
  | `reboot` | a reboot asked for, begun or failed | the reboot's state (`GET /api/v1/reboot`) |
  | `reboot_cancelled` | a reboot taken back, or the owner's switch turned off | the same |
  | `resync` | the stream opened again with no replay: after the server's restart | the settings, the restart's row and the reboot's |

  A `change` of a window limit or a stale threshold reads the rooms on every page,
  not only here:
  the server sends a `change` to every stream, which needs `read` alone,
  so the rooms are read again for every role, `settings` held or not.
  `restart` reads nothing: the server is going away,
  and its start says what it is like when it is back.
  A restart or a reboot this page follows reads at its own pace,
  `/healthz` every 2 s, and an event reads its row not at all meanwhile;
  a reboot that waits keeps its timer through a read that finds the same reboot,
  and ends it where the read finds it taken back.
  An event's read of the settings or of the reboot waits
  while this page's own request of them is under way and is made once when it has ended,
  and its answer shows nothing where one was made meanwhile.
  After **Reboot the computer** and before **Factory reset of a Cube**,
  for an owner, **Maintenance mode** with its **Switch on**
  ("Maintenance mode").
- **Limits** (with `settings`, AP ServerLimits), after Maintenance:
  how long a thing may last before the page warns of it,
  and how long the log, the audit and the finished commands are kept,
  with its help in the card's head.
  **Window open: warning after** and **Window open: alert after**
  choose the settings `window_warn_after` and `window_alert_after` (`docs/api-v1.md`,
  "GET and PUT /api/v1/settings"):
  how long a window may stay open before its sign on its room's tile,
  in the room's list and in the Cube's problems turns amber with a triangle,
  and then red with a cross.
  Each is a list saved as it is chosen, as the Cube intervals are,
  staying on with the choice in it while its request runs:
  first **Default** with the server's value,
  "Default (5 min)" and "Default (10 min)",
  which is sent as none, so that the store keeps no copy of it;
  then the steps 1, 2, 3, 5, 10, 15, 20, 30 and 45 minutes,
  1, 2, 4, 8, 12 and 24 hours,
  and a value set through the API that is none of them, listed as itself.
  The line under each says what it does, and names the steps it cannot take.
  The server refuses an alert under the warning, equal allowed,
  and the steps it would refuse are listed but off,
  by the other's value in effect as the page last read it:
  in the warning's list each step above the alert in effect,
  in the alert's each step under the warning in effect,
  Default too where its value would be refused.
  The line under the row says "Saved:" with the value as its list names it,
  "Saved: 3 min.", "Saved: Default (5 min).", and goes by itself,
  or why it was not, the server's refusal in the page's language
  (`setting_alert_under_warning`, `docs/api-v1.md`, "Error codes"),
  its two times named as the lists name them, "15 min", not "15m",
  which stays until the next choice;
  a change that failed reads the settings again,
  so that the steps that are off follow what the server holds.
  A read that fails says so on each row,
  but on one whose line says already that its own change failed,
  as it does under **Announce on the LAN** and the Cube intervals;
  the next read that succeeds takes that back from every row it was said on,
  theirs too, and leaves a change's own line.
  **Radiator thermostat unreachable after** and **Wall thermostat unreachable after**
  choose `stale_after` and `stale_after_wall`:
  how long a thermostat may report nothing new before its values count as out of date,
  its room's tile shows the clock and its entry says how long:
  Rooms, "Values may be old".
  A radiator thermostat's steps are 12, 24, 36 and 50 hours,
  3, 4, 5, 7, 14 and 30 days, 50 hours by default;
  a wall thermostat's 6, 12, 24, 36 and 48 hours, 3 and 7 days,
  24 hours by default.
  Where `-stale-after` fixes them for the run (`fixed_by`), both are read-only,
  and their lines name the flag and its value;
  a value set through the API meanwhile is the one a start without the flag takes.
  **Keep the log** chooses `log.keep_days`:
  14, 30, 60, 90, 180 and 365 days, 2, 5 and 10 years, and **Forever**,
  30 days by default.
  A time shorter than the one in effect removes the older entries at once,
  so it asks first, under the list, naming the time, the choice shown meanwhile,
  and the focus stays on the list:
  the arrow keys, which a closed list takes at once in Chromium off the Mac,
  move on through the times, the question following the choice,
  and one that shortens nothing takes it back.
  Tab reaches **Cancel** and **Shorten**;
  **Shorten** saves the time,
  off while the row's save of an earlier choice runs,
  and **Cancel** or Escape leaves the value as it was, the focus on the list,
  as a click outside does, the focus going where the click went.
  A read or a save after which the choice shortens nothing takes the question back,
  another browser's shorter time among them.
  Forever and a longer time are saved at once.
  **Keep the audit** chooses `audit.keep_days`:
  30, 60, 90, 180 and 365 days, 2, 5 and 10 years, and **Forever**,
  365 days by default;
  the page offers it only to who holds `audit` as well,
  who may read the audit,
  and the server refuses the setting to anyone else (`docs/api-v1.md`,
  `capability_required_to_set`; AP ServerLimits v1.2, Block 7).
  **Keep finished commands** chooses `commands.keep_days`,
  how long a command a line of the log opens is kept with its steps:
  the log's steps, **Forever** by default,
  so that any number of days asks first.
  A shorter time in either asks first as the log's does,
  since the older entries go at once (`docs/api-v1.md`,
  "GET and PUT /api/v1/settings").
  Each row's question is its own (AP ServerLimits v1.1, Block 6),
  and one is open at a time, as every box that floats is:
  a choice in another row that asks closes the first.
  A row the page stops showing, its role having lost `audit`,
  takes its question with it.
  Every list of the card and of the Cube intervals names its times by one rule,
  in the page's short units, as the browser writes them (`shared/duration.ts`):
  seconds under a minute, minutes under an hour,
  hours up to and including 48 hours, days up to 366 days, years beyond,
  "10 sec", "30 min", "24 hr", "48 hr", "3 days";
  a value not whole in its unit, which only the API sets,
  adds the units below it ("1 hr, 30 min", "2 days, 2 hr");
  the log's days read in days up to 366, then in years ("2 yrs"),
  and 0 is the row's own word, Off or Forever.
  A closed list opens at Space in every browser.
  Firefox on Windows closes a list opened by Alt+ArrowDown at once,
  a plain list on another page too, while Chrome keeps it open:
  the browser's own behaviour, which the page does not change
  (the owner's test of 2026-11-29).
  At a change of a window limit or a stale threshold,
  made on this page or another, the page reads its rooms again,
  whatever page is shown:
  the server gives each open window its times and each thermostat its stale flag
  by them (`docs/api-v1.md`, a device's `window`),
  and the tiles' signs follow at once.
  The server sends the `change` to every stream,
  so the rooms are read again for every role, `settings` held or not.
  The card is read with Maintenance's settings, in one read,
  each time Maintenance is shown and at the events that read them (above),
  and is drawn in place, the focus where it was.
- **Server backups** (with `backup.retry`, which `backup.server` includes;
  `docs/api-v1.md`, "Server backups"):
  the server's own store and the files beside it, encrypted for the keys set,
  made each night and copied to the targets.
  At its top, while no key is set,
  a note that server backups are off until one is, the server making none,
  and to the owner that one is added under Keys; once one is,
  when the server backs itself up, at `serverbackup.time` on its own clock.
  After all passwords were removed (docs/server.md, "Invalidating for all"),
  a holder of `audit` sees there a warning:
  all passwords were removed on <day>,
  and a backup made before that restores no password.
  It stands while the log's alert `invalidated`
  of the step `passwords` or `keys` is open
  (`GET /api/v1/log/alerts`, with its lines, which name the step,
  page after page until one is found; the newest one's day),
  stays as it was while the server answers `pending`,
  which the card asks again every 5 seconds while it is shown,
  and goes once it is settled under **Log**;
  ending the sessions alone brings none.
  The card reads the alerts each time Maintenance is shown,
  and at a `settled` or `invalidated` event and a `resync`
  while it is shown.
  With `backup.server` beside it **Upload a backup…**, a file made elsewhere,
  taken to the local target and kept until it is deleted,
  and **Back up now**, off while no key is set, which makes one for every target
  that takes it and says when, and on which target a copy failed and why.
  The card's head says **off** while no key is set,
  counts the backups and the failures, a backup or a copy,
  and says **behind** where a target is.
  The errors of a backup, a copy, a job's steps, a target's test and scan,
  and a restore are said in the page's language by their codes (`refusalText`;
  AP ErrorCauses, D3-A), one without a code in the server's words.
  Where the server took an action and the read that follows it fails,
  the action's line says how it went, then why the list cannot be loaded,
  and that once; a target or a key added,
  a target or a key's label saved and a key confirmed stand all the same,
  put into the list as the server answered them,
  so that the next save does not send what was,
  and a key made has its row, where its secret part shows.
  A read that follows no action says why under the targets or the keys,
  the list of backups' at the card's top.
  A read of the targets or of the keys that a newer one,
  or a change's answer, overtook is dropped.
  - **Backups**:
    a fold per backup, newest first, its head when it was made, its size,
    its SHA-256 shortened, which a click copies whole without unfolding,
    why (scheduled, by hand, before an update, before a restore, uploaded),
    and its marks: failed, a copy failed, pinned or pinned until a date,
    made by another box;
    top right its menu **⋯** (AP ServerBackup, D28-A):
    with `backup.server` **Download**,
    **Check all** (each copy read back for its size and hash, without the key),
    **Pin** or **Unpin**,
    for the owner alone **Restore…** and **Check with the key…** (below),
    and with `backup.server` **Delete** where no target holds a copy of it (it failed,
    or its copies are missing), which asks first, under **⋯**,
    and the backup goes from the list, the focus going to the **⋯** of the next backup,
    else of the one before, else to **Back up now**, **Upload a backup…**
    or the card's title.
    A choice of it gives the focus back to **⋯**;
    Check all, Pin and Delete open the fold, whose line says how they went,
    Download only where it failed, and Restore… and Check with the key…,
    whose dialog says it, leave it as it is.
    Inside, who asked, the version that made it, its label,
    a failed one's error and next try,
    and a menu button per target named after it,
    its copy's state in its colour, an icon and a word:
    there (green, ✓), not there (amber, the triangle: it never went there),
    missing or failed (red, the cross), and pulled where it was.
    Its menu shows the copy's file, a local copy's full path on this box,
    and the SHA-256 where it is there, each copiable,
    when it was pushed and last checked,
    and a failed or missing one's error and next try;
    with `backup.server` then **Push** where it is not there,
    **Pull** to this box from another target,
    **Verify**, that copy alone read back as Check all reads each,
    and **Delete**, which asks first, under the copy's menu button,
    saying so where no other copy of the backup is there,
    and the backup goes from the list with its last copy.
    The menus open and close as the page's others do,
    the arrow keys moving between their items,
    and a choice gives the focus back to the menu's button.
    With `backup.retry` **Retry** stands under the copies where something of it failed.
    A holder of `backup.retry` alone sees the backups,
    their copies and the targets' state, each copy's menu without its actions,
    with **Retry**, and nothing more.
    Each action says how it went under its backup.
  - **Restore…** (the owner's; AP ServerBackup, D6-A,
    D7-A) opens a dialog over the page, named by the backup's time.
    First the key, the secret key of one of the keys the backup was made for:
    pasted, or read from its file in the browser (**Read a key file…**,
    its text not shown, **Forget the file**).
    The page holds it while the dialog is open,
    sends it in each request's body and stores it nowhere: closing the dialog,
    another page shown and a sign-out clear it.
    **Open the backup** asks the server's plan of every scope
    (`POST …/server-backups/{id}/restore/plan`); a key that does not open it
    is refused with why.
    Then what the backup holds: when and by which version it was made,
    that another box made it, that its store is brought to this version's;
    a switch per scope, System settings, Users and sign-in and
    Integrations, then a switch per Cube by its name and serial,
    saying whether this server has it, then Apartments and History
    (the server's order, the Cubes between: `RestoreScopes`),
    each scope with its rows from the backup and this server's that go,
    nothing ticked;
    for a backup of another box **Take the backup's identity** with its warning,
    and that the other box still answers on the network;
    **The env file** and **The TLS files**,
    each off with the server's reason where it cannot put them in place (`env_refused`,
    `tls_refused`); where the server cannot restart itself, a note,
    and users and sign-in and the identity off.
    What every scope together would refuse is said, with the rows missing.
    **Restore…** asks the plan of what is ticked,
    the switches and **Back** off meanwhile,
    and stays there with its refusal and the rows missing,
    or goes on to a confirmation that names what it replaces,
    that a backup is taken first and kept pinned for 30 days,
    and whether the server then restarts; **Back** returns to the choice.
    For a backup from before this server's key (docs/store.md,
    "A backup from before the box's key") a note says that nothing in it
    that lets someone in comes back, and the identity is off with the reason.
    With users and sign-in or integrations ticked,
    **Restore…** then shows **What is added**:
    every account with the role it gets here
    (one that comes with it marked as new and without any right),
    every sign-in provider with its issuer, client id and restrictions,
    every integration with its address and users, and the roles added;
    **Add these** confirms that list and goes on,
    and a list that changed meanwhile goes back to the choice.
    **Restore** sends it (`POST …/{id}/restore`);
    the dialog stays open meanwhile,
    but for another page shown (the browser's Back),
    which takes it away until Maintenance is shown again.
    A refusal (`409`, rows missing or no owner left) goes back to the choice
    with its list.
    Done, the dialog lists what it restored, an error after the store changed,
    the secrets to enter again,
    and that what the server wrote between the backup taken first and the
    restore is in neither;
    the server's restart is followed as Maintenance's Restart the server is
    (`/healthz` every 2 s), saying when it is back, or why it did not restart;
    then each Cube whose configuration the Cube restore could write is a link to it:
    Cube settings, that Cube chosen, at its Backup and restore.
    The key goes from the page once the restore is done or the check has given
    its verdict.
    A restore that ends while another page is shown closes the dialog,
    and the card's top says how it went at the next showing of Maintenance.
    While the dialog is closed, the card's top says how the restart goes,
    until Maintenance is shown again, or the showing after where it ended
    while another page was shown.
  - **Check with the key…** (the owner's) takes the key as Restore… does,
    then **Check** (`POST …/{id}/check-key`) gives the verdict:
    whether the key opens the backup and its store is whole,
    which box made it, and the files it holds.
  - **Targets**:
    with `backup.server` a panel per target, its name,
    its kind and its marks (**active** where backups are pushed to it by themselves,
    named by the switch's words, else off;
    behind: no copy for two of its periods; its secret lost),
    then what it takes, what it keeps and its last copy;
    its form is drawn from what the server says of the target's kind
    (`GET /api/v1/server-backup-targets/kinds`): a text,
    a path of this box (under the data directory where relative), a number,
    a switch or a choice,
    and a secret as a password field that never shows what is stored,
    saying whether one is kept, written only,
    sent where one is typed and only for a kind that has one,
    another kind chosen forgetting it,
    and required again where one is kept and a change would send it elsewhere
    (AP ServerBackup v1.1, D26-A: a field's `where`,
    a WebDAV URL's or a Nextcloud server's scheme, host or port,
    an SMB host, port or domain, a `user@domain`'s among them),
    with a note under it in place of whether one is kept, amber with its mark,
    naming the fields and saying why:
    the server takes such a change only with it;
    where the server refuses a save for want of it (`backup_target_secret_again`)
    though the page read the place as the same (a host the browser writes otherwise,
    an IDN or `127.1`), the note names the fields of a `where`,
    until a save goes through;
    a new folder, user or schedule asks for nothing;
    a switch and a choice show the field's default where nothing is set;
    a text has its hint `serverbackup.hint.<kind>.<key>` under it,
    where the kind has one (WebDAV's whole folder URL with an example,
    Nextcloud's server, user and folder);
    while a field's value matches the `warn` the server gives it (plain `http:`
    to a WebDAV target),
    its note `serverbackup.warn.<kind>.<key>` stands under it,
    a general one where a kind has none, amber with its mark,
    describing the control, and Save stays on.
    While the page does not know a target's kind (its kinds not read,
    or a kind of a server newer than the page), its fields are shown off,
    with why, and Save leaves them as they are; then **Takes** (every backup,
    or the first of each day, week or month), **Keeps** (the last so many,
    and so many daily, weekly, monthly and yearly, 7 days,
    4 weeks and 6 months for a new one),
    and **Backups are pushed here automatically**, whether copies go to it.
    A local target says that a backup on the same disk does not survive the disk.
    The form keeps its changes as a settings form does,
    with its disk in the card's pill and ☰'s, **Test**,
    which has the server reach the target as saved and write to it,
    and so is off while the form holds changes,
    **Save first** beside it and describing it (v1.1, D27-A), Reset and Save;
    **Test**, which opens a closed panel to show its result, and **Remove**,
    which asks under ⋯, the files staying, are items of the menu ⋯ at the top
    right of the target's head (AP Dropdowns v1.3, Block 13), and a Remove
    answered Yes gives the focus to a neighbour's ⋯.
    A target saved, tested or trusted well clears the line under the targets,
    which said how an earlier action went (an add whose read failed).
    **Add a target** chooses the kind first,
    with the kind's note under it where it has one (`serverbackup.kindNote.<kind>`:
    SFTP's, that the server makes its key;
    Nextcloud's, where its app password is made);
    added, the target is read for the backups it holds,
    and the line says how many it found.
    An SFTP target shows the public line of the key the server made for it,
    which copies itself, to put into the host's `authorized_keys` for its user
    (AP ServerBackup, D8-A).
    The host's key that **Test** or the add's read stopped at stands under the form
    until Maintenance is shown again, the target is saved,
    or it names another host or port than the one reached, whose key it is not:
    one not trusted yet with its fingerprint and **Trust this host key**,
    which saves it as the target's Host key,
    its other fields as stored, not as the form holds them,
    puts it into the form's changes not saved, so that their Save keeps it,
    and gives the focus to ⋯, whose Test stays on offer, or to Save where the form
    holds changes;
    one other than the key trusted, in red beside that one, with no button,
    since only the host tells a host set up anew from someone standing between:
    a key changed on purpose goes into Host key by hand.
    A kind's name and its fields' names are the texts `serverbackup.kind.<kind>`
    and `serverbackup.field.<kind>.<key>`;
    a kind added later needs no form of its own.
    A holder of `backup.retry` alone sees each target's name, kind,
    marks and line.
  - **Keys** (with `backup.server`, which reads them;
    the owner alone changes them): a row per key, its label,
    its kind (post-quantum, classic or SSH),
    its fingerprint and a copy of its public key, long for a post-quantum one,
    and for the owner its **Label** in place (AP ServerBackup, Block 14),
    a settings form of its own with its draft,
    its disk in the card's pill and ☰'s,
    Reset and **Save the label**, off while the label is as stored,
    an empty one naming the key by its fingerprint,
    and, at the right end of the key's first line, its menu ⋯ with **Remove**
    for the owner, which asks first, under ⋯; a key that goes with the focus in it
    gives it to the next key's ⋯, the one before's, **Add a key** or the title.
    The owner's **Add a key** takes a label and asks how:
    **Make a post-quantum key**, which lasts against a quantum computer,
    its public key about 2000 characters, or **Make a classic key**, short,
    beside an `ssh-ed25519` key (AP ServerBackup, D17-C),
    the kind the keys set take offered first and the other one off,
    the choice's line saying why;
    or **Paste a public key of my own**, `age1pq1…`, `age1…` or `ssh-ed25519`,
    an `ssh-ed25519` line without a label named by its comment,
    a fingerprint in it left out, which the label's line says.
    A key made is shown once, as text with its copy and with **Save as a file**,
    until it is confirmed, its hour is over, another page is shown,
    the card is folded or the user signs out; its row says until when it waits,
    an hour, encrypting nothing meanwhile, and asks for its last six characters,
    or the whole key pasted, which **Confirm** sends;
    a confirmation after its hour reads the keys again, and the row goes.
    A key of the other kind than those set is refused with why:
    age puts no two kinds of key into one file.
    The card is read each time Maintenance is shown (the list; the targets,
    the keys and, once,
    the kinds with `backup.server`) and after each of its actions;
    while Maintenance is shown,
    a `server_backup` event of the server's jobs reads the list and the targets again,
    not while an action of this page runs, and a `resync` reads it all.
  A fold, a panel, a question and what is typed stay through a read.
- **Cube backups** (with `backup`):
  a fold per Cube, the cube, its name and serial, its sign,
  and how many backups the server keeps of it in its head, a single Cube's open;
  the card's head counts them all.
  In each, and on Cube settings for the Cube shown,
  **Download backup** saves the Cube as it is now, as YAML or JSON (**Format**).
  The server keeps the Cube's backups in its store,
  listed newest first with why each was taken (after a change, by hand,
  before a restore, or the file a restore was sent), its size and who asked:
  one follows by itself an hour after the Cube's configuration last changed,
  at the latest two hours after the first change (the settings `backups.*`,
  docs/api-v1.md, "Backups"), also across a restart of the server,
  which takes a pending one as it stops,
  and a line says when while one is pending;
  while none is, a line under a list of backups says that nothing changed
  since the newest one, and that the server takes one after a change.
  Each list is read when its page is shown,
  and after a load onto the page once the page knows its Cubes.
  **Take a backup now** keeps one by hand.
  Each row has a menu **⋯** at the right end of its first line (AP Dropdowns v1.2,
  Block 5) with **Download**,
  with `restore` **Restore…**,
  **Compare with the one before**,
  which lists what changed as the restore would send it,
  and, with `restore`, **Delete**, which asks first, under ⋯.
  ⋯ turns while one of them is under way.
  **Restore from file…** (with `restore`) takes a backup file instead.
  A restore first shows its plan, the steps with the radio ones marked,
  the notes, what the radio commands cost of the hourly budget,
  how much of it is used now and the ceiling the restore keeps under,
  that past it the restore waits and goes on by itself,
  also after a restart of the server,
  and what is locked while it runs: names, rooms and pairing until the devices
  are moved, the settings until the end; temperature and mode stay free.
  It sends nothing until **Send N commands**, which asks first
  (AP Dropdowns v1.3, D35-A, Block 14), for a stored backup's plan and a file's alike:
  a warning under the button that the Cube's settings become the backup's or the file's,
  and, once the Cube's list is read and the server keeps backups of it,
  that its present ones are kept first as a backup,
  and the answer that goes on is named like the button and has the focus.
  Cancel, Escape, a tap outside and a change of page send nothing;
  Cancel and Escape give **Send N commands** the focus back.
  While the answer is sent **Send N commands** stays, off, and the question with it;
  once the server has taken the restore the plan gives way to its progress,
  whose title has the focus,
  and where the server refuses it, the plan stays, the box says it was not sent,
  and **Send N commands** is back with the focus.
- **A Cube's restore, going and over** (AP HouseSettings, Block 8),
  in the Cube's box on both pages, above the list of backups
  as the planned restore is, as the server keeps it (`GET …/restore`):
  also one another user started, and after a reload.
  Its title says the state in words with its mark:
  running, waiting, done, aborted, interrupted or failed.
  Under it, first and marked, one line for each device a move left in no room
  (`no_room`), with that **Retry** puts it right; the line stands also
  while the restore is closed.
  Then when it started and by whom, what it waits for or how it ended
  with the reason (`why`; an abort or an interruption that names a parted move
  says both; a status a screen reader is told of),
  how many steps are done,
  while it runs the budget used, the ceiling and what is locked
  (where the restore counts more than the Cube last reported, `counted_pct`,
  it says that figure and why),
  and every step with its state in words.
  **Abort** asks first and says what stays on the Cube.
  Once over, the box names the devices whose move is not done
  and lists the steps not sent with why, the settings apart (`kind`),
  all steps under a fold,
  with **Retry** (the steps not done; a restore that did not end done)
  and **Restore the backup from before**,
  which opens that backup's plan like any restore
  and is absent where none was taken.
  **Abort**, **Retry** and the backup from before need `restore`;
  the box itself is for those who have `backup`.
  **Close** leaves one line with the state, whose **Show** opens it again;
  a restore that is over when the page first sees it starts as that line.
  The page reads it with the Cube's list, at the stream's events
  (`restore_started`, `restore_step`, `restore_done`, a restore's `config_run`
  and a resync) and every 5 s while it goes and its page is shown.
  A plan shown is brought into view and its title has the focus;
  a refused Send, Retry or Abort is said right under the restore.
  A Cube's boxes on both pages show the same restore, and a fold open,
  a deletion asking,
  the format chosen and a restore planned stay while the lists are read again;
  while a restore runs,
  its Cube's **Restore…** and **Restore from file…** are off in both places,
  and a stored backup's plan closes once the list no longer has the backup.
  A Cube that is not in the server's store (a run with `-addr`) has no list;
  its download and the restore from a file work as before.
  After the served Cubes' folds,
  each Cube the server keeps backups of and does not serve,
  one taken out of the configuration or only found on the network,
  also one no longer on the network,
  has a fold of its own (`GET /api/v1/backups/unserved`,
  read when the page is shown and after a delete),
  closed at first, with its name where it has one, marked **not served**,
  with its count kept;
  the card's head counts its backups too.
  Its box has the format,
  its backups, each with **Download**, **Compare with the one before** and,
  with `restore`, **Delete** in its ⋯,
  and a note that a backup of it goes onto another Cube by downloading it
  and that Cube's **Restore from file…**;
  it has no **Download backup**, **Take a backup now**,
  **Restore…** or **Restore from file…**.
  A Cube without backups has no such fold,
  and the last backup deleted takes it away.

## Maintenance mode

The card that the page shows meanwhile is under
[The maintenance card](web-start.md#the-maintenance-card).

An owner can switch the mode on under **☰** → **Maintenance**,
in the card **Maintenance**, with **Switch on**.
The page asks first, then for your password.
Tick **keep the Cube proxies open** where programs on your network that reach a
Cube through the server are to go on; else they are cut off with the rest.
The page then shows the maintenance key **once**:
copy it and keep it as you keep a password,
since without it the mode ends only on the server.
**Enter with the key** takes you in with it.
Do not close or reload the page before you have copied the key.
If the page is reloaded, the tab is closed, the network drops,
or somebody signs out or in in that tab before the key is copied,
the mode is on, nobody holds the key,
and it can only be ended on the server.
Once it is ended there, the page loads itself anew and the key goes.
Your sign-in, like everybody's, waits until the mode has ended.
The server on a phone has no such switch on its pages:
it is on the app's card
([The server on the phone](app-phone-server.md#the-server-on-the-phone)).

**The owner's switch** (AP IncidentTools v1.1, Block 10;
`ui/src/maintenance/Switch.tsx`)
is the row of the Maintenance card after **Reboot the computer**,
there where `GET /api/v1/me` says `maintenance_switch`:
**Maintenance mode**, a tick box **keep the Cube proxies open**, unticked,
and **Switch on**, which asks what the mode shuts and how it ends;
the server then asks for the password where none was entered in the last
5 minutes.
The answered maintenance key takes the row's place, shown once,
with its copy and **Enter with the key**, which enters as the card does.
The page keeps the key in no storage.
If the page is reloaded, the tab closed, the network drops,
or somebody signs out or in in that tab before the key is copied,
the mode is on, nobody holds the key, and only the box ends it.
While the key is shown the page asks `/healthz` every 5 s,
and loads itself anew once it says the mode is over,
so that a dead key does not stay on the screen.
From before the request until a load of the page or a sign-out,
`app.js` holds the maintenance card back (`holdMaintenance`):
the first refusal stops the poll and the stream, and the key stays;
where the switch fails, the card comes then.

**For all users** (AP IncidentTools v1.3,
Block 7; `ui/src/maintenance/ForAll.tsx`) follows the switch in the Maintenance card,
for an owner signed in by their own session, the maintenance session among them;
not for a key, and not on a server without users.
**End all sessions…** reads what the step would end
(`GET /api/v1/auth/invalidation`) and asks with those counts;
the server then asks for the password,
and the row's line says how many sessions ended.
**Remove all passwords…** opens the fields of the owner's new password,
twice, held to the rule as every new password is;
**Remove all passwords** asks with the counts and the other users' ways back,
and the server for the current password.
An owner who has no password is asked through the sign-in provider instead,
as for every such action.
**Confirm addresses again…** (Block 9) reads how many verified addresses
it would set back (`?step=addresses`),
says in the question what the address still receives
and what stops working until each user has confirmed,
and the server asks for the password.
It spares nobody, the owner's own address included.
The row's line says how many addresses are to be confirmed.
The other owners' one-time codes then stand under the row,
each with its copy and its end,
until **I have kept them** or a sign-out;
the page keeps them in no storage, so a reload loses them too.
A lost answer loses the other owners' codes,
which are then given anew from the Users page.
In maintenance mode a line says they sign in once it is off.
Nothing is read until a button is pressed.
The **Server backups** card's warning comes as after the command.

The apps' connect page lists a server whose probe says `maintenance` as
**in maintenance**, and its ⋯ then offers no sign-in and no page of the server;
a tap opens it, to the card.

The connect page's card of the server on the phone (`ui/src/connect/corecard.tsx`;
docs/app.md, "The server on the phone") has a switch **Maintenance mode**,
there where the status has `maintenance` and the server has an owner:
on asks first, off does not,
and its line of the state says **In maintenance.** while the mode is on.

## Ending everybody's sign-ins

After an incident an owner can, under **☰** → **Maintenance**,
in the card **Maintenance**, **For all users**:

- **End all sessions…**:
  everybody is signed out, on every device, also you elsewhere.
  You stay signed in where you are.
- **Remove all passwords…**:
  everybody is signed out, and their passwords go.
  You type your own new password there, twice.
  The page then shows a one-time code for each other owner, **once**:
  copy each and give it to that owner.
  Everybody else asks an owner or a manager for a one-time code.
- **Confirm addresses again…**:
  everybody's e-mail address, yours too, must be confirmed again
  ([Your e-mail address](web-email.md#your-e-mail-address)).
  Until a user has done so, no password reset and no mail to them as a manager
  is sent; the security mails still go to the address.
  Nothing is signed out.

The page first says how much it would end, and asks for your password;
an owner who has no password is asked through the sign-in provider instead,
as for every such action.
If the answer of **Remove all passwords…** is lost,
the other owners' codes are lost with it:
give them new ones under **System settings** → **Users**.
None of them can be taken back.
API keys stay.
After the first two, where the server sends mail, everybody with a confirmed address,
you too, then gets one mail that says what was ended and when,
and how to get back in.
