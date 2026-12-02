import { Button, Container, Loader, Stack, Text, Title } from "@mantine/core";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Navigate } from "react-router";

import { getMe, logout } from "../api/client";

// Временная страница вошедшего владельца — до кабинета с типами встреч.
export function MePage() {
  const queryClient = useQueryClient();
  const me = useQuery({ queryKey: ["me"], queryFn: getMe });
  // После выхода «кто я» пуст, и страница сама уводит на /login.
  const signOut = useMutation({
    mutationFn: logout,
    onSuccess: () => queryClient.setQueryData(["me"], null),
  });

  if (me.isPending) return <Loader m="xl" />;
  if (me.isError) throw me.error;
  if (!me.data) return <Navigate to="/login" replace />;

  return (
    <Container size="sm" py="xl">
      <Stack align="flex-start">
        <Title order={1}>Кабинет</Title>
        <Text>
          Вы вошли как {me.data.name} (@{me.data.username})
        </Text>
        <Button variant="default" loading={signOut.isPending} onClick={() => signOut.mutate()}>
          Выйти
        </Button>
        {signOut.isError && (
          <Text c="red" size="sm">
            Не удалось выйти, попробуйте ещё раз
          </Text>
        )}
      </Stack>
    </Container>
  );
}
