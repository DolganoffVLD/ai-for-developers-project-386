import {
  Alert,
  Anchor,
  Button,
  Container,
  List,
  Loader,
  Stack,
  Text,
  TextInput,
  Title,
} from "@mantine/core";
import { DatePicker } from "@mantine/dates";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
// Импорт регистрирует русскую локаль dayjs для календаря.
import ru from "dayjs/locale/ru";
import { type FormEvent, useId, useState } from "react";
import { Link, useParams } from "react-router";

import {
  type Booking,
  type BookingErrors,
  createBooking,
  getEventType,
  getOwner,
  listSlots,
  type Slot,
} from "../api/client";

// dateIn — дата момента iso в поясе timeZone, «ГГГГ-ММ-ДД» (формат дат DatePicker).
function dateIn(timeZone: string, iso: string) {
  return new Intl.DateTimeFormat("en-CA", { timeZone }).format(new Date(iso));
}

// timeIn — время момента iso в поясе timeZone, «ЧЧ:ММ».
function timeIn(timeZone: string, iso: string) {
  return new Intl.DateTimeFormat("ru-RU", { timeZone, hour: "2-digit", minute: "2-digit" }).format(
    new Date(iso),
  );
}

// longDateIn — дата момента iso в поясе timeZone словами: «вторник, 8 декабря 2026 г.».
function longDateIn(timeZone: string, iso: string) {
  return new Intl.DateTimeFormat("ru-RU", {
    timeZone,
    weekday: "long",
    day: "numeric",
    month: "long",
    year: "numeric",
  }).format(new Date(iso));
}

// Подпись пояса владельца (Owner.timeZone — Europe/Moscow, без перехода на летнее время).
const ZONE_CAPTION = "по Москве (UTC+3)";

// Страница записи на тип встречи: календарь окна записи, свободное время выбранного дня,
// форма гостя и экран успеха.
export function EventTypePage() {
  const id = useParams().id ?? "";
  const slotsTitleId = useId();
  const queryClient = useQueryClient();
  const owner = useQuery({ queryKey: ["owner"], queryFn: getOwner });
  const eventType = useQuery({ queryKey: ["event-types", id], queryFn: () => getEventType(id) });
  const slotsKey = ["event-types", id, "slots"];
  const slots = useQuery({
    queryKey: slotsKey,
    queryFn: () => listSlots(id),
    enabled: !!eventType.data,
  });
  const [date, setDate] = useState<string | null>(null);
  const [slot, setSlot] = useState<Slot | null>(null);
  const [guest, setGuest] = useState({ guestName: "", guestEmail: "" });
  const [errors, setErrors] = useState<BookingErrors>({});
  const [booking, setBooking] = useState<Booking | null>(null);

  const mutation = useMutation({
    mutationFn: createBooking,
    onSuccess: (result) => {
      if (result.ok) {
        setBooking(result.value);
        void queryClient.invalidateQueries({ queryKey: slotsKey });
        return;
      }
      setErrors(result.errors);
      // Время заняли или оно перестало быть доступным: показываем свежие слоты, данные гостя остаются.
      if (result.errors.form || result.errors.start) {
        setSlot(null);
        void queryClient.invalidateQueries({ queryKey: slotsKey });
      }
    },
  });

  if (eventType.isError) throw eventType.error;
  if (owner.isError) throw owner.error;
  if (slots.isError) throw slots.error;
  if (eventType.data === null) {
    return (
      <Container size="sm" py="xl">
        <Stack align="flex-start">
          <Title order={1}>Тип встречи не найден</Title>
          <Anchor component={Link} to="/book">
            К списку типов встреч
          </Anchor>
        </Stack>
      </Container>
    );
  }
  if (!eventType.data || !owner.data || !slots.data) return <Loader m="xl" />;

  const { timeZone } = owner.data;
  const backLink = (
    <Anchor component={Link} to="/book">
      К списку типов встреч
    </Anchor>
  );

  if (booking) {
    return (
      <Container size="sm" py="xl">
        <Stack align="flex-start">
          <Title order={1}>Вы записаны</Title>
          <Text fw={500}>{booking.eventType.title}</Text>
          <Text>{longDateIn(timeZone, booking.start)}</Text>
          <Text>
            {timeIn(timeZone, booking.start)}–{timeIn(timeZone, booking.end)} {ZONE_CAPTION}
          </Text>
          {backLink}
        </Stack>
      </Container>
    );
  }

  // Сервер отдаёт слоты только из окна записи, поэтому дни со слотами — внутри окна.
  const slotsByDay = new Map<string, Slot[]>();
  for (const s of slots.data) {
    const day = dateIn(timeZone, s.start);
    slotsByDay.set(day, [...(slotsByDay.get(day) ?? []), s]);
  }
  const days = [...slotsByDay.keys()];

  function onSubmit(event: FormEvent) {
    event.preventDefault();
    if (!slot) return;
    mutation.mutate({ eventTypeId: id, start: slot.start, ...guest });
  }

  function guestField(name: keyof typeof guest) {
    return {
      value: guest[name],
      error: errors[name],
      onChange: (event: { currentTarget: HTMLInputElement }) => {
        const { value } = event.currentTarget;
        setGuest((g) => ({ ...g, [name]: value }));
      },
    };
  }

  const slotError =
    errors.form ??
    errors.start ??
    (mutation.isError ? "Не удалось записаться, попробуйте ещё раз" : null);

  return (
    <Container size="sm" py="xl">
      <Stack align="flex-start">
        <Title order={1}>{eventType.data.title}</Title>
        {eventType.data.description && <Text>{eventType.data.description}</Text>}
        <Text c="dimmed">{eventType.data.durationMinutes} минут</Text>
        {slotError && <Alert color="red">{slotError}</Alert>}
        <DatePicker
          locale={ru.name}
          value={date}
          onChange={setDate}
          defaultDate={days[0]}
          minDate={days[0]}
          maxDate={days.at(-1)}
          excludeDate={(day) => !slotsByDay.has(day)}
        />
        {date && (
          <>
            <Title order={2} id={slotsTitleId}>
              Свободное время
            </Title>
            <Text c="dimmed">{ZONE_CAPTION}</Text>
            <List aria-labelledby={slotsTitleId} listStyleType="none" spacing="xs">
              {slotsByDay.get(date)?.map((s) => (
                <List.Item key={s.start}>
                  <Button
                    variant={s.start === slot?.start ? "filled" : "default"}
                    aria-pressed={s.start === slot?.start}
                    onClick={() => {
                      setSlot(s);
                      setErrors({});
                    }}
                  >
                    {timeIn(timeZone, s.start)}–{timeIn(timeZone, s.end)}
                  </Button>
                </List.Item>
              ))}
            </List>
          </>
        )}
        {slot && (
          <form onSubmit={onSubmit} noValidate>
            <Stack>
              <TextInput label="Имя" autoComplete="name" {...guestField("guestName")} />
              <TextInput
                label="Почта"
                type="email"
                autoComplete="email"
                {...guestField("guestEmail")}
              />
              <Button
                type="submit"
                loading={mutation.isPending}
                style={{ alignSelf: "flex-start" }}
              >
                Записаться
              </Button>
            </Stack>
          </form>
        )}
        {backLink}
      </Stack>
    </Container>
  );
}
