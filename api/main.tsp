import "@typespec/http";
import "@typespec/json-schema";

using Http;

/** API сервиса записи на встречи: владелец открывает время, гость записывается на свободный слот. */
@service(#{ title: "Календарь звонков" })
@server("/", "Тот же хост, что и SPA")
@route("/api")
namespace CallCalendar;

// Время в API — RFC 3339 в UTC (`2026-12-07T07:00:00Z` — это 10:00 по Москве).
// Показывать его гостю и владельцу нужно в часовом поясе владельца (`Owner.timeZone`).

/** Состояние сервера. */
@example(#{ status: "ok" })
model Health {
  /** Сервер запущен и отвечает. */
  @example("ok")
  status: "ok";
}

/** Проверка, что сервер запущен. */
@tag("health")
@route("/health")
@get
@opExample(#{ returnType: #{ status: "ok" } })
op getHealth(): Health;

// --- Ошибки ---

/** Ошибка в одном поле запроса. */
model FieldError {
  /** Имя поля запроса, например `durationMinutes`. */
  @example("durationMinutes")
  field: string;

  /** Что не так, по-русски — для показа под полем. */
  @example("Длительность: от 15 до 540 минут, кратно 15")
  message: string;
}

/** Запрос не прошёл проверку: список ошибок по полям. */
@error
model ValidationError {
  @statusCode _: 422;

  /** Ошибки по полям. */
  @example(#[
    #{
      field: "durationMinutes",
      message: "Длительность: от 15 до 540 минут, кратно 15",
    }
  ])
  errors: FieldError[];
}

/** Запрос противоречит уже сохранённым данным: занят id типа встречи или время. */
@error
model ConflictError {
  @statusCode _: 409;

  /** Поле, к которому относится конфликт; нет, если конфликт не про одно поле (занятое время). */
  @example("id")
  field?: string;

  /** Сообщение для показа. */
  @example("Тип встречи с таким id уже есть")
  message: string;
}

/** Запрошенного ресурса нет. */
@error
model NotFoundError {
  @statusCode _: 404;

  /** Сообщение для показа. */
  @example("Тип встречи не найден")
  message: string;
}

/** Ответ 201 с созданным ресурсом. */
model Created<T> {
  @statusCode _: 201;
  @body body: T;
}

// --- Владелец ---

/** День недели. */
enum DayOfWeek {
  monday,
  tuesday,
  wednesday,
  thursday,
  friday,
  saturday,
  sunday,
}

/** Время суток `ЧЧ:ММ` в часовом поясе владельца. */
@pattern("^([01][0-9]|2[0-3]):[0-5][0-9]$")
@example("09:00")
scalar TimeOfDay extends string;

/** Владелец календаря: один заранее заданный профиль и его доступность. Меняется только в коде. */
model Owner {
  /** Имя, которое видит гость. */
  @example("Владелец календаря")
  name: string;

  /** Часовой пояс владельца по базе IANA; в нём заданы рабочие часы и показывается время. */
  @example("Europe/Moscow")
  timeZone: string;

  /** Рабочие дни. */
  @example(#[
    DayOfWeek.monday,
    DayOfWeek.tuesday,
    DayOfWeek.wednesday,
    DayOfWeek.thursday,
    DayOfWeek.friday
  ])
  workDays: DayOfWeek[];

  /** Начало рабочего дня, `ЧЧ:ММ`; от него идёт сетка стартов. */
  @example("09:00")
  workDayStart: TimeOfDay;

  /** Конец рабочего дня, `ЧЧ:ММ`; слот должен закончиться не позже. */
  @example("18:00")
  workDayEnd: TimeOfDay;

  /** Шаг стартов слотов в минутах, общий для всех типов встреч. */
  @example(30)
  slotStepMinutes: int32;

  /** Окно записи в календарных днях, начиная с сегодняшнего. */
  @example(14)
  bookingWindowDays: int32;
}

/** Профиль владельца: имя, часовой пояс и правила записи. */
@tag("owner")
@route("/owner")
@get
@opExample(#{
  returnType: #{
    name: "Владелец календаря",
    timeZone: "Europe/Moscow",
    workDays: #[
      DayOfWeek.monday,
      DayOfWeek.tuesday,
      DayOfWeek.wednesday,
      DayOfWeek.thursday,
      DayOfWeek.friday
    ],
    workDayStart: "09:00",
    workDayEnd: "18:00",
    slotStepMinutes: 30,
    bookingWindowDays: 14,
  },
})
op getOwner(): Owner;

// --- Типы встреч ---

/** Id типа встречи: 3–50 символов, латиница в нижнем регистре, цифры и дефис не по краям. */
@pattern("^[a-z0-9][a-z0-9-]{1,48}[a-z0-9]$")
@example("consultation")
scalar EventTypeId extends string;

/** Тип встречи: шаблон с названием, описанием и длительностью. */
model EventType {
  /** Id, который задаёт владелец; уникален и не меняется. Последняя часть адреса страницы записи `/book/<id>`. */
  @example("consultation")
  id: EventTypeId;

  /** Название; пробелы по краям обрезаются. */
  @minLength(1)
  @maxLength(100)
  @example("Консультация")
  title: string;

  /** Описание; необязательно. */
  @maxLength(1000)
  @example("Разберём ваш вопрос за час")
  description?: string;

  /** Длительность в минутах: от 15 до 540, кратно 15. */
  @minValue(15)
  @maxValue(540)
  @JsonSchema.multipleOf(15)
  @example(60)
  durationMinutes: int32;
}

/** Все типы встреч владельца — для гостя и для админки. */
@tag("event-types")
@route("/event-types")
@get
@opExample(#{
  returnType: #[
    #{
      id: "intro",
      title: "Знакомство",
      description: "Короткий звонок, чтобы познакомиться",
      durationMinutes: 15,
    },
    #{
      id: "consultation",
      title: "Консультация",
      description: "Разберём ваш вопрос за час",
      durationMinutes: 60,
    }
  ],
})
op listEventTypes(): EventType[];

/** Создать тип встречи. */
@tag("event-types")
@route("/event-types")
@post
@opExample(#{
  parameters: #{
    body: #{
      id: "consultation",
      title: "Консультация",
      description: "Разберём ваш вопрос за час",
      durationMinutes: 60,
    },
  },
  returnType: #{
    _: 201,
    body: #{
      id: "consultation",
      title: "Консультация",
      description: "Разберём ваш вопрос за час",
      durationMinutes: 60,
    },
  },
})
@opExample(#{
  parameters: #{
    body: #{ id: "consultation", title: "Консультация", durationMinutes: 60 },
  },
  returnType: #{
    _: 409,
    field: "id",
    message: "Тип встречи с таким id уже есть",
  },
})
@opExample(#{
  returnType: #{
    _: 422,
    errors: #[
      #{
        field: "durationMinutes",
        message: "Длительность: от 15 до 540 минут, кратно 15",
      }
    ],
  },
})
op createEventType(
  /** Новый тип встречи. */
  @body body: EventType,
): Created<EventType> | ConflictError | ValidationError;

/** Тип встречи по id. */
@tag("event-types")
@route("/event-types/{id}")
@get
@opExample(#{
  parameters: #{ id: "consultation" },
  returnType: #{
    id: "consultation",
    title: "Консультация",
    description: "Разберём ваш вопрос за час",
    durationMinutes: 60,
  },
})
@opExample(#{
  parameters: #{ id: "missing" },
  returnType: #{ _: 404, message: "Тип встречи не найден" },
})
op getEventType(
  /** Id типа встречи. Любая строка: неизвестный id — 404. */
  @path id: string,
): EventType | NotFoundError;

// --- Слоты ---

/** Свободный слот: полуинтервал `[start, end)`. */
model Slot {
  /** Начало, RFC 3339 в UTC. */
  @example(utcDateTime.fromISO("2026-12-07T06:00:00Z"))
  start: utcDateTime;

  /** Конец: начало плюс длительность типа встречи. */
  @example(utcDateTime.fromISO("2026-12-07T07:00:00Z"))
  end: utcDateTime;
}

/**
 * Свободные слоты типа встречи в окне записи на текущий момент, по возрастанию начала.
 * Старты идут по сетке рабочего дня, начало строго позже текущего момента,
 * слоты не пересекаются с бронированиями любого типа. По дням слоты группирует клиент.
 */
@tag("event-types")
@route("/event-types/{id}/slots")
@get
@opExample(#{
  parameters: #{ id: "consultation" },
  returnType: #[
    #{
      start: utcDateTime.fromISO("2026-12-07T06:00:00Z"),
      end: utcDateTime.fromISO("2026-12-07T07:00:00Z"),
    },
    #{
      start: utcDateTime.fromISO("2026-12-07T08:00:00Z"),
      end: utcDateTime.fromISO("2026-12-07T09:00:00Z"),
    },
    #{
      start: utcDateTime.fromISO("2026-12-07T08:30:00Z"),
      end: utcDateTime.fromISO("2026-12-07T09:30:00Z"),
    }
  ],
})
@opExample(#{
  parameters: #{ id: "missing" },
  returnType: #{ _: 404, message: "Тип встречи не найден" },
})
op listSlots(
  /** Id типа встречи. Любая строка: неизвестный id — 404. */
  @path id: string,
): Slot[] | NotFoundError;

// --- Бронирования ---

/** Данные гостя для записи на слот. */
model CreateBookingRequest {
  /** Id типа встречи. */
  @example("consultation")
  eventTypeId: string;

  /** Начало выбранного слота, RFC 3339; конец сервер вычисляет по длительности типа. */
  @example(utcDateTime.fromISO("2026-12-07T07:00:00Z"))
  start: utcDateTime;

  /** Имя гостя; пробелы по краям обрезаются. */
  @minLength(1)
  @maxLength(100)
  @example("Анна Смирнова")
  guestName: string;

  /** Почта гостя; хранится в нижнем регистре. */
  @format("email")
  @maxLength(254)
  @example("anna@example.com")
  guestEmail: string;

  /**
   * Комментарий для владельца: тема и контекст разговора; необязателен.
   * Пробелы по краям обрезаются; пустая строка — комментария нет, в ответах поле опущено.
   */
  @maxLength(1000)
  @example("Обсудить архитектуру бэкенда, пришлю схему")
  guestComment?: string;
}

/** Бронирование: принятая запись гостя на слот. */
model Booking {
  /** Идентификатор бронирования. */
  @example(1)
  id: int64;

  /** Тип встречи, на который записан гость. */
  @example(#{
    id: "consultation",
    title: "Консультация",
    description: "Разберём ваш вопрос за час",
    durationMinutes: 60,
  })
  eventType: EventType;

  /** Начало, RFC 3339 в UTC. */
  @example(utcDateTime.fromISO("2026-12-07T07:00:00Z"))
  start: utcDateTime;

  /** Конец: начало плюс длительность типа на момент записи. */
  @example(utcDateTime.fromISO("2026-12-07T08:00:00Z"))
  end: utcDateTime;

  /** Имя гостя. */
  @example("Анна Смирнова")
  guestName: string;

  /** Почта гостя в нижнем регистре. */
  @example("anna@example.com")
  guestEmail: string;

  /** Комментарий гостя для владельца; опущен, если гость не оставил его. */
  @maxLength(1000)
  @example("Обсудить архитектуру бэкенда, пришлю схему")
  guestComment?: string;
}

/**
 * Записаться на слот. Подтверждения владельцем нет: бронирование принимается сразу.
 * Проверки по порядку: форма запроса — поля по схеме (422) → тип существует (404) →
 * имя не из одних пробелов (422, поле `guestName`) и старт допустим — на сетке, в рабочий день,
 * внутри рабочих часов и окна, позже текущего момента (422, поле `start`) →
 * время не пересекается с другими бронированиями (409).
 * Необязательный комментарий для владельца обрезается по краям; пустая строка означает
 * «без комментария» и не попадает в ответы.
 */
@tag("bookings")
@route("/bookings")
@post
@opExample(#{
  parameters: #{
    body: #{
      eventTypeId: "consultation",
      start: utcDateTime.fromISO("2026-12-07T07:00:00Z"),
      guestName: "Анна Смирнова",
      guestEmail: "anna@example.com",
      guestComment: "Обсудить архитектуру бэкенда, пришлю схему",
    },
  },
  returnType: #{
    _: 201,
    body: #{
      id: 1,
      eventType: #{
        id: "consultation",
        title: "Консультация",
        description: "Разберём ваш вопрос за час",
        durationMinutes: 60,
      },
      start: utcDateTime.fromISO("2026-12-07T07:00:00Z"),
      end: utcDateTime.fromISO("2026-12-07T08:00:00Z"),
      guestName: "Анна Смирнова",
      guestEmail: "anna@example.com",
      guestComment: "Обсудить архитектуру бэкенда, пришлю схему",
    },
  },
})
@opExample(#{
  parameters: #{
    body: #{
      eventTypeId: "consultation",
      start: utcDateTime.fromISO("2026-12-07T07:30:00Z"),
      guestName: "Пётр Иванов",
      guestEmail: "petr@example.com",
    },
  },
  returnType: #{
    _: 409,
    message: "Это время уже занято. Выберите другой слот",
  },
})
@opExample(#{
  parameters: #{
    body: #{
      eventTypeId: "consultation",
      start: utcDateTime.fromISO("2026-12-05T07:00:00Z"),
      guestName: "Пётр Иванов",
      guestEmail: "petr@example.com",
    },
  },
  returnType: #{
    _: 422,
    errors: #[#{ field: "start", message: "Это время недоступно для записи" }],
  },
})
@opExample(#{
  parameters: #{
    body: #{
      eventTypeId: "missing",
      start: utcDateTime.fromISO("2026-12-07T07:00:00Z"),
      guestName: "Пётр Иванов",
      guestEmail: "petr@example.com",
    },
  },
  returnType: #{ _: 404, message: "Тип встречи не найден" },
})
op createBooking(
  /** Выбранный слот и данные гостя. */
  @body body: CreateBookingRequest,
): Created<Booking> | NotFoundError | ConflictError | ValidationError;

/** Предстоящие встречи для админки: бронирования всех типов, которые ещё не закончились, по возрастанию начала. */
@tag("bookings")
@route("/bookings/upcoming")
@get
@opExample(#{
  returnType: #[
    #{
      id: 1,
      eventType: #{
        id: "consultation",
        title: "Консультация",
        description: "Разберём ваш вопрос за час",
        durationMinutes: 60,
      },
      start: utcDateTime.fromISO("2026-12-07T07:00:00Z"),
      end: utcDateTime.fromISO("2026-12-07T08:00:00Z"),
      guestName: "Анна Смирнова",
      guestEmail: "anna@example.com",
      guestComment: "Обсудить архитектуру бэкенда, пришлю схему",
    },
    #{
      id: 2,
      eventType: #{
        id: "intro",
        title: "Знакомство",
        description: "Короткий звонок, чтобы познакомиться",
        durationMinutes: 15,
      },
      start: utcDateTime.fromISO("2026-12-07T08:00:00Z"),
      end: utcDateTime.fromISO("2026-12-07T08:15:00Z"),
      guestName: "Пётр Иванов",
      guestEmail: "petr@example.com",
    }
  ],
})
op listUpcomingBookings(): Booking[];
