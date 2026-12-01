import { Badge, Container, Group, Stack, Text, Title } from "@mantine/core";

import { $api } from "../api/client";

export function HomePage() {
  const health = $api.useQuery("get", "/api/health");

  return (
    <Container size="sm" py="xl">
      <Stack>
        <Title order={1}>Календарь звонков</Title>
        <Text>Запись на встречи по публичной ссылке.</Text>
        <Group>
          {health.isPending && <Badge color="gray">API: проверка…</Badge>}
          {health.isError && <Badge color="red">API недоступен</Badge>}
          {health.data && <Badge color="green">API: {health.data.status}</Badge>}
        </Group>
      </Stack>
    </Container>
  );
}
