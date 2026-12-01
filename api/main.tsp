import "@typespec/http";

using Http;

/** API сервиса записи на встречи: владелец открывает время, гость записывается по публичной ссылке. */
@service(#{ title: "Календарь звонков" })
@server("/", "Тот же хост, что и SPA")
@route("/api")
namespace CallCalendar;

/** Состояние сервера. */
@example(#{ status: "ok" })
model Health {
  /** Сервер запущен и отвечает. */
  @example("ok")
  status: "ok";
}

/** Проверка, что сервер запущен. */
@tag("health")
@route("/health")
@get
@opExample(#{ returnType: #{ status: "ok" } })
op getHealth(): Health;
