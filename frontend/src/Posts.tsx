import {useEffect,useState,type FormEvent} from 'react'
import {api,errorMessage,ApiError} from './api'
import type {Post,PostPayload,Session} from './types'

export function Avatar({name,id,small=false}:{name?:string;id?:number;small?:boolean}){
  const label=name?.replace(/[_-]/g,' ').split(/\s+/).filter(Boolean).slice(0,2).map(s=>s[0]?.toUpperCase()).join('')||'#'+(id??'?')
  const color=(id??(name||'').split('').reduce((n,c)=>n+c.charCodeAt(0),0))%5
  return <span className={'avatar avatar-'+color+(small?' small':'')} aria-hidden="true">{label}</span>
}
export function formatDate(date?:string){
  if(!date)return ''
  const d=new Date(date)
  if(Number.isNaN(d.getTime()))return ''
  return new Intl.DateTimeFormat(undefined,{month:'short',day:'numeric',year:'numeric',hour:'numeric',minute:'2-digit'}).format(d)
}
export function PostForm({initial,onSubmit,onCancel,submitLabel='Publish post'}:{initial?:Post;onSubmit:(p:PostPayload)=>Promise<void>;onCancel?:()=>void;submitLabel?:string}){
  const [title,setTitle]=useState(initial?.title??'')
  const [content,setContent]=useState(initial?.content??'')
  const [tags,setTags]=useState(initial?.tags?.join(', ')??'')
  const [busy,setBusy]=useState(false)
  const [error,setError]=useState('')
  async function submit(e:FormEvent){
    e.preventDefault();setError('')
    const cleanedTags=tags.split(',').map(s=>s.trim()).filter(Boolean)
    if(!title.trim()||!content.trim()||cleanedTags.length>5||cleanedTags.some(t=>t.length>30)){
      setError('Provide a title and content, with up to 5 tags (30 characters each).');return
    }
    setBusy(true)
    try{await onSubmit({title:title.trim(),content:content.trim(),tags:cleanedTags});if(!initial){setTitle('');setContent('');setTags('')}}
    catch(err){setError(errorMessage(err))}
    finally{setBusy(false)}
  }
  return <form className="post-form" onSubmit={submit}>
    {error&&<div className="notice error" role="alert">{error}</div>}
    <label className="sr-only" htmlFor={initial?'edit-title-'+initial.id:'post-title'}>Post title</label>
    <input id={initial?'edit-title-'+initial.id:'post-title'} required maxLength={100} placeholder="Give your post a title" value={title} onChange={e=>setTitle(e.target.value)}/>
    <label className="sr-only" htmlFor={initial?'edit-content-'+initial.id:'post-content'}>Post content</label>
    <textarea id={initial?'edit-content-'+initial.id:'post-content'} required maxLength={1000} rows={3} placeholder="What are you learning or thinking about?" value={content} onChange={e=>setContent(e.target.value)}/>
    <div className="compose-bottom"><label className="tags-field"><span>Tags</span><input value={tags} onChange={e=>setTags(e.target.value)} placeholder="go, backend, architecture"/></label><div className="button-group">{onCancel&&<button type="button" className="secondary" onClick={onCancel} disabled={busy}>Cancel</button>}<button className="primary" disabled={busy}>{busy?'Saving…':submitLabel}</button></div></div>
  </form>
}

export function PostCard({post,session,onChange,onProfile}:{post:Post;session:Session;onChange:()=>void;onProfile:(id:number)=>void}){
  const [expanded,setExpanded]=useState(false)
  const [detail,setDetail]=useState<Post|null>(null)
  const [loading,setLoading]=useState(false)
  const [comment,setComment]=useState('')
  const [busy,setBusy]=useState(false)
  const [error,setError]=useState('')
  const [editing,setEditing]=useState(false)
  const [refresh,setRefresh]=useState(0)
  const [confirmDelete,setConfirmDelete]=useState(false)
  const name=post.user?.username||`User #${post.user_id}`
  const count=detail?.comments?.length??post.comments_count??post.comments?.length??0
  const owns=post.user_id===session.user.id
  useEffect(()=>{
    if(!expanded)return
    const c=new AbortController()
    setLoading(true);setError('')
    api.post(post.id,session.token,c.signal).then(setDetail).catch(err=>{if(!c.signal.aborted)setError(errorMessage(err))}).finally(()=>{if(!c.signal.aborted)setLoading(false)})
    return ()=>c.abort()
  },[expanded,post.id,session.token,refresh])
  async function submitComment(e:FormEvent){
    e.preventDefault();if(!comment.trim())return
    setBusy(true);setError('')
    try{await api.comment(post.id,comment.trim(),session.token);setComment('');setRefresh(n=>n+1);onChange()}
    catch(err){setError(errorMessage(err))}
    finally{setBusy(false)}
  }
  async function deletePost(){
    setBusy(true);setError('')
    try{await api.deletePost(post.id,session.token);setConfirmDelete(false);onChange()}
    catch(err){setError(errorMessage(err))}
    finally{setBusy(false)}
  }
  return <article className="post-card">
    <div className="post-header">
      <button className="author" onClick={()=>onProfile(post.user_id)}><Avatar name={name} id={post.user_id}/><span><strong>{name}</strong><small>{formatDate(post.created_at)||'Post #'+post.id}</small></span></button>
      {owns&&<div className="button-group"><button className="text-button small-button" onClick={()=>{setEditing(!editing);setConfirmDelete(false)}}>{editing?'Close':'Edit'}</button><button className="text-button danger small-button" onClick={()=>{setConfirmDelete(!confirmDelete);setEditing(false)}}>Delete</button></div>}
    </div>
    {editing?<PostForm initial={post} submitLabel="Save changes" onCancel={()=>setEditing(false)} onSubmit={async p=>{try{await api.updatePost(post.id,p,session.token);setEditing(false);onChange()}catch(err){if(err instanceof ApiError&&err.status===409){onChange();throw new Error('This post changed. Close the editor and reopen it with the latest version.')}throw err}}}/>:<><h2>{post.title}</h2><p className="post-content">{post.content}</p>{!!post.tags?.length&&<div className="tags">{post.tags.map((tag,i)=><span key={i}>#{tag}</span>)}</div>}</>}
    {confirmDelete&&<div className="notice error confirm"><span>Delete this post permanently?</span><button className="secondary" onClick={()=>setConfirmDelete(false)}>Cancel</button><button className="danger-button" disabled={busy} onClick={deletePost}>Delete post</button></div>}
    {error&&!expanded&&<div className="notice error" role="alert">{error}</div>}
    <div className="post-actions"><button className={'text-button '+(expanded?'chosen':'')} onClick={()=>setExpanded(!expanded)} aria-expanded={expanded}><span className="comment-icon" aria-hidden="true"/> {count} {count===1?'comment':'comments'} <span>{expanded?'⌃':'⌄'}</span></button><span className="post-id">Post #{post.id}</span></div>
    {expanded&&<section className="comments">
      {loading&&<p className="muted">Loading conversation…</p>}
      {error&&<div className="notice error" role="alert">{error}<button className="text-button" onClick={()=>setRefresh(n=>n+1)}>Retry</button></div>}
      {!loading&&!error&&!detail?.comments?.length&&<p className="muted">No comments yet. Start the conversation.</p>}
      {detail?.comments?.map(c=><div className="comment" key={c.id}><Avatar name={c.user?.username} id={c.user_id} small/><div><strong>{c.user?.username||'User #'+c.user_id}</strong><small>{formatDate(c.created_at)}</small><p>{c.content}</p></div></div>)}
      <form className="comment-form" onSubmit={submitComment}><Avatar name={session.user.username} id={session.user.id} small/><label className="sr-only" htmlFor={'comment-'+post.id}>Write a comment</label><input id={'comment-'+post.id} required maxLength={1000} value={comment} onChange={e=>setComment(e.target.value)} placeholder="Add to the conversation…"/><button disabled={busy||!comment.trim()} className="primary">{busy?'Sending…':'Send'}</button></form>
    </section>}
  </article>
}
