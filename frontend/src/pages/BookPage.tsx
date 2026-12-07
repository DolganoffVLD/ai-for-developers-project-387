import { Anchor, Container, List, Loader, Stack, Text, Title } from "@mantine/core";
import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router";

import { listEventTypes } from "../api/client";

// Список типов встреч для гостя: с него начинается запись.
export function BookPage() {
  const eventTypes = useQuery({ queryKey: ["event-types"], queryFn: listEventTypes });

  if (eventTypes.isPending) return <Loader m="xl" />;
  if (eventTypes.isError) throw eventTypes.error;

  return (
    <Container size="sm" py="xl">
      <Stack align="flex-start">
        <Title order={1}>Запись на встречу</Title>
        <Text>Выберите тип встречи.</Text>
        <List listStyleType="none" spacing="md">
          {eventTypes.data.map((eventType) => (
            <List.Item key={eventType.id}>
              <Anchor component={Link} to={`/book/${eventType.id}`} fw={500}>
                {eventType.title}
              </Anchor>
              {eventType.description && <Text size="sm">{eventType.description}</Text>}
              <Text size="sm" c="dimmed">
                {eventType.durationMinutes} минут
              </Text>
            </List.Item>
          ))}
        </List>
        <Anchor component={Link} to="/">
          На главную
        </Anchor>
      </Stack>
    </Container>
  );
}
