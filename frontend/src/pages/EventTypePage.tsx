import {
  Alert,
  Anchor,
  Button,
  Container,
  List,
  Loader,
  Stack,
  Text,
  TextInput,
  Textarea,
  Title,
} from "@mantine/core";
import { DatePicker } from "@mantine/dates";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
// Импорт регистрирует русскую локаль dayjs для календаря.
import ru from "dayjs/locale/ru";
import { type FormEvent, useId, useState } from "react";
import { Link, useParams } from "react-router";

import {
  type Booking,
  type BookingErrors,
  type CreateBookingRequest,
  createBooking,
  getEventType,
  getOwner,
  listSlots,
  type Slot,
} from "../api/client";
import { useFormFields } from "../form";
import { dateIn, longDateIn, timeIn, timeRangeIn, ZONE_CAPTION } from "../format";

// Страница записи на тип встречи: календарь окна записи, свободное время выбранного дня,
// форма гостя и экран успеха.
export function EventTypePage() {
  const id = useParams().id ?? "";
  const slotsTitleId = useId();
  const queryClient = useQueryClient();
  const owner = useQuery({ queryKey: ["owner"], queryFn: getOwner });
  const eventType = useQuery({ queryKey: ["event-types", id], queryFn: () => getEventType(id) });
  const slotsKey = ["event-types", id, "slots"];
  const slots = useQuery({
    queryKey: slotsKey,
    queryFn: () => listSlots(id),
    enabled: !!eventType.data,
  });
  const [date, setDate] = useState<string | null>(null);
  const [slot, setSlot] = useState<Slot | null>(null);
  const {
    values: guest,
    errors,
    setErrors,
    field: guestField,
  } = useFormFields<{ guestName: string; guestEmail: string; guestComment: string }, BookingErrors>(
    {
      guestName: "",
      guestEmail: "",
      guestComment: "",
    },
  );
  const [booking, setBooking] = useState<Booking | null>(null);

  const mutation = useMutation({
    mutationFn: createBooking,
    onSuccess: (result) => {
      if (result.ok) {
        setBooking(result.value);
        void queryClient.invalidateQueries({ queryKey: slotsKey });
        return;
      }
      setErrors(result.errors);
      // Время заняли или оно перестало быть доступным: показываем свежие слоты, данные гостя остаются.
      if (result.errors.form || result.errors.start) {
        setSlot(null);
        void queryClient.invalidateQueries({ queryKey: slotsKey });
      }
    },
  });

  if (eventType.isError) throw eventType.error;
  if (owner.isError) throw owner.error;
  if (slots.isError) throw slots.error;
  if (eventType.data === null) {
    return (
      <Container size="sm" py="xl">
        <Stack align="flex-start">
          <Title order={1}>Тип встречи не найден</Title>
          <Anchor component={Link} to="/book">
            К списку типов встреч
          </Anchor>
        </Stack>
      </Container>
    );
  }
  if (!eventType.data || !owner.data || !slots.data) return <Loader m="xl" />;

  const { timeZone } = owner.data;
  const backLink = (
    <Anchor component={Link} to="/book">
      К списку типов встреч
    </Anchor>
  );

  if (booking) {
    return (
      <Container size="sm" py="xl">
        <Stack align="flex-start">
          <Title order={1}>Вы записаны</Title>
          <Text fw={500}>{booking.eventType.title}</Text>
          <Text>{longDateIn(timeZone, booking.start)}</Text>
          <Text>{timeRangeIn(timeZone, booking.start, booking.end)}</Text>
          {backLink}
        </Stack>
      </Container>
    );
  }

  // Сервер отдаёт слоты только из окна записи, поэтому дни со слотами — внутри окна.
  const slotsByDay = new Map<string, Slot[]>();
  for (const s of slots.data) {
    const day = dateIn(timeZone, s.start);
    slotsByDay.set(day, [...(slotsByDay.get(day) ?? []), s]);
  }
  const days = [...slotsByDay.keys()];

  function onSubmit(event: FormEvent) {
    event.preventDefault();
    if (!slot) return;
    const body: CreateBookingRequest = {
      eventTypeId: id,
      start: slot.start,
      guestName: guest.guestName,
      guestEmail: guest.guestEmail,
    };
    // Пустой комментарий не отправляем: сервер считает его отсутствующим.
    if (guest.guestComment !== "") body.guestComment = guest.guestComment;
    mutation.mutate(body);
  }

  const slotError =
    errors.form ??
    errors.start ??
    (mutation.isError ? "Не удалось записаться, попробуйте ещё раз" : null);

  return (
    <Container size="sm" py="xl">
      <Stack align="flex-start">
        <Title order={1}>{eventType.data.title}</Title>
        <Text>Владелец: {owner.data.name}</Text>
        {eventType.data.description && <Text>{eventType.data.description}</Text>}
        <Text c="dimmed">{eventType.data.durationMinutes} минут</Text>
        {slotError && <Alert color="red">{slotError}</Alert>}
        <DatePicker
          locale={ru.name}
          value={date}
          onChange={setDate}
          defaultDate={days[0]}
          minDate={days[0]}
          maxDate={days.at(-1)}
          excludeDate={(day) => !slotsByDay.has(day)}
          ariaLabels={{ previousMonth: "Предыдущий месяц", nextMonth: "Следующий месяц" }}
        />
        {date && (
          <>
            <Title order={2} id={slotsTitleId}>
              Свободное время
            </Title>
            <Text c="dimmed">{ZONE_CAPTION}</Text>
            <List aria-labelledby={slotsTitleId} listStyleType="none" spacing="xs">
              {slotsByDay.get(date)?.map((s) => (
                <List.Item key={s.start}>
                  <Button
                    variant={s.start === slot?.start ? "filled" : "default"}
                    aria-pressed={s.start === slot?.start}
                    onClick={() => {
                      setSlot(s);
                      setErrors({});
                    }}
                  >
                    {timeIn(timeZone, s.start)}–{timeIn(timeZone, s.end)}
                  </Button>
                </List.Item>
              ))}
            </List>
          </>
        )}
        {slot && (
          <form onSubmit={onSubmit} noValidate>
            <Stack>
              <TextInput label="Имя" autoComplete="name" {...guestField("guestName")} />
              <TextInput
                label="Почта"
                type="email"
                autoComplete="email"
                {...guestField("guestEmail")}
              />
              <Textarea
                label="Комментарий для владельца"
                description="Необязательно"
                rows={4}
                {...guestField("guestComment")}
              />
              <Button
                type="submit"
                loading={mutation.isPending}
                style={{ alignSelf: "flex-start" }}
              >
                Записаться
              </Button>
            </Stack>
          </form>
        )}
        {backLink}
      </Stack>
    </Container>
  );
}
