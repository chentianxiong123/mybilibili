const TARGETS = [
  { name: "blog", url: "https://shennian.cv", expect: [200] },
  { name: "embed", url: "https://embed.shennian.cv/", expect: [401] },
  { name: "whisper", url: "https://whisper.shennian.cv/", expect: [401] },
];
async function check(env, forceWrite) {
  const results = [];
  for (const t of TARGETS) {
    const start = Date.now();
    try {
      const r = await fetch(t.url, { method: "GET", redirect: "manual" });
      results.push({ name: t.name, url: t.url, status: r.status, ok: t.expect.includes(r.status), ms: Date.now() - start });
    } catch (e) {
      results.push({ name: t.name, url: t.url, status: 0, ok: false, ms: Date.now() - start, error: String(e) });
    }
  }
  const record = { at: new Date().toISOString(), results };
  const prevRaw = await env.STATUS.get("latest");
  const prev = prevRaw ? JSON.parse(prevRaw) : null;
  const changed = !prev || prev.results.some((p, i) => p.ok !== results[i].ok || p.status !== results[i].status);
  if (changed || forceWrite) {
    await env.STATUS.put("latest", JSON.stringify(record));
    const hist = JSON.parse((await env.STATUS.get("history")) || "[]");
    hist.unshift(record);
    await env.STATUS.put("history", JSON.stringify(hist.slice(0, 50)));
  }
  return { ...record, changed, written: changed || !!forceWrite };
}
export default {
  async scheduled(event, env, ctx) { ctx.waitUntil(check(env, false)); },
  async fetch(request, env) {
    const auth = request.headers.get("Authorization") || "";
    if (!env.API_KEY || auth !== "Bearer " + env.API_KEY) {
      return new Response(JSON.stringify({ error: "Unauthorized" }), { status: 401, headers: { "Content-Type": "application/json" } });
    }
    const url = new URL(request.url);
    if (url.pathname === "/check") {
      const record = await check(env, true);
      return new Response(JSON.stringify(record, null, 2), { headers: { "Content-Type": "application/json" } });
    }
    const latest = await env.STATUS.get("latest");
    return new Response(latest || JSON.stringify({ error: "no data yet" }), { headers: { "Content-Type": "application/json" } });
  },
};
