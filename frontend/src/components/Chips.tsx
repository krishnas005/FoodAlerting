import Chip from '@mui/material/Chip'
import type { FoodType } from '../types/api'

export function AvailabilityChip({ available }: { available: boolean }) {
  return available ? (
    <Chip size="small" color="success" label="Available" />
  ) : (
    <Chip size="small" color="warning" variant="outlined" label="Out of stock" />
  )
}

export function FoodTypeChip({ type }: { type: FoodType }) {
  return type === 'veg' ? (
    <Chip size="small" variant="outlined" color="success" label="Veg" />
  ) : (
    <Chip size="small" variant="outlined" color="error" label="Non-veg" />
  )
}
