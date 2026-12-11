import { useEffect, useState } from 'react'
import type { SubmitEvent } from 'react'
import { api } from './api.ts'

type Me = { username: string }

export default function App() {
  // undefined while the /api/me check is running, null when logged out
  const [user, setUser] = useState<string | null | undefined>(undefined)

  useEffect(() => {
    api<Me>('/api/me')
      .then((me) => setUser(me.username))
      .catch(() => setUser(null))
  }, [])

  async function logout() {
    await api('/api/logout', { method: 'POST' }).catch(() => {})
    setUser(null)
  }

  if (user === undefined) return null
  if (user === null) return <LoginForm onLogin={setUser} />

  return (
    <>
      <p>
        Logged in as {user} <button onClick={logout}>Log out</button>
      </p>
      <Notes />
    </>
  )
}

type Note = { id: number; title: string; body: string; created_at: string }

function Notes() {
  const [notes, setNotes] = useState<Note[]>([])
  const [title, setTitle] = useState('')
  const [body, setBody] = useState('')
  const [message, setMessage] = useState('')

  async function load() {
    try {
      setNotes(await api<Note[]>('/api/notes'))
    } catch (err) {
      setMessage((err as Error).message)
    }
  }

  useEffect(() => {
    api<Note[]>('/api/notes')
      .then(setNotes)
      .catch((err: Error) => setMessage(err.message))
  }, [])

  async function save(e: SubmitEvent) {
    e.preventDefault()
    try {
      await api('/api/notes', { method: 'POST', body: { title, body } })
      setTitle('')
      setBody('')
      setMessage('')
      load()
    } catch (err) {
      setMessage((err as Error).message)
    }
  }

  async function remove(id: number) {
    try {
      await api(`/api/notes/${id}`, { method: 'DELETE' })
      load()
    } catch (err) {
      setMessage((err as Error).message)
    }
  }

  return (
    <>
      <form onSubmit={save}>
        <h2>New note</h2>
        <p>
          <label>
            Title <input value={title} onChange={(e) => setTitle(e.target.value)} />
          </label>
        </p>
        <p>
          <label>
            Body
            <br />
            <textarea rows={4} cols={40} value={body} onChange={(e) => setBody(e.target.value)} />
          </label>
        </p>
        <p>
          <button type="submit">Save</button>
        </p>
      </form>
      {message && <p>{message}</p>}
      <ul>
        {notes.map((n) => (
          <li key={n.id}>
            {n.title} <button onClick={() => remove(n.id)}>Delete</button>
          </li>
        ))}
      </ul>
    </>
  )
}

function LoginForm({ onLogin }: { onLogin: (username: string) => void }) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [message, setMessage] = useState('')

  async function login(e: SubmitEvent) {
    e.preventDefault()
    try {
      const me = await api<Me>('/api/login', { method: 'POST', body: { username, password } })
      onLogin(me.username)
    } catch (err) {
      setMessage((err as Error).message)
    }
  }

  async function register() {
    try {
      await api('/api/register', { method: 'POST', body: { username, password } })
      setMessage('Registered, now log in')
    } catch (err) {
      setMessage((err as Error).message)
    }
  }

  return (
    <form onSubmit={login}>
      <h1>Notes</h1>
      <p>
        <label>
          Username <input value={username} onChange={(e) => setUsername(e.target.value)} />
        </label>
      </p>
      <p>
        <label>
          Password{' '}
          <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} />
        </label>
      </p>
      <p>
        <button type="submit">Log in</button>{' '}
        <button type="button" onClick={register}>
          Register
        </button>
      </p>
      {message && <p>{message}</p>}
    </form>
  )
}
