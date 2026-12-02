import { Anchor, Container, List, Loader, Stack, Text, Title } from "@mantine/core";
import { DatePicker } from "@mantine/dates";
import { useQuery } from "@tanstack/react-query";
// Импорт регистрирует русскую локаль dayjs для календаря.
import ru from "dayjs/locale/ru";
import { useId, useState } from "react";
import { Link, useParams } from "react-router";

import { getEventType, getOwner, listSlots, type Slot } from "../api/client";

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

// Подпись пояса владельца (Owner.timeZone — Europe/Moscow, без перехода на летнее время).
const ZONE_CAPTION = "по Москве (UTC+3)";

// Страница записи на тип встречи: календарь окна записи и свободное время выбранного дня.
export function EventTypePage() {
  const id = useParams().id ?? "";
  const slotsTitleId = useId();
  const owner = useQuery({ queryKey: ["owner"], queryFn: getOwner });
  const eventType = useQuery({ queryKey: ["event-types", id], queryFn: () => getEventType(id) });
  const slots = useQuery({
    queryKey: ["event-types", id, "slots"],
    queryFn: () => listSlots(id),
    enabled: !!eventType.data,
  });
  const [date, setDate] = useState<string | null>(null);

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
  // Сервер отдаёт слоты только из окна записи, поэтому дни со слотами — внутри окна.
  const slotsByDay = new Map<string, Slot[]>();
  for (const slot of slots.data) {
    const day = dateIn(timeZone, slot.start);
    slotsByDay.set(day, [...(slotsByDay.get(day) ?? []), slot]);
  }
  const days = [...slotsByDay.keys()];

  return (
    <Container size="sm" py="xl">
      <Stack align="flex-start">
        <Title order={1}>{eventType.data.title}</Title>
        {eventType.data.description && <Text>{eventType.data.description}</Text>}
        <Text c="dimmed">{eventType.data.durationMinutes} минут</Text>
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
            <List aria-labelledby={slotsTitleId} listStyleType="none">
              {slotsByDay.get(date)?.map((slot) => (
                <List.Item key={slot.start}>
                  {timeIn(timeZone, slot.start)}–{timeIn(timeZone, slot.end)}
                </List.Item>
              ))}
            </List>
          </>
        )}
        <Anchor component={Link} to="/book">
          К списку типов встреч
        </Anchor>
      </Stack>
    </Container>
  );
}
