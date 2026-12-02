import { Anchor, Container, Stack, Text, Title } from "@mantine/core";
import { Link } from "react-router";

// Заглушка до этапа бронирования: тогда здесь появится выбор слота.
export function BookPage() {
  return (
    <Container size="sm" py="xl">
      <Stack align="flex-start">
        <Title order={1}>Запись на встречу</Title>
        <Text>Запись скоро будет доступна</Text>
        <Anchor component={Link} to="/">
          На главную
        </Anchor>
      </Stack>
    </Container>
  );
}
