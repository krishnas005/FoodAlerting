import { useCallback } from 'react'
import EditIcon from '@mui/icons-material/Edit'
import Alert from '@mui/material/Alert'
import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import Typography from '@mui/material/Typography'
import { Link } from 'react-router-dom'
import { MenuBrowser } from '../../components/MenuBrowser'
import { RestaurantBanner } from '../../components/RestaurantBanner'
import { RestaurantCard } from '../../components/RestaurantCard'
import { CardGridSkeleton, ErrorState, PageHeader } from '../../components/States'
import { useAsync } from '../../hooks/useAsync'
import { useOwnerRestaurant } from '../../layouts/OwnerGate'
import { publicApi } from '../../services/api'

export function PreviewPage() {
  const restaurant = useOwnerRestaurant().restaurant!
  const load = useCallback(() => publicApi.menu(restaurant.id), [restaurant.id])
  const { data: menu, error, reload } = useAsync(load)

  return (
    <>
      <PageHeader title="Customer view" subtitle="This is how customers see your restaurant."
        action={<Button component={Link} to="/owner/setup" variant="outlined" startIcon={<EditIcon />}>Edit details</Button>} />

      <Typography variant="h6" sx={{ mb: 1 }}>In the restaurant list</Typography>
      <Box sx={{ maxWidth: 320, mb: 4 }}>
        <RestaurantCard {...restaurant} />
      </Box>

      <Typography variant="h6" sx={{ mb: 1 }}>Your menu page</Typography>
      <RestaurantBanner restaurant={restaurant} />
      <Alert severity="info" sx={{ mb: 2 }}>Preview only: the alert buttons work for customers.</Alert>
      {error && <ErrorState message={error} onRetry={reload} />}
      {!menu && !error && <CardGridSkeleton height={300} />}
      {menu && (
        <MenuBrowser items={menu}
          renderAction={() => <Button fullWidth variant="contained" disabled>Notify me when available</Button>} />
      )}
    </>
  )
}
