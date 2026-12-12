import { useState, type FormEvent } from 'react'
import Alert from '@mui/material/Alert'
import Button from '@mui/material/Button'
import Dialog from '@mui/material/Dialog'
import DialogActions from '@mui/material/DialogActions'
import DialogContent from '@mui/material/DialogContent'
import DialogTitle from '@mui/material/DialogTitle'
import FormControlLabel from '@mui/material/FormControlLabel'
import MenuItem from '@mui/material/MenuItem'
import Stack from '@mui/material/Stack'
import Switch from '@mui/material/Switch'
import TextField from '@mui/material/TextField'
import { FoodImage } from '../../components/FoodImage'
import { ownerApi } from '../../services/api'
import { errorMessage } from '../../services/client'
import type { FoodType, MenuItem as Item } from '../../types/api'

const MAX_RUPEES = 100_000

interface Props {
  item: Item | null
  onClose: () => void
  onSaved: (message: string) => void
}

export function ItemDialog({ item, onClose, onSaved }: Props) {
  const [form, setForm] = useState({
    name: item?.name ?? '',
    description: item?.description ?? '',
    category: item?.category ?? '',
    food_type: item?.food_type ?? ('veg' as FoodType),
    price: item ? String(item.price_paise / 100) : '',
    image_url: item?.image_url ?? '',
  })
  const [available, setAvailable] = useState(true)
  const [error, setError] = useState<string>()
  const [busy, setBusy] = useState(false)

  const field = (name: keyof typeof form) => ({
    value: form[name],
    onChange: (event: { target: { value: string } }) => setForm({ ...form, [name]: event.target.value }),
  })

  async function submit(event: FormEvent) {
    event.preventDefault()
    const price = form.price.trim()
    if (!/^\d+(\.\d{1,2})?$/.test(price) || Number(price) > MAX_RUPEES) {
      setError(`Enter a price from 0 to ${MAX_RUPEES} with at most two decimals.`)
      return
    }
    setBusy(true)
    setError(undefined)
    const body = {
      name: form.name,
      description: form.description,
      category: form.category,
      food_type: form.food_type,
      price_paise: Math.round(Number(price) * 100),
      image_url: form.image_url.trim() || null,
    }
    try {
      if (item) await ownerApi.updateItem(item.id, body)
      else await ownerApi.createItem({ ...body, is_available: available })
      onSaved(item ? 'Item updated' : 'Item added')
    } catch (caught) {
      setError(errorMessage(caught))
      setBusy(false)
    }
  }

  return (
    <Dialog open onClose={busy ? undefined : onClose} maxWidth="sm" fullWidth>
      <form onSubmit={submit}>
        <DialogTitle>{item ? 'Edit item' : 'Add item'}</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ pt: 1 }}>
            {error && <Alert severity="error">{error}</Alert>}
            <TextField label="Name" required autoFocus {...field('name')} slotProps={{ htmlInput: { maxLength: 120 } }} />
            <TextField label="Image URL (optional)" type="url" {...field('image_url')}
              helperText="A direct link to an image. The preview shows whether it works." />
            {form.image_url.trim() && <FoodImage src={form.image_url.trim()} alt={form.name || 'this item'} height={160} />}
            <TextField label="Description" multiline minRows={2} {...field('description')}
              slotProps={{ htmlInput: { maxLength: 1000 } }} />
            <TextField label="Category" required {...field('category')} slotProps={{ htmlInput: { maxLength: 60 } }} />
            <TextField label="Food type" select {...field('food_type')}>
              <MenuItem value="veg">Vegetarian</MenuItem>
              <MenuItem value="non_veg">Non-vegetarian</MenuItem>
            </TextField>
            <TextField label="Price (₹)" required {...field('price')} slotProps={{ htmlInput: { inputMode: 'decimal' } }} />
            {!item && (
              <FormControlLabel
                label="Available now"
                control={<Switch checked={available} onChange={(event) => setAvailable(event.target.checked)} />}
              />
            )}
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={onClose} disabled={busy}>Cancel</Button>
          <Button type="submit" variant="contained" loading={busy}>Save</Button>
        </DialogActions>
      </form>
    </Dialog>
  )
}
