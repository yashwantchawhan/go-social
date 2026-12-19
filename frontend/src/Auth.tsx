import { useState, useEffect, type FormEvent } from 'react'
import { api, errorMessage } from './api'
import type { Session } from './types'

export function Brand() {
  return <div className="brand"><span className="brand-mark" aria-hidden="true"><i/><i/><i/></span><span>go<span className="brand-accent">social.</span></span></div>
}
const devEnabled = import.meta.env.VITE_ALLOW_DEV_USER === 'true' && import.meta.env.DEV

export function Auth({onLogin}: {onLogin:(session:Session)=>void}) {
  const [mode,setMode] = useState<'login'|'register'>('login')
  const [username,setUsername] = useState('')
  const [email,setEmail] = useState('')
  const [password,setPassword] = useState('')
  const [showPassword,setShowPassword] = useState(false)
  const [busy,setBusy] = useState(false)
  const [notice,setNotice] = useState('')
  const [error,setError] = useState('')
  const [devId,setDevId] = useState('1')
  function switchMode(next:typeof mode) {
    setMode(next);setError('');setNotice('');setPassword('')
  }
  async function submit(e:FormEvent) {
    e.preventDefault();setError('');setNotice('')
    if (mode === 'register' && (username.trim().length < 3 || Array.from(password).length < 15 || new TextEncoder().encode(password).length > 72)) {
      setError('Use a username of at least 3 characters and a password of at least 15 characters (maximum 72 bytes).');return
    }
    setBusy(true)
    try {
      if (mode === 'register') {
        const user=await api.register({username:username.trim(),email:email.trim().toLowerCase(),password})
        setMode('login');setPassword('')
        setNotice(user?.is_active ? 'Account created. You can sign in now.' : 'Account created! Check your email for the activation link before signing in.')
      } else onLogin(await api.login(email.trim().toLowerCase(),password))
    } catch (err) {setError(errorMessage(err))}
    finally {setBusy(false)}
  }
  async function enterDev(e:FormEvent) {
    e.preventDefault();setError('');setBusy(true)
    try {
      const id=Number(devId)
      if (!Number.isSafeInteger(id)||id<1) throw new Error('Enter a valid positive user ID.')
      onLogin({user:await api.profile(id),development:true})
    } catch (err) {setError(errorMessage(err))}
    finally {setBusy(false)}
  }
  return <main className="auth-shell">
    <section className="auth-intro">
      <Brand/>
      <div className="intro-content">
        <span className="intro-label"><span className="live-dot"/> A community built with Go</span>
        <h1>Good ideas<br/>bring us<br/><em>together.</em></h1>
        <p>Share what you're learning, meet people who inspire you, and keep the conversation going.</p>
        <div className="intro-graphic" aria-hidden="true">
          <div className="orbit orbit-one"/><div className="orbit orbit-two"/>
          <span className="orb orb-one">Go</span><span className="orb orb-two">✳</span><span className="orb orb-three">↗</span>
          <div className="orbit-center"><span>g.</span></div>
        </div>
      </div>
      <span className="intro-footer">GO PRACTICE SOCIAL</span>
    </section>
    <section className="auth-panel">
      <div className="auth-form-wrap">
        <div className="mobile-brand"><Brand/></div>
        <div className="auth-tabs" role="group" aria-label="Account action">
          <button disabled={busy} className={mode==='login'?'active':''} onClick={()=>switchMode('login')}>Sign in</button>
          <button disabled={busy} className={mode==='register'?'active':''} onClick={()=>switchMode('register')}>Create account</button>
        </div>
        <h2>{mode==='login'?'Welcome back.':'Join the community.'}</h2>
        <p className="muted">{mode==='login'?'Sign in to see what’s happening in your feed.':'Create your account and verify your email to get started.'}</p>
        {notice&&<div role="status" className="notice success">{notice}</div>}
        {error&&<div role="alert" className="notice error">{error}</div>}
        <form onSubmit={submit} className="auth-form">
          {mode==='register'&&<label>Username<input autoComplete="username" required minLength={3} maxLength={100} value={username} onChange={e=>setUsername(e.target.value)} placeholder="your_username"/></label>}
          <label>Email address<input type="email" autoComplete="email" required maxLength={255} value={email} onChange={e=>setEmail(e.target.value)} placeholder="you@example.com"/></label>
          <label>Password
            <div className="password-field"><input required type={showPassword?'text':'password'} autoComplete={mode==='register'?'new-password':'current-password'} value={password} onChange={e=>setPassword(e.target.value)} placeholder={mode==='register'?'At least 15 characters':'Enter your password'}/><button type="button" className="text-button" onClick={()=>setShowPassword(!showPassword)}>{showPassword?'Hide':'Show'}</button></div>
          </label>
          <button className="primary wide" disabled={busy}>{busy?'Please wait…':mode==='login'?'Sign in':'Create account'} <span aria-hidden="true">→</span></button>
        </form>
        {devEnabled&&<details className="dev-panel"><summary>Local development access (no authentication)</summary><p>Only for testing an unprotected API. Do not enable in production.</p><form className="inline-form" onSubmit={enterDev}><label>User ID<input type="number" min="1" required value={devId} onChange={e=>setDevId(e.target.value)}/></label><button className="secondary" disabled={busy}>Open feed</button></form></details>}
      </div>
      <footer>Go Social <span>·</span> Built for learning and sharing.</footer>
    </section>
  </main>
}

const originalActivationToken = new URLSearchParams(location.search).get('token') ?? ''
export function Activation() {
  const [token]=useState(originalActivationToken)
  const [busy,setBusy]=useState(false)
  const [done,setDone]=useState(false)
  const [error,setError]=useState('')
  useEffect(()=>{history.replaceState(null,'',location.pathname)},[])
  async function activate() {
    if (!/^[a-fA-F0-9]{64}$/.test(token)) {setError('This activation link is missing or invalid.');return}
    setBusy(true);setError('')
    try{await api.activate(token);setDone(true)}catch(err){setError(errorMessage(err))}
    finally{setBusy(false)}
  }
  return <main className="activation-shell"><section className="activation-card"><Brand/><span className="activation-icon" aria-hidden="true">{done?'✓':'✉'}</span><h1>{done?'You’re all set.':'Verify your email'}</h1><p className="muted">{done?'Your account is active. Sign in to join the conversation.':'Confirm your account to complete your registration.'}</p>{error&&<div role="alert" className="notice error">{error}</div>}{done?<a href="/" className="primary wide">Continue to sign in →</a>:<button className="primary wide" disabled={busy||!token} onClick={activate}>{busy?'Activating…':'Activate my account'}</button>}{!token&&!done&&<p className="muted">Open the original activation link from your email.</p>}<a href="/">Back to sign in</a></section></main>
}
