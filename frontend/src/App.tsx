import {useEffect,useState,type FormEvent} from 'react'
import {Auth,Activation,Brand} from './Auth'
import {api,errorMessage,feedDefaults,onUnauthorized} from './api'
import {Avatar,PostCard,PostForm,formatDate} from './Posts'
import type {FeedQuery,Post,Session,User} from './types'

type View='feed'|'people'|'profile'

function ProfileCard({user,session,onFollow}:{user:User;session:Session;onFollow:()=>void}){
  const [status,setStatus]=useState('')
  const [error,setError]=useState('')
  const [busy,setBusy]=useState(false)
  const self=user.id===session.user.id
  async function toggle(follow:boolean){
    setBusy(true);setError('');setStatus('')
    try{
      await (follow?api.follow:api.unfollow)(user.id,session.user.id,session.token)
      setStatus(follow?'Follow request completed.':'Unfollow request completed.');onFollow()
    }catch(err){setError(errorMessage(err))}
    finally{setBusy(false)}
  }
  return <article className="panel profile-card">
    <div className="profile-top"><Avatar name={user.username} id={user.id}/><div><h2>{user.username}</h2><p className="muted">User #{user.id}{self?' · You':''}</p></div></div>
    {self&&user.email&&<p><strong>Email:</strong> {user.email}</p>}
    {user.created_at&&<p className="muted">Joined {formatDate(user.created_at)}</p>}
    {!self&&<><div className="button-group"><button className="primary" disabled={busy} onClick={()=>toggle(true)}>Follow</button><button className="secondary" disabled={busy} onClick={()=>toggle(false)}>Unfollow</button></div><p className="muted fine">Current follow status is not provided by the existing API.</p></>}
    {status&&<div className="notice success" role="status">{status}</div>}{error&&<div className="notice error" role="alert">{error}</div>}
  </article>
}
function People({session,selected,onSelected,onFollow,suggestions}:{session:Session;selected:number|null;onSelected:(id:number)=>void;onFollow:()=>void;suggestions:User[]}){
  const [id,setId]=useState(selected?String(selected):'')
  const [user,setUser]=useState<User|null>(null)
  const [error,setError]=useState('')
  const [loading,setLoading]=useState(false)
  const [retry,setRetry]=useState(0)
  useEffect(()=>{
    if(!selected){setUser(null);setError('');setId('');setLoading(false);return}
    setId(String(selected));setLoading(true);setError('');setUser(null)
    const c=new AbortController()
    api.profile(selected,session.token,c.signal).then(setUser).catch(err=>{if(!c.signal.aborted)setError(errorMessage(err))}).finally(()=>{if(!c.signal.aborted)setLoading(false)})
    return ()=>c.abort()
  },[selected,retry,session.token])
  function search(e:FormEvent){
    e.preventDefault()
    const n=Number(id)
    if(!Number.isSafeInteger(n)||n<=0){setError('Enter a valid positive user ID.');return}
    if(n===selected)setRetry(v=>v+1)
    else onSelected(n)
  }
  return <><header className="page-heading"><div><h1>People</h1><p>Find a profile and manage who you follow.</p></div></header>
    <section className="panel"><form className="inline-form" onSubmit={search}><label>Find by user ID<input type="number" required min="1" value={id} onChange={e=>setId(e.target.value)} placeholder="e.g. 2"/></label><button className="primary" disabled={loading}>Find user</button></form></section>
    {loading&&<div className="panel muted">Finding user…</div>}{error&&<div className="notice error" role="alert">{error}</div>}
    {user&&<ProfileCard key={user.id} user={user} session={session} onFollow={onFollow}/>}
    {!!suggestions.length&&<section className="panel"><h2 className="section-heading">People from your feed</h2>{suggestions.map(u=><button key={u.id} className="person-row" onClick={()=>onSelected(u.id)}><Avatar id={u.id} name={u.username} small/><span><strong>{u.username}</strong><small>User #{u.id}</small></span><span className="person-arrow">→</span></button>)}</section>}
  </>
}
function localDateInput(value:string){
  if(!value)return ''
  const d=new Date(value)
  if(Number.isNaN(d.getTime()))return ''
  return new Date(d.getTime()-d.getTimezoneOffset()*60000).toISOString().slice(0,16)
}
function FeedFilters({query,onSearch}:{query:FeedQuery;onSearch:(q:FeedQuery)=>void}){
  const [draft,setDraft]=useState(query)
  const [advanced,setAdvanced]=useState(false)
  const [error,setError]=useState('')
  const [since,setSince]=useState(localDateInput(query.since))
  const [until,setUntil]=useState(localDateInput(query.until))
  function submit(e:FormEvent){
    e.preventDefault();setError('')
    if(since&&until&&new Date(since)>new Date(until)){setError('Start date must be before end date.');return}
    onSearch({...draft,offset:0,since:since?new Date(since).toISOString():'',until:until?new Date(until).toISOString():''})
  }
  function reset(){setDraft(feedDefaults);setSince('');setUntil('');setError('');onSearch({...feedDefaults})}
  return <form className="filter-panel" onSubmit={submit}>
    <div className="filter-main"><label className="search-field"><span className="search-icon" aria-hidden="true"/><span className="sr-only">Search feed</span><input placeholder="Search titles or content…" value={draft.search} onChange={e=>setDraft({...draft,search:e.target.value})}/></label><button className="secondary" type="button" aria-expanded={advanced} onClick={()=>setAdvanced(!advanced)}>Filters {advanced?'−':'+'}</button><button className="primary" type="submit">Search</button></div>
    {advanced&&<div className="advanced-filters">
      <label>Title<input value={draft.title} onChange={e=>setDraft({...draft,title:e.target.value})}/></label>
      <label>Content<input value={draft.content} onChange={e=>setDraft({...draft,content:e.target.value})}/></label>
      <label>Tags (comma separated)<input value={draft.tags} onChange={e=>setDraft({...draft,tags:e.target.value})}/></label>
      <label>Sort<select value={draft.sort} onChange={e=>setDraft({...draft,sort:e.target.value as FeedQuery['sort']})}><option value="desc">Newest first</option><option value="asc">Oldest first</option></select></label>
      <label>Since<input type="datetime-local" value={since} onChange={e=>setSince(e.target.value)}/></label>
      <label>Until<input type="datetime-local" value={until} onChange={e=>setUntil(e.target.value)}/></label>
      <label>Page size<select value={draft.limit} onChange={e=>setDraft({...draft,limit:Number(e.target.value)})}>{[5,10,20].map(n=><option key={n}>{n}</option>)}</select></label>
      <button type="button" className="text-button reset-button" onClick={reset}>Clear all filters</button>
    </div>}
    {error&&<p role="alert" className="notice error">{error}</p>}
  </form>
}
function Social({session,onLogout}:{session:Session;onLogout:()=>void}){
  const [view,setView]=useState<View>('feed')
  const [selected,setSelected]=useState<number|null>(null)
  const [posts,setPosts]=useState<Post[]>([])
  const [query,setQuery]=useState<FeedQuery>({...feedDefaults})
  const [loading,setLoading]=useState(true)
  const [error,setError]=useState('')
  const [revision,setRevision]=useState(0)
  const [notice,setNotice]=useState('')
  const refresh=()=>setRevision(n=>n+1)
  useEffect(()=>{
    const c=new AbortController()
    setLoading(true);setError('')
    api.feed(session.user.id,query,session.token,c.signal).then(p=>{if(!Array.isArray(p))throw new Error('Feed response must contain an array of posts. Check the API contract.');setPosts(p)}).catch(err=>{if(!c.signal.aborted){setPosts([]);setError(errorMessage(err))}}).finally(()=>{if(!c.signal.aborted)setLoading(false)})
    return ()=>c.abort()
  },[session.user.id,session.token,query,revision])
  const suggestions=Array.from(new Map(posts.filter(p=>p.user_id!==session.user.id).map(p=>[p.user_id,{id:p.user_id,username:p.user?.username||'User #'+p.user_id}])).values()).slice(0,6)
  function openProfile(id:number){setSelected(id);setView(id===session.user.id?'profile':'people')}
  function compose(){setView('feed');setTimeout(()=>document.getElementById('post-title')?.focus(),100)}
  function navigate(next:View){setView(next);if(next==='people')setSelected(null)}
  return <div className="app-shell">
    <aside className="sidebar"><Brand/><div className="nav-label">WORKSPACE</div><nav aria-label="Main navigation">
      <button className={view==='feed'?'nav-active':''} onClick={()=>navigate('feed')}><span className="nav-mark">⌂</span> Home feed</button>
      <button className={view==='people'?'nav-active':''} onClick={()=>navigate('people')}><span className="nav-mark">◎</span> People</button>
      <button className={view==='profile'?'nav-active':''} onClick={()=>navigate('profile')}><span className="nav-mark">◉</span> My profile</button>
    </nav><button className="primary new-post" onClick={compose}>＋ New post</button>
    <div className="sidebar-bottom"><div className="current-user"><Avatar name={session.user.username} id={session.user.id}/><span><strong>{session.user.username}</strong><small>User #{session.user.id}</small></span></div><button className="secondary wide" onClick={onLogout}>Sign out</button></div></aside>
    <div className="main-layout">
      <main className="main-content">
        {view==='feed'&&<>
          <header className="page-heading"><div><h1>Home feed<span className="heading-period">.</span></h1><p>See what's new from your community.</p></div><button onClick={refresh} className="secondary" disabled={loading}>↻ Refresh</button></header>
          <div className="panel compose-panel"><div className="compose-heading"><Avatar name={session.user.username} id={session.user.id}/><div><h2>Share something</h2><p className="muted">Start a conversation.</p></div></div>
          {notice&&<div className="notice success" role="status">{notice}</div>}
          <PostForm onSubmit={async payload=>{setNotice('');await api.createPost(payload,session.token);setNotice('Post published.');setQuery(q=>({...q,offset:0}));refresh()}}/>
          </div>
          <FeedFilters query={query} onSearch={setQuery}/>
          <div className="feed-heading"><h2>Latest posts</h2><span>{posts.length?query.offset+1+'–'+(query.offset+posts.length):'0 posts'} · {query.sort==='asc'?'Oldest first':'Newest first'}</span></div>
          {loading&&<div className="panel muted" role="status">Loading feed…</div>}
          {error&&<div className="notice error" role="alert">{error}<button className="text-button" onClick={refresh}>Retry</button></div>}
          {!loading&&!error&&posts.length===0&&<div className="panel empty-state"><h2>No posts to show</h2><p>Try another search, follow someone, or share your first post.</p><button className="secondary" onClick={()=>navigate('people')}>Find people</button></div>}
          {posts.map(p=><PostCard key={p.id} post={p} session={session} onChange={refresh} onProfile={openProfile}/>)}
          <div className="pagination"><button className="secondary" disabled={query.offset===0||loading} onClick={()=>setQuery(q=>({...q,offset:Math.max(0,q.offset-q.limit)}))}>← Previous</button><span>Page {Math.floor(query.offset/query.limit)+1}</span><button className="secondary" disabled={posts.length<query.limit||loading} onClick={()=>setQuery(q=>({...q,offset:q.offset+q.limit}))}>Next →</button></div>
        </>}
        {view==='people'&&<People session={session} selected={selected} onSelected={setSelected} onFollow={refresh} suggestions={suggestions}/>}
        {view==='profile'&&<><header className="page-heading"><div><h1>My profile</h1><p>Manage your presence in the community.</p></div></header><ProfileCard user={session.user} session={session} onFollow={refresh}/></>}
      </main>
      <aside className="right-rail">
        <section className="rail-card"><h2>People in your feed</h2>{suggestions.length? suggestions.slice(0,4).map(u=><button key={u.id} className="person-row" onClick={()=>openProfile(u.id)}><Avatar name={u.username} id={u.id} small/><span><strong>{u.username}</strong><small>User #{u.id}</small></span><span className="person-arrow">→</span></button>):<p className="muted">Profiles appear here as your feed grows.</p>}<button className="text-button rail-link" onClick={()=>navigate('people')}>Find a user →</button></section>
        <section className="rail-card info-card"><span className="live-dot"/><h2>Go Practice Social</h2><p>Your learning community, powered by a Go REST API.</p></section>
      </aside>
    </div>
  </div>
}
export function App(){
  const [session,setSession]=useState<Session|null>(null)
  const [authNotice,setAuthNotice]=useState('')
  useEffect(()=>{
    if(!session)return
    return onUnauthorized(token=>{
      if(token!==session.token)return
      setAuthNotice('Your session is no longer valid. Please sign in again.')
      setSession(current=>current?.token===token?null:current)
    })
  },[session])
  if(location.pathname==='/activate')return <Activation/>
  return session
    ? <Social key={session.user.id} session={session} onLogout={()=>{setAuthNotice('');setSession(null)}}/>
    : <Auth initialNotice={authNotice} onLogin={next=>{setAuthNotice('');setSession(next)}}/>
}
