export type FulfillmentType = "delivery" | "pickup" | "digital";

export interface CustomerInfoInput {
  customerName: string;
  customerPhone: string;
  customerEmail: string;
  fulfillmentType: FulfillmentType;
  selectedZoneId: number | null;
  deliveryAddress: string;
  wantsSchedule: boolean;
  scheduledSlotIso: string | null;
}

export type CustomerInfoField =
  | "customerName"
  | "customerPhone"
  | "customerEmail"
  | "selectedZoneId"
  | "deliveryAddress"
  | "scheduledSlotIso";

export type FieldErrors = Partial<Record<CustomerInfoField, string>>;

/**
 * Spanish, in-app replacement for the browser's native "required" constraint
 * validation, which renders its popup in the browser/OS language (English for an
 * English-locale browser) regardless of the page's own language. Returns one message
 * per invalid field so the UI can point at exactly what's missing.
 */
export function validateCustomerInfo(input: CustomerInfoInput): FieldErrors {
  const errors: FieldErrors = {};

  if (!input.customerName.trim()) {
    errors.customerName = "Escribe tu nombre completo.";
  }
  if (!input.customerPhone.trim()) {
    errors.customerPhone = "Escribe tu número de celular.";
  }
  if (input.fulfillmentType === "digital" && !input.customerEmail.trim()) {
    errors.customerEmail = "Escribe tu correo electrónico para la entrega digital.";
  }
  if (input.fulfillmentType === "delivery") {
    if (input.selectedZoneId == null) {
      errors.selectedZoneId = "Elige tu barrio para calcular el domicilio.";
    }
    if (!input.deliveryAddress.trim()) {
      errors.deliveryAddress = "Escribe tu dirección de entrega.";
    }
  }
  if (input.wantsSchedule && !input.scheduledSlotIso) {
    errors.scheduledSlotIso = "Elige una hora para tu pedido.";
  }

  return errors;
}
