// Запросы к API по типам, сгенерированным из контракта (schema.d.ts).
import type { components } from "./schema";

type Schemas = components["schemas"];

export type EventType = Schemas["EventType"];
export type Owner = Schemas["Owner"];
export type Slot = Schemas["Slot"];

async function get<T>(path: string): Promise<T> {
  const response = await fetch(path);
  if (!response.ok) throw new Error(`GET ${path}: ${response.status}`);
  return (await response.json()) as T;
}

export function listEventTypes(): Promise<EventType[]> {
  return get("/api/event-types");
}

export function getOwner(): Promise<Owner> {
  return get("/api/owner");
}

// getEventType возвращает null, если типа встречи с таким id нет.
export async function getEventType(id: string): Promise<EventType | null> {
  const response = await fetch(`/api/event-types/${encodeURIComponent(id)}`);
  if (response.status === 404) return null;
  if (!response.ok) throw new Error(`GET /api/event-types/${id}: ${response.status}`);
  return (await response.json()) as EventType;
}

export function listSlots(id: string): Promise<Slot[]> {
  return get(`/api/event-types/${encodeURIComponent(id)}/slots`);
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
