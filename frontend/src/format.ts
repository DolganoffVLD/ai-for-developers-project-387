// Форматирование моментов API (RFC 3339) в поясе владельца.

// dateIn — дата момента iso в поясе timeZone, «ГГГГ-ММ-ДД» (формат дат DatePicker).
export function dateIn(timeZone: string, iso: string) {
  return new Intl.DateTimeFormat("en-CA", { timeZone }).format(new Date(iso));
}

// timeIn — время момента iso в поясе timeZone, «ЧЧ:ММ».
export function timeIn(timeZone: string, iso: string) {
  return new Intl.DateTimeFormat("ru-RU", { timeZone, hour: "2-digit", minute: "2-digit" }).format(
    new Date(iso),
  );
}

// longDateIn — дата момента iso в поясе timeZone словами: «вторник, 8 декабря 2026 г.».
export function longDateIn(timeZone: string, iso: string) {
  return new Intl.DateTimeFormat("ru-RU", {
    timeZone,
    weekday: "long",
    day: "numeric",
    month: "long",
    year: "numeric",
  }).format(new Date(iso));
}

// Подпись пояса владельца (Owner.timeZone — Europe/Moscow, без перехода на летнее время).
export const ZONE_CAPTION = "по Москве (UTC+3)";

// timeRangeIn — начало и конец в поясе timeZone с подписью пояса: «09:00–10:00 по Москве (UTC+3)».
export function timeRangeIn(timeZone: string, start: string, end: string) {
  return `${timeIn(timeZone, start)}–${timeIn(timeZone, end)} ${ZONE_CAPTION}`;
}
