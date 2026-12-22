import { afterEach, describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { EyeDropperButton } from "./EyeDropperButton";

afterEach(() => {
  delete window.EyeDropper;
});

describe("EyeDropperButton", () => {
  it("renders nothing when the browser has no EyeDropper API (jsdom default)", () => {
    render(<EyeDropperButton onPick={vi.fn()} />);
    expect(screen.queryByRole("button")).not.toBeInTheDocument();
  });

  it("calls onPick with the uppercased sampled hex when a color is picked", async () => {
    window.EyeDropper = vi.fn().mockImplementation(function () {
      return { open: () => Promise.resolve({ sRGBHex: "#aabbcc" }) };
    });
    const onPick = vi.fn();
    const user = userEvent.setup();
    render(<EyeDropperButton onPick={onPick} />);

    await user.click(screen.getByRole("button", { name: /elegir color de la pantalla/i }));

    expect(onPick).toHaveBeenCalledWith("#AABBCC");
  });

  it("silently ignores cancellation (AbortError) without calling onPick", async () => {
    window.EyeDropper = vi.fn().mockImplementation(function () {
      return { open: () => Promise.reject(new DOMException("aborted", "AbortError")) };
    });
    const onPick = vi.fn();
    const user = userEvent.setup();
    render(<EyeDropperButton onPick={onPick} />);

    await user.click(screen.getByRole("button", { name: /elegir color de la pantalla/i }));

    expect(onPick).not.toHaveBeenCalled();
  });
});
