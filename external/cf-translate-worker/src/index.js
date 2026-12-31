// Unified API convention (all cf-*-worker):
// - Auth: Authorization: Bearer <API_KEY>
// - GET / -> service doc JSON; GET /v1/models -> OpenAI-style model list
// - Errors: OpenAI style {error:{message,type,code}}
// - Primary endpoint follows the popular standard (OpenAI / Cohere); root POST = legacy alias.
const err=(status,message)=>Response.json({error:{message,type:status===401?"authentication_error":"invalid_request_error",code:status}},{status});
const authOk=(req,env)=>!!env.API_KEY && (req.headers.get("Authorization")||"")==="Bearer "+env.API_KEY;

const MODEL="@cf/meta/m2m100-1.2b";
export default { async fetch(request,env){
  if(!authOk(request,env)) return err(401,"Unauthorized");
  const path=new URL(request.url).pathname;
  if(request.method==="GET"&&path==="/") return Response.json({service:"translate",endpoints:{"POST /v1/translations":{body:{text:"hello",source_lang:"en",target_lang:"zh"},returns:"{translated_text}"}}});
  if(request.method==="GET"&&path==="/v1/models") return Response.json({object:"list",data:[{id:MODEL,object:"model",owned_by:"cloudflare"}]});
  if(request.method!=="POST"||!(path==="/"||path==="/v1/translations")) return err(404,"Not found. Use POST /v1/translations");
  const body=await request.json().catch(()=>({}));
  const text=body.text??body.input;
  if(!text||!body.target_lang) return err(400,"text and target_lang required");
  const r=await env.AI.run(MODEL,{text,source_lang:body.source_lang||"en",target_lang:body.target_lang});
  return Response.json({translated_text:r.translated_text,source_lang:body.source_lang||"en",target_lang:body.target_lang,model:MODEL});
}};
