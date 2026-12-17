"use client";

import { useState, type InputHTMLAttributes } from "react";

interface NumericInputProps
  extends Omit<InputHTMLAttributes<HTMLInputElement>, "type" | "value" | "onChange"> {
  value: number;
  onChange: (value: number) => void;
}

/**
 * Controlled numeric input that strips redundant leading zeros while typing
 * (e.g. "01" -> "1") and allows temporarily clearing the field before blur.
 */
export function NumericInput({
  value,
  onChange,
  onFocus,
  onBlur,
  ...rest
}: NumericInputProps) {
  const [text, setText] = useState(() => String(value));
  const [focused, setFocused] = useState(false);

  const parsed = text === "" ? 0 : Number(text);
  const displayValue =
    focused && Number.isFinite(parsed) && parsed === value ? text : String(value);

  return (
    <input
      {...rest}
      type="number"
      value={displayValue}
      onFocus={(e) => {
        setText(String(value));
        setFocused(true);
        onFocus?.(e);
      }}
      onBlur={(e) => {
        setFocused(false);
        setText(String(value));
        onBlur?.(e);
      }}
      onChange={(e) => {
        const raw = e.target.value;
        const normalized = raw.replace(/^0+(?=\d)/, "");
        setText(normalized);

        if (normalized === "") {
          onChange(0);
          return;
        }

        const next = Number(normalized);
        if (Number.isFinite(next)) {
          onChange(next);
        }
      }}
    />
  );
}
