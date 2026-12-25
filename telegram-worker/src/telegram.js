// Telegram webhook: checks Telegram's secret_token header and the chat id,
// then starts the workflow. The workflow sends the review link back.
import { MAX_LINKS, extractLinks, dispatch, dispatchAdmin } from "./github.js";
import { safeEqual } from "./util.js";

const HELP =
  "Kirim link repo atau halaman, misalnya https://github.com/Cosmo/pectin, link GitLab, Codeberg, atau situs produk, dan saya akan menulis reviewnya.\n" +
  "Boleh beberapa link sekaligus (maks " + MAX_LINKS + ").\n" +
  "Tambahkan kata /force untuk menulis ulang review yang sudah ada.\n\n" +
  "Admin:\n" +
  "/arsip <slug atau link> : sembunyikan review dari situs\n" +
  "/pulihkan <slug atau link> : tampilkan lagi\n" +
  "/daftar_arsip : lihat review yang diarsipkan";

const SLUG_RE = /^[a-z0-9][a-z0-9-]{0,120}$/;
const ADMIN_RE = /^\/(arsip|pulihkan|daftar_arsip)(?:@\w+)?(?:\s+([\s\S]*))?$/i;

// "pectin" or a GitHub link; returns the cleaned target or null.
function adminTarget(raw) {
  const t = (raw || "").trim();
  if (SLUG_RE.test(t)) return t;
  const links = extractLinks(t);
  return links.length === 1 ? links[0] : null;
}

// Replying in the webhook response means the Worker never needs the bot token.
function reply(chatId, text, replyTo) {
  const body = { method: "sendMessage", chat_id: chatId, text, disable_web_page_preview: true };
  if (replyTo) body.reply_parameters = { message_id: replyTo, allow_sending_without_reply: true };
  return new Response(JSON.stringify(body), { headers: { "content-type": "application/json" } });
}

const ok = () => new Response("ok");

export async function handleTelegram(request, env) {
  if (!env.TELEGRAM_WEBHOOK_SECRET || !safeEqual(request.headers.get("x-telegram-bot-api-secret-token") || "", env.TELEGRAM_WEBHOOK_SECRET)) {
    return new Response("unauthorized", { status: 401 });
  }

  let update;
  try {
    update = await request.json();
  } catch {
    return ok();
  }
  const msg = update.message;
  if (!msg || !msg.chat || typeof msg.text !== "string") return ok();

  const allowed = String(env.ALLOWED_CHAT_IDS || "").split(",").map((s) => s.trim()).filter(Boolean);
  const chatId = msg.chat.id;
  if (!allowed.includes(String(chatId))) {
    // Not yours: stay silent so strangers learn nothing. Show the id once so you can allow it.
    if (/^\/(start|id)\b/.test(msg.text)) return reply(chatId, `Bot ini privat. Chat id kamu: ${chatId}`);
    return ok();
  }

  const text = msg.text.trim();
  if (/^\/(start|help)\b/.test(text)) return reply(chatId, HELP);

  const admin = text.match(ADMIN_RE);
  if (admin) {
    if (!env.GITHUB_REPO || !env.GITHUB_TOKEN) return reply(chatId, "Worker belum lengkap: GITHUB_REPO atau GITHUB_TOKEN kosong.", msg.message_id);
    const cmd = admin[1].toLowerCase();
    let action = "daftar", target = "";
    if (cmd !== "daftar_arsip") {
      action = cmd;
      target = adminTarget(admin[2]);
      if (!target) return reply(chatId, `Tulis slug atau satu link repo, misalnya /${cmd} pectin`, msg.message_id);
    }
    let err;
    try {
      err = await dispatchAdmin(env, action, target, chatId);
    } catch (e) {
      err = "Gagal menghubungi GitHub: " + (e && e.message ? e.message : e);
    }
    if (err) return reply(chatId, err, msg.message_id);
    const what = action === "daftar" ? "Sebentar, saya ambil daftar arsipnya." : `Sebentar, sedang ${action === "arsip" ? "mengarsipkan" : "memulihkan"} ${target.replace("https://github.com/", "")}.`;
    return reply(chatId, what, msg.message_id);
  }

  const links = extractLinks(text);
  if (links.length === 0) return reply(chatId, "Saya tidak menemukan link di pesan itu.\n\n" + HELP, msg.message_id);
  if (links.length > MAX_LINKS) return reply(chatId, `Maksimal ${MAX_LINKS} link sekali kirim.`, msg.message_id);
  if (!env.GITHUB_REPO || !env.GITHUB_TOKEN) return reply(chatId, "Worker belum lengkap: GITHUB_REPO atau GITHUB_TOKEN kosong.", msg.message_id);

  const force = /(^|\s)\/force\b/i.test(text);
  let err;
  try {
    err = await dispatch(env, links, force, chatId);
  } catch (e) {
    err = "Gagal menghubungi GitHub: " + (e && e.message ? e.message : e);
  }
  if (err) return reply(chatId, err, msg.message_id);

  const names = links.map((l) => l.replace(/^https:\/\/(github\.com\/)?/, "")).join(", ");
  return reply(chatId, `Siap, sedang menulis review ${names}${force ? " (tulis ulang)" : ""}. Saya kabari link-nya kalau sudah jadi, biasanya beberapa menit.`, msg.message_id);
}
