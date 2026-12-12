"use client";

import { useCallback, useRef, useState } from "react";
import type { Locale } from "../../generated/graphql.ts";
import { MediaChoices } from "./media-choices.tsx";
import { MediaReference } from "./media-reference.tsx";
import "./media-picker.css";

type Props = Readonly<{
  label: string;
  locale: Locale;
  value: string | null;
  disabled: boolean;
  onChange: (id: string | null) => void;
}>;

function MediaPicker({ label, locale, value, disabled, onChange }: Props) {
  const [open, setOpen] = useState(false);
  const browse = useRef<HTMLButtonElement | null>(null);
  const show = useCallback(() => setOpen(true), []);
  const close = useCallback(() => {
    setOpen(false);
    browse.current?.focus();
  }, []);
  const choose = useCallback(
    (id: string) => {
      if (!disabled && id !== value) {
        onChange(id);
      }
      close();
    },
    [close, disabled, onChange, value],
  );
  const clear = useCallback(() => {
    if (!disabled) {
      onChange(null);
    }
    close();
  }, [close, disabled, onChange]);
  return (
    <section aria-label={label} data-slot="media-picker">
      <fieldset disabled={disabled}>
        <legend>{label}</legend>
        <MediaReference id={value} locale={locale} />
        <button onClick={show} ref={browse} type="button">
          Browse media
        </button>
        {value !== null && (
          <button onClick={clear} type="button">
            Clear media
          </button>
        )}
        {open === true && (
          <MediaChoices key={locale} locale={locale} onCancel={close} onChoose={choose} />
        )}
      </fieldset>
    </section>
  );
}

export { MediaPicker };
