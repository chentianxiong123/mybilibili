export default {
  async fetch(request, env) {
    const auth = request.headers.get("Authorization") || "";
    if (!env.API_KEY || auth !== "Bearer " + env.API_KEY) {
      return new Response(JSON.stringify({ error: "Unauthorized" }), { status: 401, headers: { "Content-Type": "application/json" } });
    }
    if (request.method !== "POST") {
      return new Response(JSON.stringify({ error: "POST {image: base64, prompt?}" }), { status: 405, headers: { "Content-Type": "application/json" } });
    }
    const body = await request.json().catch(() => ({}));
    if (!body.image) {
      return new Response(JSON.stringify({ error: "image base64 required" }), { status: 400, headers: { "Content-Type": "application/json" } });
    }
    const bytes = Uint8Array.from(atob(body.image), c => c.charCodeAt(0));
    const result = await env.AI.run("@cf/meta/llama-3.2-11b-vision-instruct", {
      prompt: body.prompt || "Describe this image in detail.",
      image: [...bytes],
    });
    return new Response(JSON.stringify(result), { headers: { "Content-Type": "application/json" } });
  },
};
