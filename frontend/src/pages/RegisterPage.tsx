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

import { type FieldErrors, register, type RegisterRequest } from "../api/client";

type Form = RegisterRequest & { repeat: string };
type FormErrors = FieldErrors & { repeat?: string };

// Те же правила, что в контракте (api/main.tsp), — чтобы не ждать ответа сервера:
// поле, проверка и сообщение под полем, если проверка не прошла.
const rules: [keyof Form, (form: Form) => boolean, string][] = [
  [
    "name",
    (f) => f.name.trim().length >= 1 && f.name.trim().length <= 100,
    "Имя: от 1 до 100 символов",
  ],
  [
    "email",
    (f) => /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(f.email),
    "Введите почту в формате name@example.com",
  ],
  [
    "username",
    (f) => /^[a-z0-9][a-z0-9-]{1,28}[a-z0-9]$/.test(f.username),
    "Логин: 3–30 символов, латиница в нижнем регистре, цифры и дефис не по краям",
  ],
  // Сервер ограничивает пароль 72 байтами (предел bcrypt).
  [
    "password",
    (f) => f.password.length >= 8 && new TextEncoder().encode(f.password).length <= 72,
    "Пароль: от 8 до 72 символов",
  ],
  ["repeat", (f) => f.repeat === f.password, "Пароли не совпадают"],
];

function validate(form: Form): FormErrors {
  return Object.fromEntries(
    rules.filter(([, valid]) => !valid(form)).map(([field, , message]) => [field, message]),
  );
}

export function RegisterPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [form, setForm] = useState<Form>({
    name: "",
    email: "",
    username: "",
    password: "",
    repeat: "",
  });
  const [errors, setErrors] = useState<FormErrors>({});

  const mutation = useMutation({
    mutationFn: register,
    onSuccess: async (result) => {
      if (!result.ok) {
        setErrors(result.errors);
        return;
      }
      queryClient.setQueryData(["me"], result.owner);
      await navigate("/me");
    },
  });

  function field(name: keyof Form) {
    return {
      value: form[name],
      error: errors[name],
      onChange: (event: { currentTarget: HTMLInputElement }) => {
        const { value } = event.currentTarget;
        setForm((f) => ({ ...f, [name]: value }));
      },
    };
  }

  function onSubmit(event: FormEvent) {
    event.preventDefault();
    const found = validate(form);
    setErrors(found);
    if (Object.keys(found).length > 0) return;
    const { repeat: _, ...body } = form;
    mutation.mutate(body);
  }

  const formError =
    errors.form ?? (mutation.isError ? "Не удалось зарегистрироваться, попробуйте ещё раз" : null);

  return (
    <Container size="xs" py="xl">
      <form onSubmit={onSubmit} noValidate>
        <Stack>
          <Title order={1}>Регистрация</Title>
          <TextInput label="Имя" autoComplete="name" {...field("name")} />
          <TextInput label="Почта" type="email" autoComplete="email" {...field("email")} />
          <TextInput
            label="Логин"
            description="3–30 символов: латиница в нижнем регистре, цифры, дефис не по краям"
            autoComplete="username"
            {...field("username")}
          />
          <PasswordInput label="Пароль" autoComplete="new-password" {...field("password")} />
          <PasswordInput label="Повтор пароля" autoComplete="new-password" {...field("repeat")} />
          {formError && (
            <Text c="red" size="sm">
              {formError}
            </Text>
          )}
          <Button type="submit" loading={mutation.isPending}>
            Зарегистрироваться
          </Button>
          <Text size="sm">
            Уже есть аккаунт?{" "}
            <Anchor component={Link} to="/login">
              Войти
            </Anchor>
          </Text>
        </Stack>
      </form>
    </Container>
  );
}
