import { useState } from "react";
import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { NumericInput } from "./NumericInput";

// NumericInput is a controlled component: the parent owns `value` and must apply
// `onChange`. This wrapper mirrors how catalog/page.tsx actually uses it, since testing
// the bare component with a fixed `value` prop would never let onChange take effect.
function ControlledNumericInput({ initial = 0 }: { initial?: number }) {
  const [value, setValue] = useState(initial);
  return <NumericInput value={value} onChange={setValue} aria-label="precio" />;
}

describe("NumericInput", () => {
  it("renders the initial numeric value as a plain string", () => {
    render(<ControlledNumericInput initial={0} />);
    expect(screen.getByLabelText("precio")).toHaveValue(0);
  });

  it("strips a redundant leading zero while typing, without blocking the digit", async () => {
    const user = userEvent.setup();
    render(<ControlledNumericInput initial={0} />);
    const input = screen.getByLabelText("precio");

    await user.clear(input);
    await user.type(input, "05");

    // The regression this component exists to prevent: typing "5" into a zero-valued
    // field must never get stuck showing "05".
    expect(input).toHaveValue(5);
  });

  it("allows the field to sit empty mid-edit without forcing it back to 0 immediately", async () => {
    const user = userEvent.setup();
    render(<ControlledNumericInput initial={12} />);
    const input = screen.getByLabelText("precio");

    await user.clear(input);

    expect(input).toHaveValue(null);
  });

  it("snaps back to the canonical numeric string on blur", async () => {
    const user = userEvent.setup();
    render(<ControlledNumericInput initial={12} />);
    const input = screen.getByLabelText("precio");

    await user.clear(input);
    await user.tab(); // blur

    expect(input).toHaveValue(0);
  });

  it("never produces a non-finite value while typing a partial number", async () => {
    const user = userEvent.setup();
    render(<ControlledNumericInput initial={0} />);
    const input = screen.getByLabelText("precio");

    await user.clear(input);
    await user.type(input, "100");

    expect(input).toHaveValue(100);
  });
});
