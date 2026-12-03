export default {
  extends: ["@commitlint/config-conventional"],
  // Коммит release-PR от release-please не ссылается на тикет; merge-коммиты пропускаются по умолчанию
  ignores: [(message) => message.startsWith("chore(main): release ")],
  rules: {
    // Каждый коммит ссылается на тикет футером `Refs: #N`
    "references-empty": [2, "never"],
  },
};
