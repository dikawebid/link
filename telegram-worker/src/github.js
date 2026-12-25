// Shared by the Telegram bot and the web form: link parsing and the
// workflow_dispatch call that starts "Buat review" on GitHub Actions.

export const MAX_LINKS = 5;
const OWNER_RE = /^[A-Za-z0-9](?:[A-Za-z0-9-]{0,38})$/;
const REPO_RE = /^[A-Za-z0-9._-]{1,100}$/;

function githubRepo(owner, repo) {
  repo = repo.replace(/\.git$/i, "");
  if (!OWNER_RE.test(owner) || !REPO_RE.test(repo) || repo === "." || repo === "..") return null;
  return `https://github.com/${owner}/${repo}`;
}

function publicHost(host) {
  const h = host.toLowerCase().replace(/\.$/, "");
  if (!h.includes(".") || h === "localhost" || /\.(localhost|local|internal)$/.test(h)) return false;
  const v4 = h.match(/^(\d+)\.(\d+)\.(\d+)\.(\d+)$/);
  if (v4) {
    const [a, b] = [Number(v4[1]), Number(v4[2])];
    if (a === 10 || a === 127 || a === 0 || (a === 169 && b === 254) || (a === 172 && b >= 16 && b <= 31) || (a === 192 && b === 168) || (a === 100 && b >= 64 && b <= 127)) return false;
  }
  if (h.startsWith("[")) return false; // IPv6 literals: not needed for reviews
  return true;
}

// Finds review links in a message: GitHub repos (also written without
// https://) and any other public http(s) page. The Go generator checks
// them again before fetching.
export function extractLinks(text) {
  const found = [];
  const seen = new Set();
  const push = (u) => {
    const key = u.toLowerCase();
    if (!seen.has(key)) {
      seen.add(key);
      found.push(u);
    }
  };
  const re = /(?:https?:\/\/[^\s<>"']+|(?:www\.)?github\.com\/[^\s<>"']+)/gi;
  for (const m of text.matchAll(re)) {
    let raw = m[0].replace(/[).,;!?\]]+$/, "");
    if (!/^https?:\/\//i.test(raw)) raw = "https://" + raw;
    let u;
    try {
      u = new URL(raw);
    } catch {
      continue;
    }
    if ((u.protocol !== "https:" && u.protocol !== "http:") || u.username || u.password) continue;
    if (u.port && u.port !== "80" && u.port !== "443") continue;
    if (!publicHost(u.hostname)) continue;
    const host = u.hostname.toLowerCase().replace(/^www\./, "");
    if (host === "github.com") {
      const parts = u.pathname.split("/").filter(Boolean);
      const gh = parts.length >= 2 ? githubRepo(parts[0], parts[1]) : null;
      if (gh) push(gh);
      continue;
    }
    u.hash = "";
    push(u.toString());
  }
  return found;
}

// Kept for older imports.
export const extractRepos = extractLinks;

// Starts a workflow by file name with the given inputs (all strings).
export async function dispatchWorkflow(env, workflow, inputs) {
  const url = `https://api.github.com/repos/${env.GITHUB_REPO}/actions/workflows/${encodeURIComponent(workflow)}/dispatches`;
  const res = await fetch(url, {
    method: "POST",
    headers: {
      authorization: `Bearer ${env.GITHUB_TOKEN}`,
      accept: "application/vnd.github+json",
      "x-github-api-version": "2022-11-28",
      "user-agent": "repo-review-telegram-worker",
      "content-type": "application/json",
    },
    body: JSON.stringify({ ref: env.GITHUB_BRANCH || "main", inputs }),
  });
  if (res.status === 204 || res.status === 200) return null;
  let detail = "";
  try {
    detail = (await res.json()).message || "";
  } catch {}
  return `GitHub menolak (HTTP ${res.status})${detail ? ": " + detail : ""}`;
}

export function dispatch(env, links, force, chatId = "") {
  return dispatchWorkflow(env, env.WORKFLOW_FILE || "generate.yml", {
    repo_url: links.join(" "),
    force: force ? "true" : "false",
    telegram_chat_id: chatId ? String(chatId) : "",
  });
}

// Admin archive: hide a review from the site, restore it, or list hidden ones.
export function dispatchAdmin(env, action, target, chatId) {
  return dispatchWorkflow(env, env.ADMIN_WORKFLOW_FILE || "admin.yml", {
    action,
    target: target || "",
    telegram_chat_id: String(chatId),
  });
}

export function actionsURL(env) {
  return `https://github.com/${env.GITHUB_REPO}/actions/workflows/${encodeURIComponent(env.WORKFLOW_FILE || "generate.yml")}`;
}
