// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/roomchoice.tsx
 *
 * The choice of the room a device goes into (AP NewRoom v1.0, Block 2): the
 * shared Select with a last entry "New room…", which shows a text field for
 * the new room's name under it, at most NAME_BYTES bytes, the next control:
 * the focus stays on the select, which arrow keys and typing change too.
 * What is chosen is what PUT …/devices/{rf} takes (roomChosen), room_id or
 * room_name, and roomValid says whether it can be sent.
 */

import { type Draft, Select, TextField } from "./field";
import { useLang } from "./lang";
import { NAME_BYTES, nameFits } from "./name";

/** NEW_ROOM is the value of the "New room…" entry, which no room's id is. */
export const NEW_ROOM = "new";

/** What is chosen, as PUT …/devices/{rf} takes it: a room by its id, or a new one by its name. */
export type RoomChosen = { room_id: number } | { room_name: string };

/** roomChosen is what value, the choice's, and typed, the new room's name, choose. */
export function roomChosen(value: string, typed: string): RoomChosen {
  return value === NEW_ROOM ? { room_name: typed.trim() } : { room_id: Number(value) };
}

/** roomValid says whether the choice can be sent: a new room needs a name the Cube takes. */
export function roomValid(value: string, typed: string): boolean {
  return value !== NEW_ROOM || (typed.trim() !== "" && nameFits(typed));
}

/**
 * RoomChoice is the rows of the choice: the select of rooms (their ids and
 * names; undefined while they are not read, and then nothing to choose)
 * with "New room…" last, its value from draft or from value and
 * onChange, and while that entry is chosen the new room's name, newName. id
 * is the select's, the field's with "-new"; cls goes to both rows.
 */
export function RoomChoice({ label, id, name, help, cls, wide, rooms, value, onChange, draft, newName }: {
  label: string;
  id: string;
  name: string;
  help?: string;
  cls?: string;
  wide?: boolean;
  rooms: [string, string][] | undefined;
  value?: string;
  onChange?: (v: string) => void;
  draft?: Draft<string>;
  newName: { value: string; set: (v: string) => void };
}) {
  useLang();
  const isNew = (draft ? draft.value : value) === NEW_ROOM;
  return (
    <>
      <Select label={label} id={id} name={name} help={help} cls={cls} wide={wide} options={rooms ? [...rooms, [NEW_ROOM, t("room.new")]] : []}
        draft={draft} value={value} onChange={onChange} />
      {isNew && (
        <TextField label={t("room.newName")} id={id + "-new"} name="room_name" cls={cls} maxLength={NAME_BYTES}
          value={newName.value} set={newName.set} limit={{ text: t("name.long", { n: NAME_BYTES }), over: !nameFits(newName.value), cls: "room-name-long" }} />
      )}
    </>
  );
}
