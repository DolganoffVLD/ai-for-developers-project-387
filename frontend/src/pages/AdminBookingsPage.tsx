import { Anchor, Container, Group, List, Loader, Stack, Text, Title } from "@mantine/core";
import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router";

import { getOwner, listUpcomingBookings } from "../api/client";
import { longDateIn, timeRangeIn } from "../format";

// Админка: предстоящие встречи всех типов от ближайшей; порядок задаёт сервер.
export function AdminBookingsPage() {
  const owner = useQuery({ queryKey: ["owner"], queryFn: getOwner });
  const bookings = useQuery({ queryKey: ["bookings", "upcoming"], queryFn: listUpcomingBookings });

  if (owner.isError) throw owner.error;
  if (bookings.isError) throw bookings.error;
  if (!owner.data || !bookings.data) return <Loader m="xl" />;

  const { timeZone } = owner.data;

  return (
    <Container size="sm" py="xl">
      <Stack>
        <Group component="nav">
          <Anchor component={Link} to="/">
            На главную
          </Anchor>
          <Anchor component={Link} to="/admin/event-types">
            Типы встреч
          </Anchor>
        </Group>
        <Title order={1}>Предстоящие встречи</Title>
        {bookings.data.length === 0 ? (
          <Text c="dimmed">Предстоящих встреч нет</Text>
        ) : (
          <List listStyleType="none" spacing="md">
            {bookings.data.map((booking) => (
              <List.Item key={booking.id}>
                <Text fw={500}>{longDateIn(timeZone, booking.start)}</Text>
                <Text>{timeRangeIn(timeZone, booking.start, booking.end)}</Text>
                <Text size="sm">
                  {booking.eventType.title}, {booking.eventType.durationMinutes} минут
                </Text>
                <Text size="sm" c="dimmed">
                  {booking.guestName}, {booking.guestEmail}
                </Text>
                {booking.guestComment && (
                  <div>
                    <Text size="sm" c="dimmed">
                      Комментарий гостя
                    </Text>
                    {/* Обычный текст: разметка не интерпретируется; переводы строк
                        сохраняются, длинные строки переносятся. */}
                    <Text size="sm" style={{ whiteSpace: "pre-wrap", overflowWrap: "break-word" }}>
                      {booking.guestComment}
                    </Text>
                  </div>
                )}
              </List.Item>
            ))}
          </List>
        )}
      </Stack>
    </Container>
  );
}
