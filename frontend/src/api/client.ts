// Запросы к API через SDK, сгенерированный из контракта (каталог gen).
import * as sdk from "./gen";
import type {
  Booking,
  ConflictError,
  CreateBookingRequest,
  EventType,
  NotFoundError,
  Owner,
  Slot,
  ValidationError,
} from "./gen";
import type { RequestResult } from "./gen/client";

export type { Booking, CreateBookingRequest, EventType, Owner, Slot };

// Ответ функции SDK без throwOnError — тип из сгенерированного клиента: тело
// успеха или ошибки и сам ответ сервера со статусом; T — тело успеха. data
// уточнён отдельно: сгенерированный тип ждёт карту «статус → тело», а не само
// тело; какое из data и error заполнено, разбор решает по статусу ответа.
type SdkResult<T = unknown> = Awaited<RequestResult<unknown, unknown, false>> & { data?: T };

// unexpected — исключение для ответа, которого клиент не ждёт: сетевая ошибка
// или статус, не объявленный в контракте.
function unexpected({ error, request, response }: SdkResult): Error {
  if (!response) return error instanceof Error ? error : new Error(String(error));
  return new Error(`${request?.method} ${request?.url}: ${response.status}`);
}

// dataOf возвращает тело ответа 200, а на любой другой ответ бросает исключение.
function dataOf<T>(result: SdkResult<T>): T {
  if (result.response?.status === 200 && result.data !== undefined) return result.data;
  throw unexpected(result);
}

export async function listEventTypes(): Promise<EventType[]> {
  return dataOf(await sdk.listEventTypes());
}

export async function getOwner(): Promise<Owner> {
  return dataOf(await sdk.getOwner());
}

// getEventType возвращает null, если типа встречи с таким id нет.
export async function getEventType(id: string): Promise<EventType | null> {
  const result = await sdk.getEventType({ path: { id } });
  if (result.response?.status === 404) return null;
  return dataOf(result);
}

export async function listSlots(id: string): Promise<Slot[]> {
  return dataOf(await sdk.listSlots({ path: { id } }));
}

// Сообщения об ошибках по полям формы; form — ошибка, не относящаяся к полю.
export type EventTypeErrors = Partial<Record<keyof EventType | "form", string>>;
export type BookingErrors = Partial<Record<keyof CreateBookingRequest | "form", string>>;

type Result<T, E> = { ok: true; value: T } | { ok: false; errors: E };

// resultOf разбирает ответ на отправку формы: 201 — успех, 404, 409 и 422 —
// ошибки по полям.
function resultOf<T, E>(result: SdkResult<T>): Result<T, E> {
  const { data, error, response } = result;
  switch (response?.status) {
    case 201:
      if (data !== undefined) return { ok: true, value: data };
      break;
    case 404: {
      const { message } = error as NotFoundError;
      return { ok: false, errors: { form: message } as E };
    }
    case 409: {
      const { field, message } = error as ConflictError;
      return { ok: false, errors: { [field ?? "form"]: message } as E };
    }
    case 422: {
      const { errors } = error as ValidationError;
      return {
        ok: false,
        errors: Object.fromEntries(
          errors.map((e) => [e.field === "" ? "form" : e.field, e.message]),
        ) as E,
      };
    }
  }
  throw unexpected(result);
}

export async function createEventType(
  body: EventType,
): Promise<Result<EventType, EventTypeErrors>> {
  return resultOf(await sdk.createEventType({ body }));
}

export async function listUpcomingBookings(): Promise<Booking[]> {
  return dataOf(await sdk.listUpcomingBookings());
}

export async function createBooking(
  body: CreateBookingRequest,
): Promise<Result<Booking, BookingErrors>> {
  return resultOf(await sdk.createBooking({ body }));
}
