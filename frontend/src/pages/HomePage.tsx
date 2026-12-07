import { Anchor, Button, Container, Stack, Text, Title } from "@mantine/core";
import { Link } from "react-router";

export function HomePage() {
  return (
    <Container size="sm" py="xl">
      <Stack align="flex-start">
        <Title order={1}>Календарь звонков</Title>
        <Text>Выберите свободное время и запишитесь на встречу — без регистрации.</Text>
        <Button component={Link} to="/book">
          Записаться
        </Button>
        <Anchor component={Link} to="/admin/event-types" size="sm">
          Админка
        </Anchor>
      </Stack>
    </Container>
  );
}
