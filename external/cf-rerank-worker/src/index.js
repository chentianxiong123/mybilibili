// Unified API convention (all cf-*-worker):
// - Auth: Authorization: Bearer <API_KEY>
// - GET / -> service doc JSON; GET /v1/models -> OpenAI-style model list
// - Errors: OpenAI style {error:{message,type,code}}
// - Primary endpoint follows the popular standard (OpenAI / Cohere); root POST = legacy alias.
const err=(status,message)=>Response.json({error:{message,type:status===401?"authentication_error":"invalid_request_error",code:status}},{status});
const authOk=(req,env)=>!!env.API_KEY && (req.headers.get("Authorization")||"")==="Bearer "+env.API_KEY;

const MODEL="@cf/baai/bge-reranker-base";
export default { async fetch(request,env){
  if(!authOk(request,env)) return err(401,"Unauthorized");
  const path=new URL(request.url).pathname;
  if(request.method==="GET"&&path==="/") return Response.json({service:"rerank",standard:"Cohere/Jina rerank",endpoints:{"POST /v1/rerank":{body:{query:"q",documents:["doc1","doc2"],top_n:"optional"},returns:"{results:[{index,relevance_score}]}"}}});
  if(request.method==="GET"&&path==="/v1/models") return Response.json({object:"list",data:[{id:MODEL,object:"model",owned_by:"cloudflare"}]});
  if(request.method!=="POST"||!(path==="/"||path==="/v1/rerank")) return err(404,"Not found. Use POST /v1/rerank");
  const body=await request.json().catch(()=>({}));
  const docs=body.documents??(Array.isArray(body.contexts)?body.contexts.map(c=>typeof c==="string"?c:c.text):null);
  if(!body.query||!Array.isArray(docs)||!docs.length) return err(400,"query and documents required (Cohere format: {query, documents:[...]})");
  const r=await env.AI.run(MODEL,{query:body.query,contexts:docs.map(text=>({text}))});
  let results=(r.response||[]).map(x=>({index:x.id,relevance_score:x.score})).sort((a,b)=>b.relevance_score-a.relevance_score);
  if(body.top_n) results=results.slice(0,body.top_n);
  return Response.json({id:crypto.randomUUID(),model:MODEL,results});
}};
