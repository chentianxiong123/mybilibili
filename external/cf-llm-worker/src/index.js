export default {
  async fetch(request, env) {
    const auth = request.headers.get("Authorization") || "";
    if (!env.API_KEY || auth !== "Bearer " + env.API_KEY) {
      return new Response(JSON.stringify({ error: "Unauthorized" }), { status: 401, headers: { "Content-Type": "application/json" } });
    }
    if (request.method !== "POST") {
      return new Response(JSON.stringify({ error: "POST {messages, model?} OpenAI-compatible" }), { status: 405, headers: { "Content-Type": "application/json" } });
    }
    const body = await request.json().catch(() => ({}));
    if (!Array.isArray(body.messages)) {
      return new Response(JSON.stringify({ error: "messages required" }), { status: 400, headers: { "Content-Type": "application/json" } });
    }
    const model = body.model || "@cf/zai-org/glm-4.7-flash";
    const result = await env.AI.run(model, { messages: body.messages, max_tokens: body.max_tokens || 1024 });
    return new Response(JSON.stringify(result), { headers: { "Content-Type": "application/json" } });
  },
};
