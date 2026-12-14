// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/prefs/Appearance.tsx
 *
 * My settings' Appearance as a part, drawn once and updated in place:
 * the mode, the colour scheme, the blinking signs and the window's and
 * the radio's drawings, each saved at once as appearance.js saved it
 * (theme.js chooseMode and its like), each with its switch that keeps it
 * on this device alone (DevRow); Customise…, Export and Import… in the
 * menu ⋯ in the column's cell of the title's row, the right end of the row
 * (AP Dropdowns v1.3, Block 11, D27-B), the line under the rows, and the
 * scheme editor while it is open.
 * Beside the window's and the radio's choice their drawing as the page
 * shows it, drawn again by the icons' signal when the choice changes.
 */

import { useRef } from "preact/hooks";
import { ResultLine } from "../shared/badge";
import { Dots } from "../shared/dots";
import { Select } from "../shared/field";
import { FileInput } from "../shared/file";
import { Icon, Sign } from "../shared/icon";
import { MenuItem } from "../shared/menu";
import { ModeSelect } from "../shared/mode";
import { useIcons, useLook } from "../shared/look";
import { Editor } from "./Editor";
import { ColumnGroup } from "../shared/column";
import { DevRow } from "./rows";
import { closeEditor, editor, exportScheme, importScheme, openEditor, said, schemeMessage } from "./scheme";

/** schemeOptions are the scheme's choices: the built-in schemes by their translated names, then the user's own under a group. */
function schemeOptions() {
  const options: ([string, string] | { group: string; options: [string, string][] })[] = Object.keys(BUILTIN_SCHEMES).map((id) => [id, t("appearance.scheme." + id)]);
  if (themeState.custom.length) options.push({ group: t("appearance.customGroup"), options: themeState.custom.map((c) => [CUSTOM_PREFIX + c.name, c.name]) });
  return options;
}

/**
 * Preview is a drawing beside its choice as the page shows it: the
 * window closed, open, and with a warning's and a failure's marks; the
 * radio with them; the second factor's whole and as the header warns of
 * it.
 */
function Preview({ id, kind }: { id: string; kind: "window" | "radio" | "factor" }) {
  useIcons();
  const type = kind === "window" ? iconChoice("window").type : undefined;
  return (
    <span id={id} class="icon-preview" aria-hidden="true">
      {type && <Icon symbol={type} cls="ni" />}
      {kind !== "radio" && <Sign kind={kind} state="" />}
      <Sign kind={kind} state="warn" />
      {kind !== "factor" && <Sign kind={kind} state="bad" />}
    </span>
  );
}

/**
 * Appearance is the card's Appearance: its rows, the menu ⋯ in the column's
 * cell of its title's row and the line of what it did, and the editor while
 * it is open.
 * ⋯ holds Customise…, which opens and closes the editor (while it is open
 * the item reads "Close the editor" and carries aria-current, a menu item
 * having no aria-expanded), Export and Import…, whose file input stays in
 * the page beside ⋯, outside the menu's list, which is not shown while the
 * menu is closed; the item's click opens the file choice.
 */
export function Appearance() {
  useLook();
  const s = state.settings;
  const open = editor.open;
  const file = useRef<HTMLInputElement>(null);
  return (
    <>
      <ColumnGroup cls="dev-group" title={t("appearance.title")} cell={
        <>
          <Dots cls="scheme-menu" label={t("appearance.menuLabel")}>
            <MenuItem id="scheme-customise" label={t(open ? "appearance.closeEditor" : "appearance.customise")} current={open}
              onClick={() => (open ? closeEditor() : openEditor())} />
            <MenuItem id="scheme-export" label={t("appearance.export")} onClick={exportScheme} />
            <MenuItem id="scheme-import" label={t("appearance.import")} onClick={() => file.current?.click()} />
          </Dots>
          <FileInput input={file} inputId="scheme-file" inputLabel={t("appearance.importFile")} accept="application/json,.json" onFile={importScheme} />
        </>
      } />
      <DevRow setting="theme">
        <ModeSelect id="theme-select" label={t("appearance.mode")} help="theme" />
      </DevRow>
      <DevRow setting="scheme">
        <Select label={t("appearance.scheme")} id="scheme-select" wide help="scheme" value={s.scheme} options={schemeOptions()} onChange={(v) => {
          closeEditor();
          schemeMessage("");
          chooseScheme(v);
        }} />
      </DevRow>
      <DevRow setting="blink">
        <Select label={t("appearance.blink")} id="blink-select" help="blink" value={s.blink} onChange={chooseBlink}
          options={[["system", t("appearance.blinkSystem")], ["on", t("appearance.blinkOn")], ["first", t("appearance.blinkFirst")], ["off", t("appearance.blinkOff")]]} />
      </DevRow>
      <DevRow setting="iconWindow">
        <Select label={t("appearance.iconWindow")} id="icon-window-select" help="iconWindow" value={s.iconWindow} onChange={(v) => chooseIcon("iconWindow", v)}
          options={[["sash", t("appearance.iconWindowSash")], ["paned", t("appearance.iconWindowPaned")]]} before={<Preview id="icon-window-preview" kind="window" />} />
      </DevRow>
      <DevRow setting="iconRadio">
        <Select label={t("appearance.iconRadio")} id="icon-radio-select" help="iconRadio" value={s.iconRadio} onChange={(v) => chooseIcon("iconRadio", v)}
          options={[["wifi", t("appearance.iconRadioWifi")], ["tower", t("appearance.iconRadioTower")]]} before={<Preview id="icon-radio-preview" kind="radio" />} />
      </DevRow>
      <DevRow setting="iconFactor" last>
        <Select label={t("appearance.iconFactor")} id="icon-factor-select" help="iconFactor" value={s.iconFactor} onChange={(v) => chooseIcon("iconFactor", v)}
          options={[["keys", t("appearance.iconFactorKeys")], ["shield", t("appearance.iconFactorShield")], ["phone", t("appearance.iconFactorPhone")]]}
          before={<Preview id="icon-factor-preview" kind="factor" />} />
      </DevRow>
      <ResultLine id="scheme-msg" cls="small scheme-msg" role="status" res={said.scheme} />
      <div id="scheme-editor" class={"panel scheme-editor" + (open ? "" : " hidden")} role="region" aria-labelledby="scheme-editor-title">
        {open && <Editor />}
      </div>
    </>
  );
}
