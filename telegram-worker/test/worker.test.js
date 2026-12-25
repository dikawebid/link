import { test, beforeEach } from "node:test";
import assert from "node:assert/strict";
import worker, { extractRepos } from "../src/index.js";

const env = {
  TELEGRAM_WEBHOOK_SECRET: "s3cret",
  ALLOWED_CHAT_IDS: "111, 222",
  GITHUB_TOKEN: "ghtok",
  GITHUB_REPO: "ferdhika/repo-review",
  GITHUB_BRANCH: "main",
};

let calls;
let ghStatus;
beforeEach(() => {
  calls = [];
  ghStatus = 204;
  globalThis.fetch = async (url, init) => {
    calls.push({ url, init, body: JSON.parse(init.body) });
    return new Response(ghStatus === 204 ? null : JSON.stringify({ message: "Bad credentials" }), { status: ghStatus });
  };
});

function update(text, chatId = 111, secret = "s3cret") {
  return new Request("https://w.example/telegram", {
    method: "POST",
    headers: { "content-type": "application/json", ...(secret ? { "x-telegram-bot-api-secret-token": secret } : {}) },
    body: JSON.stringify({ update_id: 1, message: { message_id: 7, chat: { id: chatId }, text } }),
  });
}

const send = async (req) => {
  const res = await worker.fetch(req, env);
  const text = await res.text();
  let json = null;
  try { json = JSON.parse(text); } catch {}
  return { status: res.status, json, text };
};

test("extractRepos handles forms and junk", () => {
  assert.deepEqual(
    extractRepos("cek https://github.com/Cosmo/pectin.git dan github.com/golang/go/tree/master, juga (https://www.github.com/a/b)."),
    ["https://github.com/Cosmo/pectin", "https://github.com/golang/go", "https://github.com/a/b"],
  );
  assert.deepEqual(extractRepos("https://github.com/../x https://github.com/onlyowner"), []);
  assert.deepEqual(
    extractRepos("https://gitlab.com/a/b dan https://ollama.com/library#top, (https://codeberg.org/forgejo/forgejo)."),
    ["https://gitlab.com/a/b", "https://ollama.com/library", "https://codeberg.org/forgejo/forgejo"],
  );
  assert.deepEqual(
    extractRepos("http://localhost:8080/x http://192.168.1.1/ https://169.254.169.254/ http://nas.local/ https://u:p@example.com/ https://example.com:8443/ ftp://x.com/"),
    [],
  );
  assert.deepEqual(extractRepos("github.com/Cosmo/pectin github.com/cosmo/PECTIN"), ["https://github.com/Cosmo/pectin"]);
});

test("rejects wrong or missing secret token", async () => {
  assert.equal((await send(update("x", 111, "salah"))).status, 401);
  assert.equal((await send(update("x", 111, null))).status, 401);
  assert.equal(calls.length, 0);
});

test("ignores strangers, but tells them their id on /start", async () => {
  let r = await send(update("https://github.com/Cosmo/pectin", 999));
  assert.equal(r.text, "ok");
  r = await send(update("/start", 999));
  assert.match(r.json.text, /Chat id kamu: 999/);
  assert.equal(calls.length, 0);
});

test("dispatches the workflow for an allowed chat", async () => {
  const r = await send(update("tolong review https://github.com/Cosmo/pectin /force", 222));
  assert.equal(calls.length, 1);
  const c = calls[0];
  assert.equal(c.url, "https://api.github.com/repos/ferdhika/repo-review/actions/workflows/generate.yml/dispatches");
  assert.equal(c.init.headers.authorization, "Bearer ghtok");
  assert.deepEqual(c.body, { ref: "main", inputs: { repo_url: "https://github.com/Cosmo/pectin", force: "true", telegram_chat_id: "222" } });
  assert.equal(r.json.method, "sendMessage");
  assert.equal(r.json.chat_id, 222);
  assert.match(r.json.text, /Cosmo\/pectin \(tulis ulang\)/);
});

test("reports GitHub errors back to the chat", async () => {
  ghStatus = 401;
  const r = await send(update("github.com/Cosmo/pectin"));
  assert.match(r.json.text, /HTTP 401\): Bad credentials/);
});

test("help and no-link messages", async () => {
  assert.match((await send(update("/help"))).json.text, /Kirim link repo atau halaman/);
  assert.match((await send(update("halo"))).json.text, /tidak menemukan link/);
  const six = Array.from({ length: 6 }, (_, i) => `github.com/a/r${i}`).join(" ");
  assert.match((await send(update(six))).json.text, /Maksimal 5/);
  assert.equal(calls.length, 0);
});

test("old webhook URL / still reaches the bot when Telegram's header is present", async () => {
  const req = new Request("https://w.example/", {
    method: "POST",
    headers: { "content-type": "application/json", "x-telegram-bot-api-secret-token": "s3cret" },
    body: JSON.stringify({ message: { message_id: 1, chat: { id: 111 }, text: "/help" } }),
  });
  const res = await worker.fetch(req, env);
  assert.match((await res.json()).text, /Kirim link repo atau halaman/);
});

test("admin commands start the admin workflow", async () => {
  let r = await send(update("/arsip pectin"));
  assert.equal(calls.length, 1);
  assert.match(calls[0].url, /\/actions\/workflows\/admin\.yml\/dispatches$/);
  assert.deepEqual(calls[0].body.inputs, { action: "arsip", target: "pectin", telegram_chat_id: "111" });
  assert.match(r.json.text, /mengarsipkan pectin/);

  r = await send(update("/pulihkan https://github.com/Cosmo/pectin"));
  assert.deepEqual(calls[1].body.inputs, { action: "pulihkan", target: "https://github.com/Cosmo/pectin", telegram_chat_id: "111" });

  r = await send(update("/daftar_arsip@RepoReviewBot"));
  assert.deepEqual(calls[2].body.inputs, { action: "daftar", target: "", telegram_chat_id: "111" });

  r = await send(update("/arsip ../../etc"));
  assert.match(r.json.text, /Tulis slug atau satu link repo/);
  assert.equal(calls.length, 3);
});

test("strangers can't use admin commands", async () => {
  const r = await send(update("/arsip pectin", 999));
  assert.equal(r.text, "ok");
  assert.equal(calls.length, 0);
});
