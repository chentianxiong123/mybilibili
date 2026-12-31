export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    const path = url.pathname.slice(1);
    if (request.method === "GET" && path && !path.startsWith("api/")) {
      const target = await env.LINKS.get(path);
      if (!target) return new Response("not found", { status: 404 });
      return Response.redirect(target, 302);
    }
    const auth = request.headers.get("Authorization") || "";
    if (!env.API_KEY || auth !== "Bearer " + env.API_KEY) {
      return new Response(JSON.stringify({ error: "Unauthorized" }), { status: 401, headers: { "Content-Type": "application/json" } });
    }
    if (request.method === "POST" && path === "api/links") {
      const body = await request.json().catch(() => ({}));
      if (!body.slug || !body.url) {
        return new Response(JSON.stringify({ error: "slug and url required" }), { status: 400, headers: { "Content-Type": "application/json" } });
      }
      await env.LINKS.put(body.slug, body.url);
      return new Response(JSON.stringify({ slug: body.slug, url: body.url, short: url.origin + "/" + body.slug }), { headers: { "Content-Type": "application/json" } });
    }
    if (request.method === "DELETE" && path.startsWith("api/links/")) {
      await env.LINKS.delete(path.slice(10));
      return new Response(JSON.stringify({ deleted: path.slice(10) }), { headers: { "Content-Type": "application/json" } });
    }
    if (request.method === "GET" && path === "api/links") {
      const list = await env.LINKS.list();
      return new Response(JSON.stringify(list.keys.map(k => k.name)), { headers: { "Content-Type": "application/json" } });
    }
    return new Response(JSON.stringify({ error: "not found" }), { status: 404, headers: { "Content-Type": "application/json" } });
  },
};
