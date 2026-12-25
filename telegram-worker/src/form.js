// Web form: GET / shows a box for repo links and a password, POST /review
// checks the password and starts the same workflow as the Telegram bot.
import { MAX_LINKS, extractLinks, dispatch, actionsURL } from "./github.js";
import { secretEqual, esc } from "./util.js";

// Fallback limiter for when the Rate Limiting binding is not configured.
// It only counts within one Worker instance, so the binding is the real guard.
const memory = new Map();
const WINDOW_MS = 60_000;
const MEMORY_LIMIT = 5;

async function allowed(env, key) {
  if (env.FORM_LIMITER && typeof env.FORM_LIMITER.limit === "function") {
    const { success } = await env.FORM_LIMITER.limit({ key });
    return success;
  }
  const now = Date.now();
  const hits = (memory.get(key) || []).filter((t) => now - t < WINDOW_MS);
  hits.push(now);
  memory.set(key, hits);
  if (memory.size > 1000) memory.clear();
  return hits.length <= MEMORY_LIMIT;
}

export function _resetMemoryLimiter() {
  memory.clear();
}

const CSS = `
:root{--bg:#fafaf7;--fg:#1b1b18;--muted:#6b6b63;--card:#fff;--line:#e6e4dc;--accent:#2f6f4f;--ok:#e9f5ee;--no:#fbeeee}
@media (prefers-color-scheme:dark){:root{--bg:#141413;--fg:#ecebe6;--muted:#a19f96;--card:#1d1d1b;--line:#2e2d2a;--accent:#7cc39c;--ok:#18281f;--no:#2c1b1b}}
*{box-sizing:border-box}
body{margin:0;background:var(--bg);color:var(--fg);font:16px/1.6 system-ui,-apple-system,"Segoe UI",Roboto,sans-serif}
a{color:var(--accent)}
.top{border-bottom:1px solid var(--line);background:var(--card)}
.wrap{max-width:640px;margin:0 auto;padding:0 20px}
.top .wrap{height:56px;display:flex;align-items:center;justify-content:space-between}
.brand{font-weight:700;color:var(--fg);text-decoration:none}
h1{font-size:1.8rem;line-height:1.2;margin:32px 0 6px}
.lead{color:var(--muted);margin:0 0 20px}
label{display:block;font-weight:600;margin:16px 0 6px}
textarea,input[type=password]{width:100%;padding:12px 14px;border:1px solid var(--line);border-radius:10px;background:var(--card);color:var(--fg);font:inherit;font-size:16px}
textarea{min-height:96px;resize:vertical}
.check{display:flex;gap:8px;align-items:center;margin:14px 0;font-weight:400}
button{margin-top:8px;padding:12px 20px;border:0;border-radius:10px;background:var(--accent);color:#fff;font:inherit;font-weight:600;cursor:pointer;min-height:44px}
button:disabled{opacity:.6;cursor:wait}
:focus-visible{outline:3px solid var(--accent);outline-offset:2px}
.box{border-radius:12px;padding:14px 16px;margin:16px 0}.ok{background:var(--ok)}.no{background:var(--no)}
.muted{color:var(--muted);font-size:14px}
ul{padding-left:20px}
`;

function page(env, title, body, status = 200) {
  const site = env.SITE_URL ? `<a href="${esc(env.SITE_URL)}">Lihat situs</a>` : "";
  const html = `<!DOCTYPE html>
<html lang="id"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="color-scheme" content="light dark"><meta name="robots" content="noindex">
<title>${esc(title)}</title><style>${CSS}</style></head>
<body><header class="top"><div class="wrap"><span class="brand">${esc(env.SITE_NAME || "Repo Review")}</span>${site}</div></header>
<main class="wrap">${body}</main></body></html>`;
  return new Response(html, {
    status,
    headers: {
      "content-type": "text/html; charset=utf-8",
      "cache-control": "no-store",
      "x-frame-options": "DENY",
      "x-content-type-options": "nosniff",
      "referrer-policy": "no-referrer",
      "content-security-policy": "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'",
    },
  });
}

function formHTML(env, { links = "", error = "" } = {}) {
  return `<h1>Buat review repo</h1>
<p class="lead">Tempel link repo (GitHub, GitLab, Codeberg) atau halaman produk. AI akan menulis reviewnya dan halaman baru muncul di situs setelah beberapa menit.</p>
${error ? `<div class="box no" role="alert">${esc(error)}</div>` : ""}
<form method="post" action="/review" id="f">
  <label for="links">Link (maks ${MAX_LINKS}, satu per baris)</label>
  <textarea id="links" name="links" required placeholder="https://github.com/pemilik/repo">${esc(links)}</textarea>
  <label class="check"><input type="checkbox" name="force" value="1"> Tulis ulang kalau review sudah ada</label>
  <label for="password">Kata sandi</label>
  <input id="password" name="password" type="password" required autocomplete="current-password">
  <button type="submit">Buat review</button>
</form>
<script>document.getElementById('f').addEventListener('submit',e=>{const b=e.target.querySelector('button');b.disabled=true;b.textContent='Mengirim…'})</script>`;
}

// A browser always sends Origin on a POST form; reject any that isn't ours.
function sameOrigin(request) {
  const self = new URL(request.url).origin;
  const origin = request.headers.get("origin");
  if (origin) return origin === self;
  const site = request.headers.get("sec-fetch-site");
  if (site) return site === "same-origin" || site === "none";
  const ref = request.headers.get("referer");
  if (ref) {
    try { return new URL(ref).origin === self; } catch { return false; }
  }
  return false;
}

export async function handleForm(request, env) {
  const url = new URL(request.url);
  if (!env.FORM_PASSWORD) return page(env, "Form belum aktif", `<h1>Form belum aktif</h1><p>Isi secret FORM_PASSWORD di Worker untuk menyalakan form ini.</p>`, 503);

  if (request.method === "GET" && url.pathname === "/") return page(env, "Buat review", formHTML(env));
  if (request.method !== "POST" || url.pathname !== "/review") return page(env, "Tidak ditemukan", "<h1>Tidak ditemukan</h1>", 404);

  if (!sameOrigin(request)) return page(env, "Ditolak", formHTML(env, { error: "Permintaan ditolak karena tidak berasal dari halaman ini." }), 403);
  const ip = request.headers.get("cf-connecting-ip") || "unknown";
  if (!(await allowed(env, "form:" + ip))) {
    return page(env, "Terlalu sering", formHTML(env, { error: "Terlalu banyak percobaan. Tunggu satu menit lalu coba lagi." }), 429);
  }
  const ct = request.headers.get("content-type") || "";
  if (!ct.startsWith("application/x-www-form-urlencoded") && !ct.startsWith("multipart/form-data")) {
    return page(env, "Ditolak", formHTML(env, { error: "Format kiriman tidak dikenali." }), 415);
  }

  const data = await request.formData();
  const text = String(data.get("links") || "").slice(0, 4000);
  const password = String(data.get("password") || "");
  const force = data.get("force") === "1";

  if (!(await secretEqual(password, env.FORM_PASSWORD))) {
    return page(env, "Kata sandi salah", formHTML(env, { links: text, error: "Kata sandi salah." }), 401);
  }
  const links = extractLinks(text);
  if (links.length === 0) return page(env, "Link tidak valid", formHTML(env, { links: text, error: "Tidak ada link yang valid. Pakai link http atau https, misalnya https://github.com/Cosmo/pectin." }), 400);
  if (links.length > MAX_LINKS) return page(env, "Terlalu banyak", formHTML(env, { links: text, error: `Maksimal ${MAX_LINKS} link sekali kirim.` }), 400);
  if (!env.GITHUB_REPO || !env.GITHUB_TOKEN) return page(env, "Worker belum lengkap", formHTML(env, { links: text, error: "Worker belum lengkap: GITHUB_REPO atau GITHUB_TOKEN kosong." }), 500);

  let err;
  try {
    err = await dispatch(env, links, force, env.FORM_NOTIFY_CHAT_ID || "");
  } catch (e) {
    err = "Gagal menghubungi GitHub: " + (e && e.message ? e.message : e);
  }
  if (err) return page(env, "Gagal", formHTML(env, { links: text, error: err }), 502);

  const items = links.map((l) => `<li>${esc(l.replace(/^https:\/\/(github\.com\/)?/, ""))}</li>`).join("");
  const site = env.SITE_URL
    ? `Halaman review akan muncul di <a href="${esc(env.SITE_URL)}">${esc(env.SITE_URL)}</a>.`
    : "Halaman review akan muncul di situs setelah deploy selesai.";
  return page(env, "Review sedang dibuat", `<h1>Review sedang dibuat</h1>
<div class="box ok">Workflow sudah dijalankan untuk:<ul>${items}</ul></div>
<p>Biasanya butuh beberapa menit. ${site}</p>
<p><a href="${esc(actionsURL(env))}">Pantau prosesnya di GitHub Actions</a></p>
<p><a href="/">Buat review lain</a></p>`);
}
