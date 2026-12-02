import { Container, Loader, Stack, Text, Title } from "@mantine/core";
import { useQuery } from "@tanstack/react-query";
import { Navigate } from "react-router";

import { getMe } from "../api/client";

// Временная страница вошедшего владельца — до кабинета с типами встреч.
export function MePage() {
  const me = useQuery({ queryKey: ["me"], queryFn: getMe });

  if (me.isPending) return <Loader m="xl" />;
  if (me.isError) throw me.error;
  // Страницы входа ещё нет — без сессии отправляем на регистрацию.
  if (!me.data) return <Navigate to="/register" replace />;

  return (
    <Container size="sm" py="xl">
      <Stack align="flex-start">
        <Title order={1}>Кабинет</Title>
        <Text>
          Вы вошли как {me.data.name} (@{me.data.username})
        </Text>
      </Stack>
    </Container>
  );
}
