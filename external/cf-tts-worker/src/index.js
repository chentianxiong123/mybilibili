// Unified API convention (all cf-*-worker):
// - Auth: Authorization: Bearer <API_KEY>
// - GET / -> service doc JSON; GET /v1/models -> OpenAI-style model list
// - Errors: OpenAI style {error:{message,type,code}}
// - Primary endpoint follows the popular standard (OpenAI / Cohere); root POST = legacy alias.
const err=(status,message)=>Response.json({error:{message,type:status===401?"authentication_error":"invalid_request_error",code:status}},{status});
const authOk=(req,env)=>!!env.API_KEY && (req.headers.get("Authorization")||"")==="Bearer "+env.API_KEY;

const MODEL="@cf/myshell-ai/melotts";
export default { async fetch(request,env){
  if(!authOk(request,env)) return err(401,"Unauthorized");
  const path=new URL(request.url).pathname;
  if(request.method==="GET"&&path==="/") return Response.json({service:"tts",standard:"OpenAI audio/speech",endpoints:{"POST /v1/audio/speech":{body:{input:"text",voice:"lang code, default zh"},returns:"audio/wav"}}});
  if(request.method==="GET"&&path==="/v1/models") return Response.json({object:"list",data:[{id:MODEL,object:"model",owned_by:"cloudflare"}]});
  if(request.method!=="POST"||!(path==="/"||path==="/v1/audio/speech")) return err(404,"Not found. Use POST /v1/audio/speech");
  const body=await request.json().catch(()=>({}));
  const text=body.input??body.text;
  if(!text) return err(400,"input required (OpenAI format: {input, voice?})");
  const audio=await env.AI.run(MODEL,{prompt:text,lang:body.voice||body.lang||"zh"});
  return new Response(audio,{headers:{"Content-Type":"audio/wav"}});
}};
