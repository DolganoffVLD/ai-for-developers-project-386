// Запросы к API по типам, сгенерированным из контракта (schema.d.ts).
import type { components } from "./schema";

type Schemas = components["schemas"];

export type EventType = Schemas["EventType"];

export async function listEventTypes(): Promise<EventType[]> {
  const response = await fetch("/api/event-types");
  if (!response.ok) throw new Error(`GET /api/event-types: ${response.status}`);
  return (await response.json()) as EventType[];
}

// Сообщения об ошибках по полям формы; form — ошибка, не относящаяся к полю.
export type FieldErrors = Partial<Record<keyof EventType | "form", string>>;

export type CreateEventTypeResult =
  | { ok: true; eventType: EventType }
  | { ok: false; errors: FieldErrors };

export async function createEventType(body: EventType): Promise<CreateEventTypeResult> {
  const response = await fetch("/api/event-types", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  if (response.status === 201) {
    return { ok: true, eventType: (await response.json()) as EventType };
  }
  if (response.status === 409) {
    const conflict = (await response.json()) as Schemas["ConflictError"];
    return { ok: false, errors: { [conflict.field ?? "form"]: conflict.message } };
  }
  if (response.status === 422) {
    const { errors } = (await response.json()) as Schemas["ValidationError"];
    return {
      ok: false,
      errors: Object.fromEntries(
        errors.map((e) => [e.field === "" ? "form" : e.field, e.message]),
      ) as FieldErrors,
    };
  }
  throw new Error(`POST /api/event-types: ${response.status}`);
}
