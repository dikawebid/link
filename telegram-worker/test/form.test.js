import { test, beforeEach } from "node:test";
import assert from "node:assert/strict";
import worker from "../src/index.js";
import { _resetMemoryLimiter } from "../src/form.js";

const base = {
  FORM_PASSWORD: "kata-sandi-panjang",
  GITHUB_TOKEN: "ghtok",
  GITHUB_REPO: "ferdhika/repo-review",
  SITE_URL: "https://ferdhika.github.io/repo-review/",
};

let calls;
beforeEach(() => {
  calls = [];
  _resetMemoryLimiter();
  globalThis.fetch = async (url, init) => {
    calls.push({ url, body: JSON.parse(init.body) });
    return new Response(null, { status: 204 });
  };
});

function post(fields, { origin = "https://w.example", ip = "1.2.3.4", env = base, ct = "application/x-www-form-urlencoded" } = {}) {
  const headers = { "content-type": ct, "cf-connecting-ip": ip };
  if (origin) headers.origin = origin;
  return worker.fetch(new Request("https://w.example/review", { method: "POST", headers, body: new URLSearchParams(fields).toString() }), env);
}

test("GET / shows the form with security headers", async () => {
  const res = await worker.fetch(new Request("https://w.example/"), base);
  assert.equal(res.status, 200);
  const html = await res.text();
  assert.match(html, /<form method="post" action="\/review"/);
  assert.match(html, /type="password"/);
  assert.match(res.headers.get("content-security-policy"), /frame-ancestors 'none'/);
  assert.equal(res.headers.get("x-frame-options"), "DENY");
});

test("form is off without FORM_PASSWORD", async () => {
  const res = await worker.fetch(new Request("https://w.example/"), { ...base, FORM_PASSWORD: "" });
  assert.equal(res.status, 503);
});

test("right password dispatches the workflow", async () => {
  const res = await post({ links: "https://github.com/Cosmo/pectin\ngithub.com/golang/example", password: "kata-sandi-panjang", force: "1" });
  assert.equal(res.status, 200);
  assert.equal(calls.length, 1);
  assert.deepEqual(calls[0].body, {
    ref: "main",
    inputs: { repo_url: "https://github.com/Cosmo/pectin https://github.com/golang/example", force: "true", telegram_chat_id: "" },
  });
  const html = await res.text();
  assert.match(html, /Review sedang dibuat/);
  assert.match(html, /github\.com\/ferdhika\/repo-review\/actions\/workflows\/generate\.yml/);
  assert.match(html, /ferdhika\.github\.io\/repo-review/);
});

test("form can also notify a Telegram chat", async () => {
  await post({ links: "github.com/Cosmo/pectin", password: "kata-sandi-panjang" }, { env: { ...base, FORM_NOTIFY_CHAT_ID: "111" } });
  assert.equal(calls[0].body.inputs.telegram_chat_id, "111");
  assert.equal(calls[0].body.inputs.force, "false");
});

test("wrong password is refused and keeps the links", async () => {
  const res = await post({ links: "github.com/Cosmo/pectin", password: "salah" });
  assert.equal(res.status, 401);
  assert.match(await res.text(), /Kata sandi salah[\s\S]*github\.com\/Cosmo\/pectin<\/textarea>/);
  assert.equal(calls.length, 0);
});

test("cross-site POST is refused before the password is checked", async () => {
  assert.equal((await post({ links: "github.com/a/b", password: "kata-sandi-panjang" }, { origin: "https://evil.example" })).status, 403);
  assert.equal((await post({ links: "github.com/a/b", password: "kata-sandi-panjang" }, { origin: null })).status, 403);
  assert.equal(calls.length, 0);
});

test("invalid links and too many links", async () => {
  assert.equal((await post({ links: "http://localhost/admin", password: "kata-sandi-panjang" })).status, 400);
  const six = Array.from({ length: 6 }, (_, i) => `github.com/a/r${i}`).join("\n");
  assert.equal((await post({ links: six, password: "kata-sandi-panjang" }, { ip: "9.9.9.9" })).status, 400);
  assert.equal(calls.length, 0);
});

test("user text is escaped in the page", async () => {
  const res = await post({ links: '<script>alert(1)</script>', password: "salah" });
  const html = await res.text();
  assert.ok(!html.includes("<script>alert(1)</script>"));
  assert.match(html, /&lt;script&gt;alert\(1\)&lt;\/script&gt;/);
});

test("rate limit: 6th try in a minute from one IP is blocked (memory fallback)", async () => {
  for (let i = 0; i < 5; i++) assert.equal((await post({ links: "x", password: "salah" }, { ip: "5.5.5.5" })).status, 401);
  assert.equal((await post({ links: "github.com/a/b", password: "kata-sandi-panjang" }, { ip: "5.5.5.5" })).status, 429);
  assert.equal((await post({ links: "github.com/a/b", password: "kata-sandi-panjang" }, { ip: "6.6.6.6" })).status, 200);
});

test("rate limit uses the Cloudflare binding when present", async () => {
  const keys = [];
  const env = { ...base, FORM_LIMITER: { limit: async ({ key }) => (keys.push(key), { success: false }) } };
  assert.equal((await post({ links: "github.com/a/b", password: "kata-sandi-panjang" }, { env })).status, 429);
  assert.deepEqual(keys, ["form:1.2.3.4"]);
  assert.equal(calls.length, 0);
});

test("form accepts non-GitHub links", async () => {
  const res = await post({ links: "https://gitlab.com/gitlab-org/cli\nhttps://ollama.com/", password: "kata-sandi-panjang" }, { ip: "7.7.7.7" });
  assert.equal(res.status, 200);
  assert.equal(calls[0].body.inputs.repo_url, "https://gitlab.com/gitlab-org/cli https://ollama.com/");
});
