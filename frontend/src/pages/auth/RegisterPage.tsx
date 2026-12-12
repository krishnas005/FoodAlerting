import { useState, type FormEvent } from 'react'
import Alert from '@mui/material/Alert'
import Button from '@mui/material/Button'
import Link from '@mui/material/Link'
import MenuItem from '@mui/material/MenuItem'
import Stack from '@mui/material/Stack'
import TextField from '@mui/material/TextField'
import Typography from '@mui/material/Typography'
import { Link as RouterLink, useLocation, useNavigate } from 'react-router-dom'
import { PasswordField } from '../../components/PasswordField'
import { authApi } from '../../services/api'
import { errorMessage } from '../../services/client'
import type { Role } from '../../types/api'
import { AuthCard } from './AuthCard'

export function RegisterPage() {
  const navigate = useNavigate()
  const { state } = useLocation()
  const [form, setForm] = useState({ name: '', email: '', password: '', role: 'customer' as Role })
  const [error, setError] = useState<string>()
  const [busy, setBusy] = useState(false)

  const field = (name: keyof typeof form) => ({
    value: form[name],
    required: true,
    onChange: (event: { target: { value: string } }) => setForm({ ...form, [name]: event.target.value }),
  })

  async function submit(event: FormEvent) {
    event.preventDefault()
    setBusy(true)
    setError(undefined)
    try {
      await authApi.register(form)
      navigate('/login', { state: { ...state, registered: true, email: form.email } })
    } catch (caught) {
      setError(errorMessage(caught))
      setBusy(false)
    }
  }

  return (
    <AuthCard title="Create an account">
      <Stack component="form" spacing={2} onSubmit={submit}>
        {error && <Alert severity="error">{error}</Alert>}
        <TextField label="Full name" autoComplete="name" {...field('name')} />
        <TextField label="Email" type="email" autoComplete="email" {...field('email')} />
        <PasswordField autoComplete="new-password" helperText="At least 8 characters"
          slotProps={{ htmlInput: { minLength: 8 } }} {...field('password')} />
        <TextField label="I am a" select {...field('role')}>
          <MenuItem value="customer">Customer</MenuItem>
          <MenuItem value="owner">Restaurant owner</MenuItem>
        </TextField>
        <Button type="submit" variant="contained" loading={busy}>Register</Button>
        <Typography variant="body2">
          Already registered? <Link component={RouterLink} to="/login" state={state}>Log in</Link>
        </Typography>
      </Stack>
    </AuthCard>
  )
}
