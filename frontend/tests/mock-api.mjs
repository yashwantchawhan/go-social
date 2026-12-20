// Explicit local test fixture; never use as a real application backend.
import http from 'node:http'
const users=[{id:1,username:'yashwant',email:'yashwant@example.test',is_active:true},{id:2,username:'maya_dev',is_active:true},{id:3,username:'arjun_codes',is_active:true}]
let posts=[
  {id:21,user_id:2,user:users[1],title:'Small interfaces make better Go services',content:'Today I refactored our repository layer to use small, focused interfaces. The tests are much easier to write now.',tags:['golang','architecture'],created_at:new Date().toISOString(),comments:[],comments_count:0,version:1},
  {id:20,user_id:3,user:users[2],title:'What I learned about optimistic locking',content:'A version column makes concurrent updates predictable. Returning a 409 gives the client a chance to refresh and retry.',tags:['postgresql','backend'],created_at:new Date().toISOString(),comments:[],comments_count:0,version:1},
  {id:19,user_id:1,user:users[0],title:'Building our social API in Go',content:'The API now supports pagination, full-text search, and user feeds. Next step: a frontend!',tags:['go','learning'],created_at:new Date().toISOString(),comments:[],comments_count:0,version:1}
]
let next=22,following=new Set([2,3])
const server=http.createServer(async(req,res)=>{
  const url=new URL(req.url,'http://localhost')
  const path=url.pathname.replace(/\/$/,'')
  let body='';for await(const c of req)body+=c
  const data=body?JSON.parse(body):{}
  function send(status,payload){res.writeHead(status,{'Content-Type':'application/json'});res.end(payload===undefined?'':JSON.stringify(payload))}
  function ok(data,status=200){send(status,{data})}
  if(path==='/v1/auth/login'&&req.method==='POST'){
    if(data.email!=='yashwant@example.test'||data.password!=='StrongPassword123!')return send(401,{error:'invalid credentials'})
    return ok({token:'mock-token',token_type:'Bearer',user:users[0]})
  }
  if(path==='/v1/users/me'&&req.method==='GET'){
    return req.headers.authorization==='Bearer mock-token'?ok(users[0]):send(401,{error:'invalid or missing credentials'})
  }
  if(path==='/v1/auth/register'&&req.method==='POST')return ok({id:4,username:data.username,email:data.email,is_active:false},201)
  if(path==='/v1/auth/activate'&&req.method==='POST')return send(204)
  if(req.headers.authorization!=='Bearer mock-token')return send(401,{error:'invalid or missing credentials'})
  const user=path.match(/^\/v1\/users\/(\d+)(?:\/(feed|follow|unfollow))?$/)
  if(user){
    const u=users.find(x=>x.id===Number(user[1]));if(!u)return send(404,{error:'resource not found'})
    if(user[2]==='feed'){
      const search=(url.searchParams.get('search')||'').toLowerCase()
      const filtered=posts.filter(p=>p.user_id===u.id||following.has(p.user_id)).filter(p=>(p.title+' '+p.content).toLowerCase().includes(search))
      const offset=Number(url.searchParams.get('offset')||0),limit=Number(url.searchParams.get('limit')||10)
      return ok(filtered.slice(offset,offset+limit))
    }
    if(user[2]==='follow'){following.add(u.id);return send(204)}
    if(user[2]==='unfollow'){following.delete(u.id);return send(204)}
    return ok(u)
  }
  if(path==='/v1/posts'&&req.method==='POST'){
    const p={...data,id:next++,user_id:1,user:users[0],created_at:new Date().toISOString(),comments:[],comments_count:0,version:1}
    posts.unshift(p);return ok(p,201)
  }
  const post=path.match(/^\/v1\/posts\/(\d+)(?:\/(comments))?$/)
  if(post){
    const p=posts.find(p=>p.id===Number(post[1]));if(!p)return send(404,{error:'resource not found'})
    if(post[2]==='comments'&&req.method==='POST'){
      const c={id:next++,user_id:1,user:users[0],content:data.content,created_at:new Date().toISOString()}
      p.comments.push(c);p.comments_count=p.comments.length;return ok(c,201)
    }
    if(req.method==='PATCH'){Object.assign(p,data);p.version++;return ok(p)}
    if(req.method==='DELETE'){posts=posts.filter(x=>x.id!==p.id);return send(204)}
    return ok(p)
  }
  send(404,{error:'missing mock route'})
})
server.listen(3199,'127.0.0.1',()=>console.log('Local mock API running on 127.0.0.1:3199'))
