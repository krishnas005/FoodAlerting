import type { ReactNode } from 'react'
import CheckCircleIcon from '@mui/icons-material/CheckCircle'
import NotificationsActiveIcon from '@mui/icons-material/NotificationsActive'
import RemoveShoppingCartIcon from '@mui/icons-material/RemoveShoppingCart'
import RestaurantMenuIcon from '@mui/icons-material/RestaurantMenu'
import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import Card from '@mui/material/Card'
import CardActionArea from '@mui/material/CardActionArea'
import CardContent from '@mui/material/CardContent'
import Skeleton from '@mui/material/Skeleton'
import Typography from '@mui/material/Typography'
import { Link } from 'react-router-dom'
import { ErrorState, PageHeader } from '../../components/States'
import { useAsync } from '../../hooks/useAsync'
import { useOwnerRestaurant } from '../../layouts/OwnerGate'
import { ownerApi } from '../../services/api'
import { cardHover } from '../../services/styles'
import type { Dashboard } from '../../types/api'

const CARDS: { key: keyof Dashboard; label: string; to: string; icon: ReactNode; color: string }[] = [
  { key: 'total_items', label: 'Total menu items', to: '/owner/menu', icon: <RestaurantMenuIcon />, color: 'primary.main' },
  { key: 'available_items', label: 'Available', to: '/owner/menu', icon: <CheckCircleIcon />, color: 'success.main' },
  { key: 'out_of_stock_items', label: 'Out of stock', to: '/owner/menu', icon: <RemoveShoppingCartIcon />, color: 'warning.main' },
  { key: 'active_subscriptions', label: 'Waiting alerts', to: '/owner/demand', icon: <NotificationsActiveIcon />, color: 'info.main' },
]

function TopDemand() {
  const { data: rows } = useAsync(ownerApi.demand)
  if (!rows?.length) return null

  return (
    <Card variant="outlined" sx={{ mt: 3 }}>
      <CardContent>
        <Typography variant="h6" sx={{ mb: 1 }}>Most wanted right now</Typography>
        {rows.slice(0, 3).map((row) => (
          <Box key={row.item_id}
            sx={{ display: 'flex', gap: 2, py: 1.5, borderTop: 1, borderColor: 'divider', justifyContent: 'space-between' }}>
            <Typography noWrap sx={{ minWidth: 0 }}>{row.name}</Typography>
            <Typography sx={{ fontWeight: 600, flexShrink: 0 }}>{row.waiting_customers} waiting</Typography>
          </Box>
        ))}
      </CardContent>
    </Card>
  )
}

export function DashboardPage() {
  const { restaurant } = useOwnerRestaurant()
  const { data, error, reload } = useAsync(ownerApi.dashboard)

  return (
    <>
      <PageHeader title={restaurant?.name ?? 'Dashboard'} subtitle="Overview" tab="Dashboard" />
      {error && <ErrorState message={error} onRetry={reload} />}
      <Box sx={{ display: 'grid', gap: 2, gridTemplateColumns: { xs: '1fr 1fr', md: 'repeat(4, 1fr)' } }}>
        {CARDS.map(({ key, label, to, icon, color }) => (
          <Card key={key} variant="outlined" sx={cardHover}>
            <CardActionArea component={Link} to={to}>
              <CardContent>
                <Box sx={{ color }}>{icon}</Box>
                <Typography variant="h3" data-testid={key}>
                  {data ? data[key] : error ? '-' : <Skeleton width={60} />}
                </Typography>
                <Typography sx={{ color: 'text.secondary' }}>{label}</Typography>
              </CardContent>
            </CardActionArea>
          </Card>
        ))}
      </Box>
      <Box sx={{ display: 'grid', gap: 2, mt: 3, gridTemplateColumns: { xs: '1fr', sm: 'repeat(3, max-content)' } }}>
        <Button component={Link} to="/owner/demand" variant="contained">See customer demand</Button>
        <Button component={Link} to="/owner/menu" variant="outlined">Manage menu</Button>
        <Button component={Link} to="/owner/preview" variant="outlined">View as customer</Button>
      </Box>
      <TopDemand />
    </>
  )
}
