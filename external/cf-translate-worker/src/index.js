export default {
  async fetch(request, env) {
    const auth = request.headers.get("Authorization") || "";
    if (!env.API_KEY || auth !== "Bearer " + env.API_KEY) {
      return new Response(JSON.stringify({ error: "Unauthorized" }), { status: 401, headers: { "Content-Type": "application/json" } });
    }
    if (request.method !== "POST") {
      return new Response(JSON.stringify({ error: "POST {text, source_lang, target_lang}" }), { status: 405, headers: { "Content-Type": "application/json" } });
    }
    const body = await request.json().catch(() => ({}));
    if (!body.text || !body.target_lang) {
      return new Response(JSON.stringify({ error: "text and target_lang required" }), { status: 400, headers: { "Content-Type": "application/json" } });
    }
    const result = await env.AI.run("@cf/meta/m2m100-1.2b", {
      text: body.text,
      source_lang: body.source_lang || "en",
      target_lang: body.target_lang,
    });
    return new Response(JSON.stringify(result), { headers: { "Content-Type": "application/json" } });
  },
};
