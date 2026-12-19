import test from 'node:test'
import assert from 'node:assert/strict'
import {api,request,ApiError,feedDefaults,serializeFeedQuery,normalizeLogin} from '../src/api.ts'

test('feed filters serialize correctly and include pagination',()=>{
  const params=new URLSearchParams(serializeFeedQuery({...feedDefaults,search:'Go & SQL',offset:10,tags:'go,api',since:'2026-12-01T00:00:00Z'}))
  assert.equal(params.get('search'),'Go & SQL')
  assert.equal(params.get('offset'),'10')
  assert.equal(params.get('limit'),'10')
  assert.equal(params.get('tags'),'go,api')
  assert.equal(params.get('since'),'2026-12-01T00:00:00Z')
  assert.equal(params.has('title'),false)
})
test('login adapter accepts a user object or numeric JWT subject',()=>{
  assert.deepEqual(normalizeLogin({token:'abc',user:{id:2,username:'ana'}}),{token:'abc',id:2,user:{id:2,username:'ana'}})
  const token='header.'+Buffer.from(JSON.stringify({sub:'42'})).toString('base64url')+'.sig'
  assert.equal(normalizeLogin(token).id,42)
  assert.throws(()=>normalizeLogin({}),/must include a token/)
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
