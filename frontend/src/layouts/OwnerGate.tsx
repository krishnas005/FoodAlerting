import CircularProgress from '@mui/material/CircularProgress'
import Box from '@mui/material/Box'
import { Navigate, Outlet, useOutletContext } from 'react-router-dom'
import { ErrorState } from '../components/States'
import { useAsync } from '../hooks/useAsync'
import { ownerApi } from '../services/api'
import { errorCode } from '../services/client'
import type { Restaurant } from '../types/api'

interface OwnerContext {
  restaurant: Restaurant | null
  reloadRestaurant: () => Promise<void>
}

const loadRestaurant = () =>
  ownerApi.restaurant().catch((error) => {
    if (errorCode(error) === 'restaurant_not_found') return null
    throw error
  })

export function OwnerGate() {
  const { data, error, reload } = useAsync(loadRestaurant)

  if (data === undefined) {
    return error ? (
      <ErrorState message={error} onRetry={reload} />
    ) : (
      <Box sx={{ display: 'grid', placeItems: 'center', py: 8 }}><CircularProgress /></Box>
    )
  }
  const context: OwnerContext = { restaurant: data, reloadRestaurant: reload }
  return <Outlet context={context} />
}

export const useOwnerRestaurant = () => useOutletContext<OwnerContext>()

export function RequireRestaurant() {
  const context = useOwnerRestaurant()
  return context.restaurant ? <Outlet context={context} /> : <Navigate to="/owner/setup" replace />
}
