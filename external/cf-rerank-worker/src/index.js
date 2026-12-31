export default {
  async fetch(request, env) {
    const auth = request.headers.get("Authorization") || "";
    if (!env.API_KEY || auth !== "Bearer " + env.API_KEY) {
      return new Response(JSON.stringify({ error: "Unauthorized" }), { status: 401, headers: { "Content-Type": "application/json" } });
    }
    if (request.method !== "POST") {
      return new Response(JSON.stringify({ error: "POST {query, contexts:[{text}]}" }), { status: 405, headers: { "Content-Type": "application/json" } });
    }
    const body = await request.json().catch(() => ({}));
    if (!body.query || !Array.isArray(body.contexts)) {
      return new Response(JSON.stringify({ error: "query and contexts required" }), { status: 400, headers: { "Content-Type": "application/json" } });
    }
    const result = await env.AI.run("@cf/baai/bge-reranker-base", { query: body.query, contexts: body.contexts });
    return new Response(JSON.stringify(result), { headers: { "Content-Type": "application/json" } });
  },
};
