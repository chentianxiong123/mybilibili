export default {
  async fetch(request, env) {
    const auth = request.headers.get("Authorization") || "";
    if (!env.API_KEY || auth !== "Bearer " + env.API_KEY) {
      return new Response(JSON.stringify({ error: "Unauthorized" }), { status: 401, headers: { "Content-Type": "application/json" } });
    }
    if (request.method !== "POST") {
      return new Response(JSON.stringify({ error: "POST {prompt, steps?} -> image/png" }), { status: 405, headers: { "Content-Type": "application/json" } });
    }
    const body = await request.json().catch(() => ({}));
    if (!body.prompt) {
      return new Response(JSON.stringify({ error: "prompt required" }), { status: 400, headers: { "Content-Type": "application/json" } });
    }
    const image = await env.AI.run("@cf/black-forest-labs/flux-1-schnell", { prompt: body.prompt, steps: body.steps || 4 });
    return new Response(image, { headers: { "Content-Type": "image/png" } });
  },
};
