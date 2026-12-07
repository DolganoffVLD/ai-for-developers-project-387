import {
  Anchor,
  Button,
  Container,
  Group,
  List,
  Loader,
  Stack,
  Text,
  Textarea,
  TextInput,
  Title,
} from "@mantine/core";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { FormEvent } from "react";
import { Link } from "react-router";

import {
  createEventType,
  type EventType,
  type EventTypeErrors,
  listEventTypes,
} from "../api/client";
import { useFormFields } from "../form";

const emptyForm = { id: "", title: "", description: "", durationMinutes: "" };

// Админка: типы встреч владельца и форма создания. Поля проверяет сервер.
export function AdminEventTypesPage() {
  const queryClient = useQueryClient();
  const eventTypes = useQuery({ queryKey: ["event-types"], queryFn: listEventTypes });
  const {
    values: form,
    setValues: setForm,
    errors,
    setErrors,
    field,
  } = useFormFields<typeof emptyForm, EventTypeErrors>(emptyForm);

  const mutation = useMutation({
    mutationFn: createEventType,
    onSuccess: (result) => {
      if (!result.ok) {
        setErrors(result.errors);
        return;
      }
      queryClient.setQueryData<EventType[]>(["event-types"], (list = []) => [
        ...list,
        result.value,
      ]);
      setForm(emptyForm);
      setErrors({});
    },
  });

  function onSubmit(event: FormEvent) {
    event.preventDefault();
    mutation.mutate({
      id: form.id,
      title: form.title,
      ...(form.description && { description: form.description }),
      durationMinutes: Number(form.durationMinutes),
    });
  }

  if (eventTypes.isPending) return <Loader m="xl" />;
  if (eventTypes.isError) throw eventTypes.error;

  const formError =
    errors.form ?? (mutation.isError ? "Не удалось создать тип встречи, попробуйте ещё раз" : null);

  return (
    <Container size="sm" py="xl">
      <Stack>
        <Group component="nav">
          <Anchor component={Link} to="/">
            На главную
          </Anchor>
          <Anchor component={Link} to="/admin/bookings">
            Предстоящие встречи
          </Anchor>
        </Group>
        <Title order={1}>Типы встреч</Title>
        <List listStyleType="none" spacing="md">
          {eventTypes.data.map((eventType) => (
            <List.Item key={eventType.id}>
              <Text fw={500}>{eventType.title}</Text>
              {eventType.description && <Text size="sm">{eventType.description}</Text>}
              <Text size="sm" c="dimmed">
                {eventType.durationMinutes} минут
              </Text>
              <Anchor component={Link} to={`/book/${eventType.id}`} size="sm">
                /book/{eventType.id}
              </Anchor>
            </List.Item>
          ))}
        </List>

        <form onSubmit={onSubmit} noValidate>
          <Stack>
            <Title order={2}>Новый тип встречи</Title>
            <TextInput
              label="Id"
              description="Часть адреса страницы записи: 3–50 символов, латиница в нижнем регистре, цифры, дефис не по краям"
              {...field("id")}
            />
            <TextInput label="Название" {...field("title")} />
            <Textarea label="Описание" description="Необязательно" {...field("description")} />
            <TextInput
              label="Длительность, минут"
              description="От 15 до 540, кратно 15"
              inputMode="numeric"
              {...field("durationMinutes")}
            />
            {formError && (
              <Text c="red" size="sm">
                {formError}
              </Text>
            )}
            <Button type="submit" loading={mutation.isPending} style={{ alignSelf: "flex-start" }}>
              Создать
            </Button>
          </Stack>
        </form>
      </Stack>
    </Container>
  );
}
