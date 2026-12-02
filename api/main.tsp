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

/** Ошибка в одном поле запроса. */
model FieldError {
  /** Имя поля запроса, например `username`. */
  @example("username")
  field: string;

  /** Что не так, по-русски. */
  @example("Логин: 3–30 символов, латиница в нижнем регистре, цифры и дефис не по краям")
  message: string;
}

/** Запрос не прошёл проверку: список ошибок по полям. */
@error
model ValidationError {
  @statusCode _: 422;

  /** Ошибки по полям. */
  errors: FieldError[];
}

/** Логин или почта уже заняты другим владельцем. */
@error
model ConflictError {
  @statusCode _: 409;

  /** Какое поле занято. */
  @example("username")
  field: "username" | "email";

  /** Сообщение для показа под полем. */
  @example("Этот логин уже занят")
  message: string;
}

/** Нет действующей сессии или неверные данные входа. */
@error
model UnauthorizedError {
  @statusCode _: 401;

  /** Сообщение для показа. */
  @example("Неверный логин или пароль")
  message: string;
}

/** Владелец календаря. */
model Owner {
  /** Имя, которое видит гость. */
  @example("Иван Петров")
  name: string;

  /** Почта в нижнем регистре. */
  @example("ivan@example.com")
  email: string;

  /** Логин в нижнем регистре — первая часть публичной ссылки. */
  @example("ivan")
  username: string;
}

/** Данные для регистрации владельца. */
model RegisterRequest {
  /** Имя; пробелы по краям обрезаются. */
  @minLength(1)
  @maxLength(100)
  name: string;

  /** Почта; уникальна без учёта регистра. */
  @format("email")
  @maxLength(254)
  email: string;

  /** Логин: 3–30 символов, латиница в нижнем регистре, цифры и дефис не по краям; уникален. */
  @pattern("^[a-z0-9][a-z0-9-]{1,28}[a-z0-9]$")
  username: string;

  /** Пароль: от 8 до 72 символов; сервер дополнительно проверяет, что он не длиннее 72 байт (предел bcrypt). */
  @minLength(8)
  @maxLength(72)
  password: string;
}

/** Данные для входа. */
model LoginRequest {
  /** Логин или почта, регистр не важен. */
  @minLength(1)
  @maxLength(254)
  login: string;

  /** Пароль. */
  @minLength(1)
  @maxLength(72)
  password: string;
}

/** Заголовок `Set-Cookie` с токеном новой сессии. */
@example("session=7Hk2vQ9xLm4pR8sT1wYz; Path=/; Max-Age=2592000; HttpOnly; SameSite=Lax")
scalar SessionCookie extends string;

/** Заголовок `Set-Cookie`, стирающий cookie сессии. */
@example("session=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax")
scalar ClearedSessionCookie extends string;

/** Владелец вошёл: ответ выставляет cookie сессии. */
model SessionStarted<Status extends int32> {
  @statusCode _: Status;

  /** Cookie сессии на 30 дней: `HttpOnly`, `SameSite=Lax`, `Secure` вне localhost. */
  @header("Set-Cookie")
  setCookie: SessionCookie;

  @body owner: Owner;
}

// Пароль в примерах — `********`: любое правдоподобное значение betterleaks считает утечкой.

/** Зарегистрировать владельца и сразу начать его сессию. */
@tag("auth")
@route("/register")
@post
@opExample(#{
  parameters: #{
    body: #{
      name: "Иван Петров",
      email: "ivan@example.com",
      username: "ivan",
      password: "********",
    },
  },
  returnType: #{
    _: 201,
    setCookie: "session=7Hk2vQ9xLm4pR8sT1wYz; Path=/; Max-Age=2592000; HttpOnly; SameSite=Lax",
    owner: #{ name: "Иван Петров", email: "ivan@example.com", username: "ivan" },
  },
})
op register(@body body: RegisterRequest): SessionStarted<201> | ConflictError | ValidationError;

/** Войти по логину или почте и паролю. */
@tag("auth")
@route("/login")
@post
@opExample(#{
  parameters: #{ body: #{ login: "ivan@example.com", password: "********" } },
  returnType: #{
    _: 200,
    setCookie: "session=7Hk2vQ9xLm4pR8sT1wYz; Path=/; Max-Age=2592000; HttpOnly; SameSite=Lax",
    owner: #{ name: "Иван Петров", email: "ivan@example.com", username: "ivan" },
  },
})
op login(@body body: LoginRequest): SessionStarted<200> | UnauthorizedError | ValidationError;

/** Выйти: удалить сессию и стереть cookie. */
@tag("auth")
@route("/logout")
@post
@opExample(#{ returnType: #{ _: 204, setCookie: "session=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax" } })
op logout(
  /** Токен сессии. */
  @cookie session?: string,
): {
  @statusCode _: 204;

  /** Стирает cookie сессии. */
  @header("Set-Cookie")
  setCookie: ClearedSessionCookie;
};

/** Кто я: владелец текущей сессии. */
@tag("auth")
@route("/me")
@get
@opExample(#{
  returnType: #{ name: "Иван Петров", email: "ivan@example.com", username: "ivan" },
})
@opExample(#{ returnType: #{ _: 401, message: "Нужно войти" } })
op getMe(
  /** Токен сессии. */
  @cookie session?: string,
): Owner | UnauthorizedError;
