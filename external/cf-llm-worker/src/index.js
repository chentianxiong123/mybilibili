// Unified API convention (all cf-*-worker):
// - Auth: Authorization: Bearer <API_KEY>
// - GET / -> service doc JSON; GET /v1/models -> OpenAI-style model list
// - Errors: OpenAI style {error:{message,type,code}}
// - Primary endpoint follows the popular standard (OpenAI / Cohere); root POST = legacy alias.
const err=(status,message)=>Response.json({error:{message,type:status===401?"authentication_error":"invalid_request_error",code:status}},{status});
const authOk=(req,env)=>!!env.API_KEY && (req.headers.get("Authorization")||"")==="Bearer "+env.API_KEY;

const MODEL="@cf/zai-org/glm-4.7-flash";
export default { async fetch(request,env){
  if(!authOk(request,env)) return err(401,"Unauthorized");
  const path=new URL(request.url).pathname;
  if(request.method==="GET"&&path==="/") return Response.json({service:"llm",standard:"OpenAI",endpoints:{"POST /v1/chat/completions":{body:{model:"optional",messages:[{role:"user",content:"hi"}]}},"GET /v1/models":"model list"}});
  if(request.method==="GET"&&path==="/v1/models") return Response.json({object:"list",data:[{id:MODEL,object:"model",owned_by:"cloudflare"}]});
  if(request.method!=="POST"||!(path==="/"||path==="/v1/chat/completions")) return err(404,"Not found. Use POST /v1/chat/completions");
  const body=await request.json().catch(()=>({}));
  if(!Array.isArray(body.messages)||!body.messages.length) return err(400,"messages required: [{role,content}]");
  const model=body.model||MODEL;
  const r=await env.AI.run(model,{messages:body.messages,max_tokens:body.max_tokens||1024,temperature:body.temperature});
  return Response.json({id:"chatcmpl-"+crypto.randomUUID(),object:"chat.completion",created:Math.floor(Date.now()/1000),model,choices:[{index:0,message:{role:"assistant",content:r.response??r.choices?.[0]?.message?.content??r.result?.response??""},finish_reason:"stop"}],usage:r.usage||{prompt_tokens:0,completion_tokens:0,total_tokens:0}});
}};
