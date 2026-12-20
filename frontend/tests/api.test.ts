import test from 'node:test'
import assert from 'node:assert/strict'
import {api,request,ApiError,feedDefaults,serializeFeedQuery,normalizeLogin,onUnauthorized} from '../src/api.ts'

test('feed filters serialize correctly and include pagination',()=>{
  const params=new URLSearchParams(serializeFeedQuery({...feedDefaults,search:'Go & SQL',offset:10,tags:'go,api',since:'2026-12-01T00:00:00Z'}))
  assert.equal(params.get('search'),'Go & SQL')
  assert.equal(params.get('offset'),'10')
  assert.equal(params.get('limit'),'10')
  assert.equal(params.get('tags'),'go,api')
  assert.equal(params.get('since'),'2026-12-01T00:00:00Z')
  assert.equal(params.has('title'),false)
})
test('login adapter validates the actual Go token response',()=>{
  assert.deepEqual(normalizeLogin({token:'abc',token_type:'Bearer',user:{id:2,username:'ana'}}),{token:'abc'})
  assert.throws(()=>normalizeLogin({}),/must include a valid token/)
  assert.throws(()=>normalizeLogin({token:'  '}),/must include a valid token/)
  assert.throws(()=>normalizeLogin({token:'abc',token_type:'Basic'}),/Unsupported/)
})

test('login posts credentials, verifies the JWT through /me and uses its returned identity',async()=>{
  const original=globalThis.fetch
  const calls:{url:string,init?:RequestInit}[]=[]
  const user={id:119,username:'test_user',email:'test@example.test',is_active:true}
  try{
    globalThis.fetch=async(url,init)=>{
      calls.push({url:String(url),init})
      if(String(url)==='/v1/auth/login')return Response.json({data:{token:'test-token',token_type:'Bearer',user:{id:999,username:'not-authoritative'}}})
      assert.equal(String(url),'/v1/users/me')
      assert.equal(new Headers(init?.headers).get('Authorization'),'Bearer test-token')
      return Response.json({data:user})
    }
    assert.deepEqual(await api.login('test@example.test','TestPassword123456!'),{token:'test-token',user})
    assert.equal(calls.length,2)
    assert.equal(calls[0].init?.method,'POST')
    assert.equal(new Headers(calls[0].init?.headers).get('Authorization'),null)
    assert.deepEqual(JSON.parse(String(calls[0].init?.body)),{email:'test@example.test',password:'TestPassword123456!'})
    assert.equal(calls[1].init?.method,'GET')
  }finally{globalThis.fetch=original}
})

test('bad credentials stop login before /me is called',async()=>{
  const original=globalThis.fetch
  let calls=0
  try{
    globalThis.fetch=async()=>{calls++;return Response.json({error:'invalid or missing credentials'},{status:401})}
    await assert.rejects(api.login('test@example.test','wrong'),(e)=>e instanceof ApiError&&e.status===401)
    assert.equal(calls,1)
  }finally{globalThis.fetch=original}
})

test('login fails closed for a rejected JWT or inactive profile',async()=>{
  const original=globalThis.fetch
  const rejectedTokens:string[]=[]
  const unsubscribe=onUnauthorized(token=>rejectedTokens.push(token))
  try{
    globalThis.fetch=async(url)=>String(url).endsWith('/login')
      ? Response.json({data:{token:'test-token',token_type:'Bearer'}})
      : Response.json({error:'invalid or expired token'},{status:401})
    await assert.rejects(api.login('test@example.test','test'),(e)=>e instanceof ApiError&&e.status===401)
    assert.deepEqual(rejectedTokens,['test-token'])
    globalThis.fetch=async(url)=>String(url).endsWith('/login')
      ? Response.json({data:{token:'test-token',token_type:'Bearer'}})
      : Response.json({data:{id:1,username:'inactive',is_active:false}})
    await assert.rejects(api.login('test@example.test','test'),/active user profile/)
  }finally{unsubscribe();globalThis.fetch=original}
})

test('API contracts: envelope, headers, body, errors and 204',async()=>{
  const original=globalThis.fetch
  let called:{url:string,init?:RequestInit}[]=[]
  try{
    globalThis.fetch=async(url,init)=>{
      called.push({url:String(url),init})
      if(String(url).includes('/missing'))return new Response(JSON.stringify({error:'resource not found'}),{status:404})
      if(String(url).includes('/follow')||String(url).includes('/unfollow')||init?.method==='DELETE'||String(url).includes('/activate'))return new Response(null,{status:204})
      return Response.json({data:{id:2,username:'ana'}})
    }
    assert.deepEqual(await request('/v1/users/2',{token:'secret'}),{id:2,username:'ana'})
    assert.equal(new Headers(called.at(-1)?.init?.headers).get('Authorization'),'Bearer secret')
    await api.follow(42,2,'secret')
    assert.equal(called.at(-1)?.url,'/v1/users/42/follow')
    assert.equal(called.at(-1)?.init?.method,'PUT')
    assert.equal(called.at(-1)?.init?.body,'{"user_id":2}')
    await api.unfollow(42,2,'secret')
    assert.equal(called.at(-1)?.url,'/v1/users/42/unfollow')
    await api.comment(7,'Hello','secret')
    assert.equal(called.at(-1)?.url,'/v1/posts/7/comments')
    assert.equal(called.at(-1)?.init?.body,'{"content":"Hello"}')
    await api.createPost({title:'Hi',content:'Body',tags:['go']},'secret')
    assert.equal(called.at(-1)?.url,'/v1/posts/')
    await api.updatePost(7,{title:'Changed'},'secret')
    assert.equal(called.at(-1)?.init?.method,'PATCH')
    assert.equal(await api.deletePost(7,'secret'),undefined)
    assert.equal(await api.activate('token'),undefined)
    await assert.rejects(request('/missing'),(e)=>e instanceof ApiError&&e.status===404&&e.message==='resource not found')
  }finally{globalThis.fetch=original}
})
