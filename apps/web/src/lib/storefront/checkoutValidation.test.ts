import { describe, expect, it } from "vitest";
import { validateCustomerInfo, type CustomerInfoInput } from "./checkoutValidation";

function input(overrides: Partial<CustomerInfoInput> = {}): CustomerInfoInput {
  return {
    customerName: "Camilo Pedraza",
    customerPhone: "3001234567",
    customerEmail: "",
    fulfillmentType: "pickup",
    selectedZoneId: null,
    deliveryAddress: "",
    wantsSchedule: false,
    scheduledSlotIso: null,
    ...overrides,
  };
}

describe("validateCustomerInfo", () => {
  it("returns no errors for a complete pickup order", () => {
    expect(validateCustomerInfo(input())).toEqual({});
  });

  it("requires name and phone regardless of fulfillment type", () => {
    const errors = validateCustomerInfo(input({ customerName: "  ", customerPhone: "" }));
    expect(errors.customerName).toMatch(/nombre/);
    expect(errors.customerPhone).toMatch(/celular/);
  });

  it("requires an email only for digital fulfillment", () => {
    expect(validateCustomerInfo(input({ fulfillmentType: "pickup" })).customerEmail).toBeUndefined();
    expect(
      validateCustomerInfo(input({ fulfillmentType: "digital", customerEmail: "" })).customerEmail
    ).toMatch(/correo/);
  });

  it("requires a zone and address only for delivery", () => {
    const errors = validateCustomerInfo(
      input({ fulfillmentType: "delivery", selectedZoneId: null, deliveryAddress: "" })
    );
    expect(errors.selectedZoneId).toMatch(/barrio/);
    expect(errors.deliveryAddress).toMatch(/dirección/);
  });

  it("passes a complete delivery order", () => {
    const errors = validateCustomerInfo(
      input({ fulfillmentType: "delivery", selectedZoneId: 1, deliveryAddress: "Calle 10 # 5-20" })
    );
    expect(errors).toEqual({});
  });

  it("requires a scheduled time only when the customer opted to schedule", () => {
    expect(validateCustomerInfo(input({ wantsSchedule: false })).scheduledSlotIso).toBeUndefined();
    expect(
      validateCustomerInfo(input({ wantsSchedule: true, scheduledSlotIso: null })).scheduledSlotIso
    ).toMatch(/hora/);
    expect(
      validateCustomerInfo(input({ wantsSchedule: true, scheduledSlotIso: "2026-01-01T10:00:00Z" }))
        .scheduledSlotIso
    ).toBeUndefined();
  });
});
