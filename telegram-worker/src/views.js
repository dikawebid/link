// View counter for the review pages.
//   POST /hit/<slug>   called by a review page (navigator.sendBeacon); counts one read
//   GET  /views        all counts as JSON, read by the home page to sort by "Paling banyak dibaca"
//
// Counts live in the KV namespace bound as VIEWS (key "views:<slug>", the count is
// also kept in the key's metadata so /views needs a single list call).
// A visitor is counted once per review per day: the Worker hashes day + IP + browser
// + slug and remembers that hash for a day in Cloudflare's cache (or in memory),
// never in KV and never as a raw IP. Obvious bots and link previews are not counted.
// Without the VIEWS binding both routes answer 404 and the home page hides the option.

const SLUG_RE = /^[a-z0-9][a-z0-9._-]{0,99}$/;
const BOT_RE = /bot|crawl|spider|slurp|preview|facebookexternalhit|embedly|headless|lighthouse|pingdom|monitor|curl|wget|python|go-http|httpclient|axios|node-fetch/i;
const PREFIX = "views:";
const LIST_CACHE_SECONDS = 300;

const memorySeen = new Map();

export function _resetViewsMemory() {
  memorySeen.clear();
}

// Origins allowed to send hits: VIEWS_ALLOWED_ORIGINS (comma separated), else the
// origin of SITE_URL in both http and https.
export function allowedOrigins(env) {
  const list = String(env.VIEWS_ALLOWED_ORIGINS || "")
    .split(",")
    .map((s) => s.trim().replace(/\/+$/, ""))
    .filter(Boolean);
  if (list.length) return list;
  try {
    const u = new URL(env.SITE_URL);
    return [`https://${u.host}`, `http://${u.host}`];
  } catch {
    return [];
  }
}

function cors(env, origin) {
  const ok = allowedOrigins(env);
  const h = { "access-control-allow-methods": "GET, POST, OPTIONS", vary: "Origin" };
  // Counts are public, so anyone may read /views; this just echoes known origins.
  h["access-control-allow-origin"] = origin && ok.includes(origin) ? origin : "*";
  return h;
}

function json(body, status, headers) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "content-type": "application/json; charset=utf-8", ...headers },
  });
}

async function sha256Hex(s) {
  const d = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(s));
  return [...new Uint8Array(d)].map((b) => b.toString(16).padStart(2, "0")).join("");
}

// Returns true the first time this key is seen today, false after that.
async function firstVisitToday(key) {
  const now = Date.now();
  if (typeof caches !== "undefined" && caches.default) {
    const req = new Request(`https://views-dedupe.internal/${key}`);
    if (await caches.default.match(req)) return false;
    await caches.default.put(req, new Response("1", { headers: { "cache-control": "max-age=86400" } }));
    return true;
  }
  for (const [k, exp] of memorySeen) if (exp < now) memorySeen.delete(k);
  if (memorySeen.has(key)) return false;
  memorySeen.set(key, now + 86_400_000);
  if (memorySeen.size > 50_000) memorySeen.clear();
  return true;
}

async function hit(request, env, slug) {
  const origin = request.headers.get("origin") || "";
  const headers = cors(env, origin);
  if (!SLUG_RE.test(slug)) return json({ error: "slug tidak valid" }, 400, headers);
  // Browsers always send Origin on a beacon; a missing or foreign one is not our page.
  if (!allowedOrigins(env).includes(origin)) return json({ counted: false, reason: "origin" }, 403, headers);
  const ua = request.headers.get("user-agent") || "";
  if (!ua || BOT_RE.test(ua)) return json({ counted: false, reason: "bot" }, 202, headers);

  const day = new Date().toISOString().slice(0, 10);
  const ip = request.headers.get("cf-connecting-ip") || "";
  const key = await sha256Hex(`${day}|${ip}|${ua}|${slug}`);
  if (!(await firstVisitToday(key))) return json({ counted: false, reason: "repeat" }, 202, headers);

  const kvKey = PREFIX + slug;
  const n = (parseInt(await env.VIEWS.get(kvKey), 10) || 0) + 1;
  await env.VIEWS.put(kvKey, String(n), { metadata: { n } });
  return json({ counted: true, views: n }, 200, headers);
}

async function listViews(env) {
  const views = {};
  let cursor;
  do {
    const page = await env.VIEWS.list({ prefix: PREFIX, cursor });
    for (const k of page.keys) {
      const n = k.metadata && Number.isFinite(k.metadata.n) ? k.metadata.n : parseInt(await env.VIEWS.get(k.name), 10) || 0;
      views[k.name.slice(PREFIX.length)] = n;
    }
    cursor = page.list_complete ? undefined : page.cursor;
  } while (cursor);
  return views;
}

async function views(request, env) {
  const headers = { ...cors(env, request.headers.get("origin") || ""), "cache-control": `public, max-age=${LIST_CACHE_SECONDS}` };
  // KV list calls are limited on the free plan, so the answer is cached for a few minutes.
  const cacheReq = new Request("https://views-list.internal/all");
  const cache = typeof caches !== "undefined" && caches.default ? caches.default : null;
  if (cache) {
    const cached = await cache.match(cacheReq);
    if (cached) return json(await cached.json(), 200, headers);
  }
  const body = { views: await listViews(env), updated: new Date().toISOString() };
  if (cache) await cache.put(cacheReq, json(body, 200, { "cache-control": `max-age=${LIST_CACHE_SECONDS}` }));
  return json(body, 200, headers);
}

// Returns a Response for /hit/* and /views, or null for other paths.
export async function handleViews(request, env) {
  const url = new URL(request.url);
  const isHit = url.pathname.startsWith("/hit/");
  if (!isHit && url.pathname !== "/views") return null;
  const origin = request.headers.get("origin") || "";
  if (!env.VIEWS) return json({ error: "penghitung baca belum diaktifkan" }, 404, cors(env, origin));
  if (request.method === "OPTIONS") return new Response(null, { status: 204, headers: cors(env, origin) });
  if (isHit) {
    if (request.method !== "POST") return json({ error: "pakai POST" }, 405, cors(env, origin));
    let slug = "";
    try { slug = decodeURIComponent(url.pathname.slice("/hit/".length)); } catch {}
    return hit(request, env, slug);
  }
  if (request.method !== "GET") return json({ error: "pakai GET" }, 405, cors(env, origin));
  return views(request, env);
}
