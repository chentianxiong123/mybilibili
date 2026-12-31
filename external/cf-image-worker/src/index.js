// Unified API convention (all cf-*-worker):
// - Auth: Authorization: Bearer <API_KEY>
// - GET / -> service doc JSON; GET /v1/models -> OpenAI-style model list
// - Errors: OpenAI style {error:{message,type,code}}
// - Primary endpoint follows the popular standard (OpenAI / Cohere); root POST = legacy alias.
const err=(status,message)=>Response.json({error:{message,type:status===401?"authentication_error":"invalid_request_error",code:status}},{status});
const authOk=(req,env)=>!!env.API_KEY && (req.headers.get("Authorization")||"")==="Bearer "+env.API_KEY;

const MODEL="@cf/black-forest-labs/flux-1-schnell";
export default { async fetch(request,env){
  if(!authOk(request,env)) return err(401,"Unauthorized");
  const path=new URL(request.url).pathname;
  if(request.method==="GET"&&path==="/") return Response.json({service:"image",standard:"OpenAI images/generations",endpoints:{"POST /v1/images/generations":{body:{prompt:"a cat",response_format:"b64_json|binary"},returns:"{created,data:[{b64_json}]}"}}});
  if(request.method==="GET"&&path==="/v1/models") return Response.json({object:"list",data:[{id:MODEL,object:"model",owned_by:"cloudflare"}]});
  if(request.method!=="POST"||!(path==="/"||path==="/v1/images/generations")) return err(404,"Not found. Use POST /v1/images/generations");
  const body=await request.json().catch(()=>({}));
  if(!body.prompt) return err(400,"prompt required");
  const image=await env.AI.run(MODEL,{prompt:body.prompt,steps:body.steps||4});
  if(body.response_format==="binary"||path==="/") return new Response(image,{headers:{"Content-Type":"image/png"}});
  const bytes=new Uint8Array(await new Response(image).arrayBuffer());
  let bin=""; for(let i=0;i<bytes.length;i+=8192) bin+=String.fromCharCode(...bytes.subarray(i,i+8192));
  return Response.json({created:Math.floor(Date.now()/1000),data:[{b64_json:btoa(bin)}]});
}};
