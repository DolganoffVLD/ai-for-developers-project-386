import createFetchClient from "openapi-fetch";
import createClient from "openapi-react-query";

import type { paths } from "./schema";

const fetchClient = createFetchClient<paths>({
  baseUrl: window.location.origin,
  // fetch берётся в момент запроса, а не при создании клиента, — так его можно подменить в тестах.
  fetch: (request) => globalThis.fetch(request),
});

/** Типизированные хуки TanStack Query для операций контракта. */
export const $api = createClient(fetchClient);
