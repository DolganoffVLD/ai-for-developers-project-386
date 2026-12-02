// Запросы к API по типам, сгенерированным из контракта (schema.d.ts).
import type { components } from "./schema";

type Schemas = components["schemas"];

export type Owner = Schemas["Owner"];
export type RegisterRequest = Schemas["RegisterRequest"];
export type LoginRequest = Schemas["LoginRequest"];

// Сообщения об ошибках по полям формы; form — ошибка, не относящаяся к полю.
export type FieldErrors = Partial<Record<keyof RegisterRequest | "form", string>>;

export type RegisterResult = { ok: true; owner: Owner } | { ok: false; errors: FieldErrors };

export async function register(body: RegisterRequest): Promise<RegisterResult> {
  const response = await fetch("/api/register", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  if (response.status === 201) {
    return { ok: true, owner: (await response.json()) as Owner };
  }
  if (response.status === 409) {
    const conflict = (await response.json()) as Schemas["ConflictError"];
    return { ok: false, errors: { [conflict.field]: conflict.message } };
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
  throw new Error(`POST /api/register: ${response.status}`);
}

export type LoginResult = { ok: true; owner: Owner } | { ok: false; message: string };

export async function login(body: LoginRequest): Promise<LoginResult> {
  const response = await fetch("/api/login", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  if (response.status === 200) {
    return { ok: true, owner: (await response.json()) as Owner };
  }
  if (response.status === 401) {
    const { message } = (await response.json()) as Schemas["UnauthorizedError"];
    return { ok: false, message };
  }
  throw new Error(`POST /api/login: ${response.status}`);
}

export async function logout(): Promise<void> {
  const response = await fetch("/api/logout", { method: "POST" });
  if (!response.ok) throw new Error(`POST /api/logout: ${response.status}`);
}

// getMe возвращает владельца текущей сессии или null, если владелец не вошёл.
export async function getMe(): Promise<Owner | null> {
  const response = await fetch("/api/me");
  if (response.status === 401) return null;
  if (!response.ok) throw new Error(`GET /api/me: ${response.status}`);
  return (await response.json()) as Owner;
}
