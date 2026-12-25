// Cloudflare Worker untuk repo-review. Dua pintu masuk yang memicu
// workflow "Buat review" di GitHub Actions:
//   POST /telegram           webhook bot Telegram (src/telegram.js)
//   GET / dan POST /review   form web berpassword (src/form.js)
//   POST /hit/<slug>, GET /views  penghitung baca halaman review (src/views.js, KV VIEWS)
//
// Secret (npx wrangler secret put NAMA):
//   GITHUB_TOKEN             fine-grained token, repo situs saja, izin Actions: Read and write
//   TELEGRAM_WEBHOOK_SECRET  untuk bot: string acak, sama dengan secret_token saat setWebhook
//   ALLOWED_CHAT_IDS         untuk bot: chat id yang boleh memakai bot, pisahkan koma
//   FORM_PASSWORD            untuk form: kata sandi form; kosong = form mati
// Vars (wrangler.toml): GITHUB_REPO, GITHUB_BRANCH, WORKFLOW_FILE, SITE_URL, SITE_NAME,
//   FORM_NOTIFY_CHAT_ID (opsional: kabari chat Telegram ini juga untuk kiriman dari form),
//   VIEWS_ALLOWED_ORIGINS (opsional, default asal SITE_URL)
// KV (wrangler.toml): VIEWS untuk penghitung baca; tanpa binding ini /hit dan /views mati.
import { handleTelegram } from "./telegram.js";
import { handleForm } from "./form.js";
import { handleViews } from "./views.js";

export { extractRepos } from "./github.js";

export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    // Telegram: /telegram, or / when it carries Telegram's secret header (older setWebhook URL).
    if (request.method === "POST" && (url.pathname === "/telegram" || (url.pathname === "/" && request.headers.has("x-telegram-bot-api-secret-token")))) {
      return handleTelegram(request, env);
    }
    const counted = await handleViews(request, env);
    if (counted) return counted;
    if (url.pathname === "/favicon.ico") return new Response(null, { status: 204 });
    return handleForm(request, env);
  },
};
