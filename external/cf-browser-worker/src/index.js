import puppeteer from "@cloudflare/puppeteer";
// Unified API convention (all cf-*-worker):
// - Auth: Authorization: Bearer <API_KEY>
// - GET / -> service doc JSON; GET /v1/models -> OpenAI-style model list
// - Errors: OpenAI style {error:{message,type,code}}
// - Primary endpoint follows the popular standard (OpenAI / Cohere); root POST = legacy alias.
const err=(status,message)=>Response.json({error:{message,type:status===401?"authentication_error":"invalid_request_error",code:status}},{status});
const authOk=(req,env)=>!!env.API_KEY && (req.headers.get("Authorization")||"")==="Bearer "+env.API_KEY;

export default { async fetch(request,env){
  if(!authOk(request,env)) return err(401,"Unauthorized");
  const path=new URL(request.url).pathname;
  if(request.method==="GET"&&path==="/") return Response.json({service:"browser",endpoints:{"POST /v1/browser":{body:{url:"https://example.com",mode:"screenshot|content|pdf"}}}});
  if(request.method!=="POST"||!(path==="/"||path==="/v1/browser")) return err(404,"Not found. Use POST /v1/browser");
  const body=await request.json().catch(()=>({}));
  if(!body.url) return err(400,"url required");
  const browser=await puppeteer.launch(env.BROWSER);
  try{
    const page=await browser.newPage();
    await page.goto(body.url,{waitUntil:"networkidle0",timeout:30000});
    if(body.mode==="content") return new Response(await page.content(),{headers:{"Content-Type":"text/html"}});
    if(body.mode==="pdf") return new Response(await page.pdf(),{headers:{"Content-Type":"application/pdf"}});
    return new Response(await page.screenshot({fullPage:!!body.fullPage}),{headers:{"Content-Type":"image/png"}});
  } finally { await browser.close(); }
}};
