import { Anchor, Button, Container, Group, Stack, Text, Title } from "@mantine/core";
import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router";

import { getMe } from "../api/client";

export function HomePage() {
  return (
    <Container size="sm" py="xl">
      <Stack align="flex-start">
        <Group justify="space-between" w="100%">
          <Title order={1}>Календарь звонков</Title>
          <OwnerNav />
        </Group>
        <Text>Выберите свободное время и запишитесь на встречу — без регистрации.</Text>
        <Button component={Link} to="/book">
          Записаться
        </Button>
      </Stack>
    </Container>
  );
}

// Ссылки владельца в шапке: вошедшему — его имя, остальным — вход и регистрация.
function OwnerNav() {
  const me = useQuery({ queryKey: ["me"], queryFn: getMe });

  // Пока «кто я» не ответил или ответил ошибкой, шапка без ссылок: главная нужна и гостю.
  if (me.data === undefined) return null;

  return (
    <Group component="nav">
      {me.data ? (
        <Anchor component={Link} to="/me">
          {me.data.name}
        </Anchor>
      ) : (
        <>
          <Anchor component={Link} to="/login">
            Войти
          </Anchor>
          <Anchor component={Link} to="/register">
            Зарегистрироваться
          </Anchor>
        </>
      )}
    </Group>
  );
}
