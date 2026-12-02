import {
  Anchor,
  Button,
  Container,
  PasswordInput,
  Stack,
  Text,
  TextInput,
  Title,
} from "@mantine/core";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useState } from "react";
import { Link, useNavigate } from "react-router";

import { login } from "../api/client";

export function LoginPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [form, setForm] = useState({ login: "", password: "" });
  const [error, setError] = useState<string | null>(null);

  const mutation = useMutation({
    mutationFn: login,
    onSuccess: async (result) => {
      if (!result.ok) {
        setError(result.message);
        return;
      }
      queryClient.setQueryData(["me"], result.owner);
      await navigate("/me");
    },
  });

  function field(name: keyof typeof form) {
    return {
      value: form[name],
      onChange: (event: { currentTarget: HTMLInputElement }) => {
        const { value } = event.currentTarget;
        setForm((f) => ({ ...f, [name]: value }));
      },
    };
  }

  function onSubmit(event: FormEvent) {
    event.preventDefault();
    setError(null);
    mutation.mutate(form);
  }

  const formError = error ?? (mutation.isError ? "Не удалось войти, попробуйте ещё раз" : null);

  return (
    <Container size="xs" py="xl">
      <form onSubmit={onSubmit}>
        <Stack>
          <Title order={1}>Вход</Title>
          {/* Пустые поля останавливает сам браузер (required), звёздочка не нужна: обязательны оба. */}
          <TextInput
            label="Логин или почта"
            autoComplete="username"
            required
            withAsterisk={false}
            {...field("login")}
          />
          <PasswordInput
            label="Пароль"
            autoComplete="current-password"
            required
            withAsterisk={false}
            {...field("password")}
          />
          {formError && (
            <Text c="red" size="sm">
              {formError}
            </Text>
          )}
          <Button type="submit" loading={mutation.isPending}>
            Войти
          </Button>
          <Text size="sm">
            Нет аккаунта?{" "}
            <Anchor component={Link} to="/register">
              Зарегистрироваться
            </Anchor>
          </Text>
        </Stack>
      </form>
    </Container>
  );
}
