// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/slide.tsx
 *
 * A choice of two to five short options as a sliding switch (AP HomePage
 * v1.0, Block 3): a group of radio buttons drawn as a pill, a filled part
 * behind the chosen one that glides to the next. The filled part is a
 * second copy of the labels in the accent's colours, clipped to the chosen
 * option, so that every point of a label is either drawn in the plain
 * colours or in the filled ones, at every moment of the glide. Its place is
 * measured (one ResizeObserver: the width, the language, the font, the
 * text size); until then, and where measuring gives nothing (a hidden
 * panel, no ResizeObserver), the chosen label is filled itself. Options
 * that do not fit in one row wrap into more rows, a label too long for a
 * row onto more lines: none is cut.
 */

import { useLayoutEffect, useRef } from "preact/hooks";
import { Field } from "./field";

/**
 * SlideChoice is a field's row whose control is the switch: id is the
 * group's, whose name is label; help and wide are Field's; value is the
 * option chosen and onChange is told of another; options are two to five
 * [value, label].
 */
export function SlideChoice({ id, label, help, wide, value, options, onChange }: {
  id: string;
  label: string;
  help?: string;
  wide?: boolean;
  value: string;
  options: [value: string, label: string][];
  onChange: (v: string) => void;
}) {
  const group = useRef<HTMLDivElement>(null);
  const fill = useRef<HTMLSpanElement>(null);
  /** Where the filled part was put last, and for which value. */
  const drawn = useRef({ at: "", value });
  const chosen = useRef(value);
  chosen.current = value;

  const place = useRef(() => {
    const el = group.current;
    const on = el?.querySelector<HTMLElement>(":scope > .slide-opt.on");
    if (!el || !fill.current) return;
    if (typeof ResizeObserver === "undefined" || !on?.offsetWidth) {
      el.classList.remove("measured", "glide");
      drawn.current.at = "";
      return;
    }
    // to the fraction of a pixel, in the group's own pixels, whatever an ancestor scales or zooms it by
    const outer = el.getBoundingClientRect(), own = on.getBoundingClientRect();
    const scale = outer.width / parseFloat(getComputedStyle(el).width) || 1;
    const inset = (px: number, border: number) => `${Math.round((px / scale - border) * 100) / 100}px`;
    const at = `inset(${inset(own.top - outer.top, el.clientTop)} ${inset(outer.right - own.right, el.clientLeft)} ${inset(outer.bottom - own.bottom, el.clientTop)} ${inset(own.left - outer.left, el.clientLeft)} round 16px)`;
    if (at !== drawn.current.at) {
      // it glides to another choice alone: a new place for the same one (the width, the words) is taken at once
      el.classList.toggle("glide", !!drawn.current.at && drawn.current.value !== chosen.current);
      fill.current.style.clipPath = at;
      el.classList.add("measured");
    }
    drawn.current = { at, value: chosen.current };
  }).current;

  // after every drawing: the choice and the language change what is measured
  useLayoutEffect(place);
  // and as the sizes change with nothing drawn: the width, a font, the text size, a panel shown
  const values = options.map(([v]) => v).join(" ");
  // biome-ignore lint/correctness/useExhaustiveDependencies: values stands for the labels observed, which are made anew with it.
  useLayoutEffect(() => {
    const el = group.current;
    if (!el || typeof ResizeObserver === "undefined") return;
    const sizes = new ResizeObserver(place);
    sizes.observe(el);
    for (const option of el.querySelectorAll(":scope > .slide-opt")) sizes.observe(option);
    return () => sizes.disconnect();
  }, [values]);

  return (
    <Field label={label} id={id} help={help} wide={wide} group>
      <div class="slide-line">
        <div ref={group} id={id} class="slide-choice" role="radiogroup" aria-labelledby={id + "-label"}>
          {options.map(([v, text]) => (
            <label key={v} class={v === value ? "slide-opt on" : "slide-opt"}>
              <input type="radio" name={id} value={v} checked={v === value} onChange={() => onChange(v)} />
              <span>{text}</span>
            </label>
          ))}
          <span ref={fill} class="slide-fill" aria-hidden="true">
            {options.map(([v, text]) => <span key={v} class="slide-cell" data-text={text} />)}
          </span>
        </div>
      </div>
    </Field>
  );
}
