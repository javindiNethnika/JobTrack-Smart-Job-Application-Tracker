import { FormEvent, useCallback, useEffect, useState } from 'react'

type User = { id: number; name: string; email: string }
type Application = {
  id: number
  company: string
  role: string
  status: string
  notes: string
  job_url: string
  applied_at: string
}
type Dashboard = { applications: number; interviews: number; offers: number }
type ToolKey = 'resume' | 'match' | 'skills' | 'assistant' | 'interview' | 'roadmap'

const tools: { key: ToolKey; name: string; description: string }[] = [
  { key: 'resume', name: 'Resume review', description: 'Get clear feedback on your resume.' },
  { key: 'match', name: 'Job match', description: 'Compare your experience with a role.' },
  { key: 'skills', name: 'Skill gaps', description: 'Find the skills to build for your goal.' },
  { key: 'assistant', name: 'Career assistant', description: 'Ask a career question.' },
  { key: 'interview', name: 'Interview practice', description: 'Generate questions or review an answer.' },
  { key: 'roadmap', name: 'Career roadmap', description: 'Plan practical next steps toward a role.' },
]

async function request<T>(path: string, token: string, options: RequestInit = {}): Promise<T> {
  const response = await fetch(path, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: 'Bearer ' + token } : {}),
      ...options.headers,
    },
  })
  if (!response.ok) {
    const body = await response.json().catch(() => ({}))
    throw new Error(body.error || 'Request failed. Please try again.')
  }
  if (response.status === 204) return undefined as T
  return response.json()
}

export default function App() {
  const [token, setToken] = useState(() => localStorage.getItem('careerpilot-token') || '')
  const [user, setUser] = useState<User | null>(() => {
    const saved = localStorage.getItem('careerpilot-user')
    return saved ? JSON.parse(saved) as User : null
  })
  const [page, setPage] = useState<'dashboard' | 'tools'>('dashboard')
  const [authMode, setAuthMode] = useState<'login' | 'register'>('login')
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState(false)
  const [metrics, setMetrics] = useState<Dashboard>({ applications: 0, interviews: 0, offers: 0 })
  const [applications, setApplications] = useState<Application[]>([])
  const [tool, setTool] = useState<ToolKey>('resume')
  const [result, setResult] = useState('')

  const loadDashboard = useCallback(async () => {
    if (!token) return
    try {
      const [summary, items] = await Promise.all([
        request<Dashboard>('/api/dashboard', token),
        request<Application[]>('/api/applications', token),
      ])
      setMetrics(summary)
      setApplications(items || [])
    } catch (error) {
      setNotice(error instanceof Error ? error.message : 'Could not load dashboard')
    }
  }, [token])

  useEffect(() => { void loadDashboard() }, [loadDashboard])

  async function submitAuth(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const data = new FormData(event.currentTarget)
    setBusy(true)
    setNotice('')
    try {
      const response = await request<{ token: string; user: User }>(`/api/auth/${authMode}`, '', {
        method: 'POST',
        body: JSON.stringify({
          name: data.get('name'),
          email: data.get('email'),
          password: data.get('password'),
        }),
      })
      localStorage.setItem('careerpilot-token', response.token)
      localStorage.setItem('careerpilot-user', JSON.stringify(response.user))
      setToken(response.token)
      setUser(response.user)
    } catch (error) {
      setNotice(error instanceof Error ? error.message : 'Unable to sign in')
    } finally {
      setBusy(false)
    }
  }

  async function addApplication(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = event.currentTarget
    const data = new FormData(form)
    setBusy(true)
    try {
      await request('/api/applications', token, {
        method: 'POST',
        body: JSON.stringify({
          company: data.get('company'),
          role: data.get('role'),
          status: data.get('status'),
          job_url: data.get('job_url'),
          notes: data.get('notes'),
        }),
      })
      form.reset()
      setNotice('Application saved.')
      await loadDashboard()
    } catch (error) {
      setNotice(error instanceof Error ? error.message : 'Could not save application')
    } finally {
      setBusy(false)
    }
  }

  async function removeApplication(id: number) {
    try {
      await request(`/api/applications/${id}`, token, { method: 'DELETE' })
      await loadDashboard()
    } catch (error) {
      setNotice(error instanceof Error ? error.message : 'Could not delete application')
    }
  }

  async function submitTool(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const data = new FormData(event.currentTarget)
    const payload: Record<string, string> = {}
    const value = (name: string) => String(data.get(name) || '')
    let path = ''
    switch (tool) {
      case 'resume':
        path = '/api/resume/analyze'
        payload.resume_text = value('resume')
        break
      case 'match':
        path = '/api/jobs/match'
        payload.resume_text = value('resume')
        payload.job_description = value('job')
        break
      case 'skills':
        path = '/api/skills/gaps'
        payload.current_skills = value('skills')
        payload.target_role = value('role')
        break
      case 'assistant':
        path = '/api/assistant'
        payload.message = value('message')
        break
      case 'interview':
        path = '/api/interview'
        payload.role = value('role')
        payload.answer = value('answer')
        break
      case 'roadmap':
        path = '/api/roadmap'
        payload.career_goal = value('goal')
        payload.current_skills = value('skills')
        break
    }
    setBusy(true)
    setNotice('')
    setResult('')
    try {
      const response = await request<{ result: string }>(path, token, {
        method: 'POST',
        body: JSON.stringify(payload),
      })
      setResult(response.result)
    } catch (error) {
      setNotice(error instanceof Error ? error.message : 'AI request failed')
    } finally {
      setBusy(false)
    }
  }

  function signOut() {
    localStorage.removeItem('careerpilot-token')
    localStorage.removeItem('careerpilot-user')
    setToken('')
    setUser(null)
  }

  if (!token) {
    return (
      <main className="auth-page">
        <section className="auth-card">
          <div className="brand-mark">✦</div>
          <p className="eyebrow">YOUR NEXT CHAPTER STARTS HERE</p>
          <h1>CareerPilot <span>AI</span></h1>
          <p className="muted">A thoughtful co-pilot for your career journey.</p>
          <div className="tabs">
            <button className={authMode === 'login' ? 'active' : ''} onClick={() => setAuthMode('login')}>Sign in</button>
            <button className={authMode === 'register' ? 'active' : ''} onClick={() => setAuthMode('register')}>Create account</button>
          </div>
          <form onSubmit={submitAuth} className="stack">
            {authMode === 'register' && <label>Your name<input name="name" required autoComplete="name" /></label>}
            <label>Email address<input name="email" type="email" required autoComplete="email" /></label>
            <label>Password<input name="password" type="password" required minLength={8} autoComplete={authMode === 'login' ? 'current-password' : 'new-password'} /></label>
            <button className="primary-button" disabled={busy}>{busy ? 'Please wait…' : authMode === 'login' ? 'Sign in' : 'Create your account'}</button>
          </form>
          {notice && <p className="notice" role="alert">{notice}</p>}
          <p className="fine-print">Your workspace is private to your account.</p>
        </section>
      </main>
    )
  }

  const selectedTool = tools.find(item => item.key === tool)!
  return (
    <div className="app-shell">
      <aside className="sidebar">
        <a className="wordmark" href="#" onClick={event => { event.preventDefault(); setPage('dashboard') }}><span className="brand-mark small">✦</span> CareerPilot</a>
        <p className="side-label">WORKSPACE</p>
        <button className={`nav-item ${page === 'dashboard' ? 'selected' : ''}`} onClick={() => setPage('dashboard')}><span>◫</span> Overview</button>
        <button className={`nav-item ${page === 'tools' ? 'selected' : ''}`} onClick={() => setPage('tools')}><span>✧</span> AI career tools</button>
        <div className="sidebar-bottom">
          <div className="profile"><div className="avatar">{user?.name?.slice(0, 1).toUpperCase() || 'C'}</div><div><strong>{user?.name}</strong><small>Career explorer</small></div></div>
          <button className="signout" onClick={signOut}>Sign out</button>
        </div>
      </aside>
      <main className="main-content">
        <header className="topbar"><span>Career workspace</span><span className="status-pill"><i /> AI assistant ready</span></header>
        {notice && <div className="notice banner" role="status">{notice}<button onClick={() => setNotice('')} aria-label="Dismiss">×</button></div>}
        {page === 'dashboard' ? (
          <section className="content">
            <div className="welcome-row">
              <div><p className="eyebrow">YOUR CAREER, IN MOTION</p><h1>Good to see you, {user?.name?.split(' ')[0]}.</h1><p className="muted">Small steps today can lead to your next big opportunity.</p></div>
              <button className="primary-button compact" onClick={() => setPage('tools')}>Explore AI tools <span>→</span></button>
            </div>
            <div className="metric-grid">
              <Metric label="Applications" value={metrics.applications} icon="↗" />
              <Metric label="Interviews" value={metrics.interviews} icon="◉" />
              <Metric label="Offers" value={metrics.offers} icon="✦" />
            </div>
            <div className="dashboard-grid">
              <section className="panel application-panel">
                <div className="panel-heading"><div><h2>Application tracker</h2><p>Keep your job search organized.</p></div><span className="count-badge">{applications.length}</span></div>
                <form className="application-form" onSubmit={addApplication}>
                  <label>Company<input name="company" required placeholder="e.g. Northstar Labs" /></label>
                  <label>Role<input name="role" required placeholder="e.g. Product Designer" /></label>
                  <label>Status<select name="status"><option>Applied</option><option>Interview</option><option>Offer</option><option>Rejected</option></select></label>
                  <input name="job_url" type="url" aria-label="Job posting link" placeholder="Job posting link (optional)" />
                  <input name="notes" aria-label="Notes" placeholder="Add a note (optional)" />
                  <button className="primary-button" disabled={busy}>+ Add application</button>
                </form>
                <div className="application-list">
                  {applications.length === 0 ? <p className="empty-state">No applications yet. Add your first one above.</p> : applications.map(item => (
                    <article className="application-row" key={item.id}>
                      <div className="company-icon">{item.company.slice(0, 1).toUpperCase()}</div>
                      <div className="application-info"><strong>{item.role}</strong><span>{item.company} · {new Date(item.applied_at).toLocaleDateString()}</span></div>
                      <span className={`application-status ${item.status.toLowerCase()}`}>{item.status}</span>
                      <button className="delete-button" onClick={() => void removeApplication(item.id)} aria-label={`Remove ${item.company} application`}>×</button>
                    </article>
                  ))}
                </div>
              </section>
              <section className="panel tools-panel">
                <div className="panel-heading"><div><h2>Your career toolkit</h2><p>AI-powered support for your next move.</p></div></div>
                <div className="tool-list">
                  {tools.map((item, index) => <button key={item.key} className="tool-link" onClick={() => { setTool(item.key); setPage('tools') }}>
                    <span className={`tool-icon tone-${index}`}>{['▤', '⌕', '⌁', '✧', '◉', '⌖'][index]}</span>
                    <span><strong>{item.name}</strong><small>{item.description}</small></span><b>→</b>
                  </button>)}
                </div>
              </section>
            </div>
          </section>
        ) : (
          <section className="content tool-content">
            <p className="eyebrow">CAREER INTELLIGENCE</p><h1>Make your next move with confidence.</h1><p className="muted">Choose a tool and get personalized guidance from your local AI assistant.</p>
            <div className="tool-workspace">
              <nav className="tool-selector" aria-label="Career tools">
                {tools.map((item, index) => <button key={item.key} className={tool === item.key ? 'chosen' : ''} onClick={() => { setTool(item.key); setResult('') }}>
                  <span className={`tool-icon tone-${index}`}>{['▤', '⌕', '⌁', '✧', '◉', '⌖'][index]}</span><span><strong>{item.name}</strong><small>{item.description}</small></span>
                </button>)}
              </nav>
              <section className="panel tool-form-panel">
                <div className="panel-heading"><div><h2>{selectedTool.name}</h2><p>{selectedTool.description}</p></div></div>
                <form className="stack" onSubmit={submitTool}>
                  {(tool === 'resume' || tool === 'match') && <label>Resume text<textarea name="resume" required rows={7} placeholder="Paste the text from your resume…" /></label>}
                  {tool === 'match' && <label>Job description<textarea name="job" required rows={6} placeholder="Paste the job description…" /></label>}
                  {tool === 'skills' && <><label>Target role<input name="role" required placeholder="e.g. Senior data analyst" /></label><label>Your current skills<textarea name="skills" required rows={4} placeholder="List your skills, experience, and tools…" /></label></>}
                  {tool === 'assistant' && <label>Your question<textarea name="message" required rows={5} placeholder="What would you like career guidance on?" /></label>}
                  {tool === 'interview' && <><label>Interview role<input name="role" required placeholder="e.g. Backend engineer" /></label><label>Your answer <span className="optional">(optional — leave blank for a question)</span><textarea name="answer" rows={5} placeholder="Paste an answer to get feedback…" /></label></>}
                  {tool === 'roadmap' && <><label>Career goal<input name="goal" required placeholder="e.g. Become a machine learning engineer" /></label><label>Your current skills <span className="optional">(optional)</span><textarea name="skills" rows={4} placeholder="What do you already know?" /></label></>}
                  <button className="primary-button" disabled={busy}>{busy ? 'Thinking…' : 'Generate guidance'} <span>→</span></button>
                </form>
                {result && <div className="result-card"><h3>CareerPilot's guidance</h3><div>{result}</div></div>}
                <p className="fine-print">AI suggestions can be imperfect. Review recommendations and verify external resources.</p>
              </section>
            </div>
          </section>
        )}
      </main>
    </div>
  )
}

function Metric({ label, value, icon }: { label: string; value: number; icon: string }) {
  return <article className="metric-card"><div className="metric-icon">{icon}</div><span>{label}</span><strong>{value}</strong></article>
}
