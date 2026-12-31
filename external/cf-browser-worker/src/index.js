import puppeteer from "@cloudflare/puppeteer";
export default {
  async fetch(request, env) {
    const auth = request.headers.get("Authorization") || "";
    if (!env.API_KEY || auth !== "Bearer " + env.API_KEY) {
      return new Response(JSON.stringify({ error: "Unauthorized" }), { status: 401, headers: { "Content-Type": "application/json" } });
    }
    if (request.method !== "POST") {
      return new Response(JSON.stringify({ error: "POST {url, mode: screenshot|content|pdf}" }), { status: 405, headers: { "Content-Type": "application/json" } });
    }
    const body = await request.json().catch(() => ({}));
    if (!body.url) {
      return new Response(JSON.stringify({ error: "url required" }), { status: 400, headers: { "Content-Type": "application/json" } });
    }
    const browser = await puppeteer.launch(env.BROWSER);
    try {
      const page = await browser.newPage();
      await page.goto(body.url, { waitUntil: "networkidle0", timeout: 30000 });
      if (body.mode === "content") {
        const html = await page.content();
        return new Response(html, { headers: { "Content-Type": "text/html" } });
      }
      if (body.mode === "pdf") {
        const pdf = await page.pdf();
        return new Response(pdf, { headers: { "Content-Type": "application/pdf" } });
      }
      const shot = await page.screenshot({ fullPage: !!body.fullPage });
      return new Response(shot, { headers: { "Content-Type": "image/png" } });
    } finally {
      await browser.close();
    }
  },
};
