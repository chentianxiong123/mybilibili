export default {
  async fetch(request, env) {
    const auth = request.headers.get("Authorization") || "";
    if (!env.API_KEY || auth !== "Bearer " + env.API_KEY) {
      return new Response(JSON.stringify({ error: "Unauthorized" }), { status: 401, headers: { "Content-Type": "application/json" } });
    }
    if (request.method !== "POST") {
      return new Response(JSON.stringify({ error: "POST {text, lang?} -> audio/wav" }), { status: 405, headers: { "Content-Type": "application/json" } });
    }
    const body = await request.json().catch(() => ({}));
    if (!body.text) {
      return new Response(JSON.stringify({ error: "text required" }), { status: 400, headers: { "Content-Type": "application/json" } });
    }
    const audio = await env.AI.run("@cf/myshell-ai/melotts", { prompt: body.text, lang: body.lang || "zh" });
    return new Response(audio, { headers: { "Content-Type": "audio/wav" } });
  },
};
