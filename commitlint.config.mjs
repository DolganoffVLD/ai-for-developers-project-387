// Стандартное правило references-empty засчитывает любое `#N` в сообщении — в заголовке,
// в тексте, в `Closes #N`, — поэтому футер `Refs: #N` проверяет своё правило
const refsFooter = /^Refs: #\d+(?:, #\d+)*$/m;

export default {
  extends: ["@commitlint/config-conventional"],
  // Коммит release-PR от release-please не ссылается на тикет; merge-коммиты пропускаются по умолчанию
  ignores: [(message) => message.startsWith("chore(main): release ")],
  plugins: [
    {
      rules: {
        "refs-footer": ({ raw }) => [
          refsFooter.test(raw ?? ""),
          "commit must reference its ticket with a footer line `Refs: #N` (`Refs: #N, #M` for several)",
        ],
      },
    },
  ],
  rules: {
    "refs-footer": [2, "always"],
  },
};
