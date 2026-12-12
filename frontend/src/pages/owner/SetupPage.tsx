import { useState, type FormEvent } from 'react'
import Alert from '@mui/material/Alert'
import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import Card from '@mui/material/Card'
import CardContent from '@mui/material/CardContent'
import Stack from '@mui/material/Stack'
import TextField from '@mui/material/TextField'
import Typography from '@mui/material/Typography'
import { useNavigate } from 'react-router-dom'
import { RestaurantCard } from '../../components/RestaurantCard'
import { PageHeader } from '../../components/States'
import { useNotify } from '../../context/NotifyContext'
import { useOwnerRestaurant } from '../../layouts/OwnerGate'
import { ownerApi } from '../../services/api'
import { errorMessage } from '../../services/client'

export function SetupPage() {
  const { restaurant, reloadRestaurant } = useOwnerRestaurant()
  const navigate = useNavigate()
  const notify = useNotify()
  const [form, setForm] = useState({
    name: restaurant?.name ?? '',
    cuisine: restaurant?.cuisine ?? '',
    address: restaurant?.address ?? '',
    description: restaurant?.description ?? '',
    image_url: restaurant?.image_url ?? '',
  })
  const [error, setError] = useState<string>()
  const [busy, setBusy] = useState(false)

  const field = (name: keyof typeof form, maxLength: number) => ({
    value: form[name],
    onChange: (event: { target: { value: string } }) => setForm({ ...form, [name]: event.target.value }),
    slotProps: { htmlInput: { maxLength } },
  })

  async function submit(event: FormEvent) {
    event.preventDefault()
    setBusy(true)
    setError(undefined)
    const body = { ...form, image_url: form.image_url.trim() || null }
    try {
      await (restaurant ? ownerApi.updateRestaurant(body) : ownerApi.createRestaurant(body))
      await reloadRestaurant()
      notify(restaurant ? 'Restaurant updated' : 'Restaurant created')
      if (!restaurant) navigate('/owner/menu')
    } catch (caught) {
      setError(errorMessage(caught))
    }
    setBusy(false)
  }

  return (
    <>
      <PageHeader
        title={restaurant ? 'Your restaurant' : 'Set up your restaurant'}
        subtitle={restaurant ? 'Customers see these details.' : 'Add your restaurant before building a menu.'}
      />
      <Box sx={{ display: 'grid', gap: 3, alignItems: 'start', gridTemplateColumns: { xs: '1fr', md: 'minmax(0, 1fr) 320px' } }}>
      <Card variant="outlined">
        <CardContent>
          <Stack component="form" spacing={2} onSubmit={submit}>
            {error && <Alert severity="error">{error}</Alert>}
            <TextField label="Restaurant name" required {...field('name', 120)} />
            <TextField label="Cuisine" required {...field('cuisine', 80)} />
            <TextField label="Address" required {...field('address', 300)} />
            <TextField label="Description" multiline minRows={3} {...field('description', 1000)} />
            <TextField label="Image URL (optional)" type="url" helperText="A direct link to an image" {...field('image_url', 2048)} />
            <Button type="submit" variant="contained" loading={busy} sx={{ alignSelf: 'flex-start' }}>
              {restaurant ? 'Save changes' : 'Create restaurant'}
            </Button>
          </Stack>
        </CardContent>
      </Card>
      <Box sx={{ position: { md: 'sticky' }, top: 88, maxWidth: 320 }}>
        <RestaurantCard name={form.name || 'Restaurant name'} cuisine={form.cuisine || 'Cuisine'}
          address={form.address || 'Address'} description={form.description}
          image_url={form.image_url.trim() || null} />
        <Typography variant="body2" sx={{ color: 'text.secondary', mt: 1, textAlign: 'center' }}>
          Live preview of your card
        </Typography>
      </Box>
      </Box>
    </>
  )
}
