// Unified API convention (all cf-*-worker):
// - Auth: Authorization: Bearer <API_KEY>
// - GET / -> service doc JSON; GET /v1/models -> OpenAI-style model list
// - Errors: OpenAI style {error:{message,type,code}}
// - Primary endpoint follows the popular standard (OpenAI / Cohere); root POST = legacy alias.
const err=(status,message)=>Response.json({error:{message,type:status===401?"authentication_error":"invalid_request_error",code:status}},{status});
const authOk=(req,env)=>!!env.API_KEY && (req.headers.get("Authorization")||"")==="Bearer "+env.API_KEY;

const MODEL="@cf/meta/llama-3.2-11b-vision-instruct";
export default { async fetch(request,env){
  if(!authOk(request,env)) return err(401,"Unauthorized");
  const path=new URL(request.url).pathname;
  if(request.method==="GET"&&path==="/") return Response.json({service:"vision",endpoints:{"POST /v1/vision":{body:{image:"base64",prompt:"optional"},returns:"{response}"}}});
  if(request.method==="GET"&&path==="/v1/models") return Response.json({object:"list",data:[{id:MODEL,object:"model",owned_by:"cloudflare"}]});
  if(request.method!=="POST"||!(path==="/"||path==="/v1/vision")) return err(404,"Not found. Use POST /v1/vision");
  const body=await request.json().catch(()=>({}));
  if(!body.image) return err(400,"image (base64) required");
  const bytes=Uint8Array.from(atob(body.image.replace(/^data:[^,]+,/,"")),c=>c.charCodeAt(0));
  const r=await env.AI.run(MODEL,{prompt:body.prompt||"Describe this image in detail.",image:[...bytes]});
  return Response.json({response:r.response,model:MODEL});
}};
