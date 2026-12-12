import { useState, type FormEvent } from 'react'
import Alert from '@mui/material/Alert'
import Button from '@mui/material/Button'
import Link from '@mui/material/Link'
import Stack from '@mui/material/Stack'
import TextField from '@mui/material/TextField'
import Typography from '@mui/material/Typography'
import { Navigate, Link as RouterLink, useLocation } from 'react-router-dom'
import { PasswordField } from '../../components/PasswordField'
import { useAuth } from '../../context/AuthContext'
import { errorMessage } from '../../services/client'
import { afterLogin } from '../../services/routes'
import { AuthCard } from './AuthCard'

export function LoginPage() {
  const { user, login, sessionExpired } = useAuth()
  const { state } = useLocation()
  const [email, setEmail] = useState<string>(state?.email ?? '')
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string>()
  const [busy, setBusy] = useState(false)

  if (user) return <Navigate to={afterLogin(user.role, state?.from)} replace />

  async function submit(event: FormEvent) {
    event.preventDefault()
    setBusy(true)
    setError(undefined)
    try {
      await login(email, password)
    } catch (caught) {
      setError(errorMessage(caught))
      setBusy(false)
    }
  }

  return (
    <AuthCard title="Log in">
      <Stack component="form" spacing={2} onSubmit={submit}>
        {state?.registered && <Alert severity="success">Account created. Log in to continue.</Alert>}
        {sessionExpired && <Alert severity="info">Your session expired. Please log in again.</Alert>}
        {error && <Alert severity="error">{error}</Alert>}
        <TextField label="Email" type="email" autoComplete="email" required value={email}
          onChange={(event) => setEmail(event.target.value)} />
        <PasswordField autoComplete="current-password" required value={password}
          onChange={(event) => setPassword(event.target.value)} />
        <Button type="submit" variant="contained" loading={busy}>Log in</Button>
        <Typography variant="body2">
          New here? <Link component={RouterLink} to="/register" state={state}>Create an account</Link>
        </Typography>
      </Stack>
    </AuthCard>
  )
}
