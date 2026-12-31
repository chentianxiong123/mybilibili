export default {
  async fetch(request, env) {
    const auth = request.headers.get("Authorization") || "";
    if (!env.API_KEY || auth !== `Bearer ${env.API_KEY}`) {
      return new Response(JSON.stringify({ error: "Unauthorized" }), { status: 401, headers: { "Content-Type": "application/json" } });
    }

    const url = new URL(request.url);

    if (url.pathname === "/" && request.method === "GET") {
      return new Response('<!DOCTYPE html>\n<html lang="zh">\n<head><meta charset="UTF-8"><title>Qwen3 嵌入服务</title>\n<style>\n  body { font-family: system-ui; max-width: 720px; margin: 40px auto; padding: 0 20px; }\n  h1 { color: #f38020; }\n  .card { background: #f5f5f5; border-radius: 8px; padding: 20px; margin: 16px 0; }\n  input, textarea, button { font-size: 14px; padding: 8px; margin: 4px 0; }\n  input, textarea { width: 100%; box-sizing: border-box; }\n  button { background: #f38020; color: white; border: none; border-radius: 4px; cursor: pointer; padding: 10px 20px; }\n  button:hover { background: #e0731a; }\n  pre { background: #333; color: #0f0; padding: 12px; border-radius: 4px; overflow-x: auto; }\n</style>\n</head>\n<body>\n<h1>🤖 Qwen3 Embedding 0.6B 服务</h1>\n<div class="card">\n  <h3>📥 插入文本</h3>\n  <textarea id="insertText" rows="3" placeholder="输入文本，每行一条"></textarea>\n  <button onclick="insertTexts()">插入</button>\n</div>\n<div class="card">\n  <h3>🔍 查询相似文本</h3>\n  <input id="queryText" placeholder="输入查询文本" />\n  <button onclick="querySimilar()">查询</button>\n</div>\n<div class="card">\n  <h3>📊 结果</h3>\n  <pre id="result">等待操作...</pre>\n</div>\n<script>\nasync function insertTexts() {\n  const texts = document.getElementById("insertText").value.split("\n").filter(t => t.trim());\n  if (!texts.length) return;\n  const res = await fetch("/insert", { method: "POST", headers: {"Content-Type":"application/json"}, body: JSON.stringify({texts}) });\n  document.getElementById("result").textContent = JSON.stringify(await res.json(), null, 2);\n}\nasync function querySimilar() {\n  const query = document.getElementById("queryText").value.trim();\n  if (!query) return;\n  const res = await fetch("/query", { method: "POST", headers: {"Content-Type":"application/json"}, body: JSON.stringify({query}) });\n  document.getElementById("result").textContent = JSON.stringify(await res.json(), null, 2);\n}\n</script>\n</body></html>', { headers: { "Content-Type": "text/html; charset=utf-8" } });
    }

    // === OpenAI 兼容的 /v1/embeddings 接口 ===
    if (url.pathname === "/v1/embeddings" && request.method === "POST") {
      const body = await request.json().catch(() => ({}));
      const { encoding_format } = body;
      const input = body.input ?? body.text ?? body.texts;
      if (input === undefined || input === null || (Array.isArray(input) && !input.length)) {
        return Response.json({ error: "missing input: use {input: string|string[]} (OpenAI format)" }, { status: 400 });
      }
      const inputs = Array.isArray(input) ? input : [input];
      const embeddings = await env.AI.run("@cf/qwen/qwen3-embedding-0.6b", { text: inputs });

      const data = embeddings.data.map((vec, i) => ({
        object: "embedding",
        index: i,
        embedding: encoding_format === "base64" ? btoa(String.fromCharCode(...new Uint8Array(new Float32Array(vec).buffer))) : vec,
      }));

      return Response.json({
        object: "list",
        data,
        model: "qwen3-embedding-0.6b",
        usage: { prompt_tokens: 0, total_tokens: 0 },
      });
    }

    if (url.pathname === "/insert" && request.method === "POST") {
      const { texts } = await request.json();
      const embeddings = await env.AI.run("@cf/qwen/qwen3-embedding-0.6b", { text: texts });
      const vectors = embeddings.data.map((item, i) => ({
        id: crypto.randomUUID(),
        values: item,
        metadata: { text: texts[i] },
      }));
      await env.VECTORIZE_INDEX.insert(vectors);
      return Response.json({ success: true, inserted: vectors.length });
    }

    if (url.pathname === "/query" && request.method === "POST") {
      const { query } = await request.json();
      const embeddings = await env.AI.run("@cf/qwen/qwen3-embedding-0.6b", { text: [query] });
      const results = await env.VECTORIZE_INDEX.query(embeddings.data[0], { topK: 5, returnMetadata: "all" });
      return Response.json(results);
    }

    return new Response("Not found", { status: 404 });
  },
};
