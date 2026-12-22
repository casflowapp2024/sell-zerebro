import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { InfoStep } from "./InfoStep";
import type { DeliveryZone, PublicStorefront } from "@/types/zerebro";

function buildStore(overrides: Partial<PublicStorefront> = {}): PublicStorefront {
  return {
    organization: {
      id: 1,
      slug: "tienda-test",
      name: "Tienda Test",
      business_category: "restaurant",
      currency: "COP",
      timezone: "America/Bogota",
      is_active: true,
      created_at: "2026-01-01T00:00:00Z",
      updated_at: "2026-01-01T00:00:00Z",
    },
    config: {
      theme_preset: "artisan",
      colors: { primary: "#A98259", accent: "#6B1510", bg: "#FFFFFF", surface: "#FAF7F2", ink: "#2E1A12" },
      typography: { display_font: "Fredoka", body_font: "Figtree" },
      hero: { kicker: "", headline: "", subheadline: "", divider_style: "wave" },
      business_hours: [],
      fulfillment_modes: {
        delivery_enabled: true,
        pickup_enabled: true,
        digital_enabled: false,
        scheduled_enabled: false,
      },
      payment_methods: {
        transfer_enabled: true,
        transfer_require_proof: false,
        transfer_accounts: [],
        cash_enabled: true,
        wompi_enabled: false,
        wompi_surcharge_percent: 0,
      },
      social_links: {},
      layout: { sections: [] },
      is_published: true,
    },
    is_open_now: true,
    ...overrides,
  };
}

const ZONES: DeliveryZone[] = [{ id: 1, name: "Centro", cost: 4000, is_active: true, position: 0, aliases: [] }];

function renderInfoStep(overrides: Partial<React.ComponentProps<typeof InfoStep>> = {}) {
  const onContinue = vi.fn();
  const onBack = vi.fn();
  const props: React.ComponentProps<typeof InfoStep> = {
    slug: "tienda-test",
    store: buildStore(),
    zones: ZONES,
    items: [],
    quote: null,
    quoteError: null,
    couponCodeInput: "",
    setCouponCodeInput: vi.fn(),
    appliedCouponCode: null,
    onApplyCoupon: vi.fn(),
    onRemoveCoupon: vi.fn(),
    customerName: "",
    setCustomerName: vi.fn(),
    customerPhone: "",
    setCustomerPhone: vi.fn(),
    customerEmail: "",
    setCustomerEmail: vi.fn(),
    fulfillmentType: "delivery",
    setFulfillmentType: vi.fn(),
    selectedZoneId: null,
    setSelectedZoneId: vi.fn(),
    deliveryAddress: "",
    setDeliveryAddress: vi.fn(),
    deliveryDetails: "",
    setDeliveryDetails: vi.fn(),
    wantsSchedule: false,
    setWantsSchedule: vi.fn(),
    scheduleDays: [],
    scheduledDayIndex: 0,
    onSelectScheduleDay: vi.fn(),
    scheduledSlotIso: null,
    setScheduledSlotIso: vi.fn(),
    onBack,
    onContinue,
    ...overrides,
  };
  render(<InfoStep {...props} />);
  return { onContinue, onBack };
}

describe("InfoStep validation", () => {
  it("shows Spanish inline errors instead of advancing when required fields are empty", async () => {
    const user = userEvent.setup();
    const { onContinue } = renderInfoStep();

    await user.click(screen.getByRole("button", { name: /continuar al pago/i }));

    expect(screen.getByText("Escribe tu nombre completo.")).toBeInTheDocument();
    expect(screen.getByText("Escribe tu número de celular.")).toBeInTheDocument();
    expect(screen.getByText("Elige tu barrio para calcular el domicilio.")).toBeInTheDocument();
    expect(screen.getByText("Escribe tu dirección de entrega.")).toBeInTheDocument();
    expect(onContinue).not.toHaveBeenCalled();
  });

  it("never renders an English validation message", async () => {
    const user = userEvent.setup();
    renderInfoStep();
    await user.click(screen.getByRole("button", { name: /continuar al pago/i }));

    expect(screen.queryByText(/please fill/i)).not.toBeInTheDocument();
  });

  it("advances to payment once every required field for a delivery order is filled", async () => {
    const user = userEvent.setup();
    const { onContinue } = renderInfoStep({
      customerName: "Camilo Pedraza",
      customerPhone: "3001234567",
      selectedZoneId: 1,
      deliveryAddress: "Calle 10 # 5-20",
    });

    await user.click(screen.getByRole("button", { name: /continuar al pago/i }));

    expect(onContinue).toHaveBeenCalledTimes(1);
  });

  it("does not require a delivery zone or address for pickup", async () => {
    const user = userEvent.setup();
    const { onContinue } = renderInfoStep({
      fulfillmentType: "pickup",
      customerName: "Camilo Pedraza",
      customerPhone: "3001234567",
    });

    await user.click(screen.getByRole("button", { name: /continuar al pago/i }));

    expect(onContinue).toHaveBeenCalledTimes(1);
  });

  it("calls onBack when the back link is clicked", async () => {
    const user = userEvent.setup();
    const { onBack } = renderInfoStep();
    await user.click(screen.getByText("Volver al carrito"));
    expect(onBack).toHaveBeenCalledTimes(1);
  });
});
