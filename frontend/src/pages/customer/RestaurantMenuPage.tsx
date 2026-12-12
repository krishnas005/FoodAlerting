import { useCallback, useState } from 'react'
import ArrowBackIcon from '@mui/icons-material/ArrowBack'
import NotificationsActiveIcon from '@mui/icons-material/NotificationsActive'
import Button from '@mui/material/Button'
import { Link, useParams } from 'react-router-dom'
import { MenuBrowser } from '../../components/MenuBrowser'
import { RestaurantBanner } from '../../components/RestaurantBanner'
import { CardGridSkeleton, ErrorState } from '../../components/States'
import { useNotify } from '../../context/NotifyContext'
import { useAsync } from '../../hooks/useAsync'
import { usePageTitle } from '../../hooks/usePageTitle'
import { customerApi, publicApi } from '../../services/api'
import { errorCode, errorMessage } from '../../services/client'
import type { MenuItem } from '../../types/api'

export function RestaurantMenuPage() {
  const { restaurantId = '' } = useParams()
  const notify = useNotify()
  const [subscribingId, setSubscribingId] = useState<string>()

  const load = useCallback(async () => {
    const [restaurant, menu, active] = await Promise.all([
      publicApi.restaurant(restaurantId),
      publicApi.menu(restaurantId),
      customerApi.subscriptions('active'),
    ])
    return { restaurant, menu, waiting: new Set(active.map((subscription) => subscription.item_id)) }
  }, [restaurantId])
  const { data, error, reload } = useAsync(load)
  usePageTitle(data?.restaurant.name)

  async function subscribe(item: MenuItem) {
    setSubscribingId(item.id)
    try {
      await customerApi.subscribe(item.id)
      notify(`We will email you when ${item.name} is back.`)
    } catch (caught) {
      notify(errorMessage(caught), errorCode(caught) === 'item_available' ? 'info' : 'error')
    }
    await reload()
    setSubscribingId(undefined)
  }

  if (!data) {
    return error ? <ErrorState message={error} onRetry={reload} /> : <CardGridSkeleton height={300} />
  }

  return (
    <>
      <Button component={Link} to="/restaurants" startIcon={<ArrowBackIcon />} sx={{ mb: 1 }}>All restaurants</Button>
      {error && <ErrorState message={error} onRetry={reload} />}
      <RestaurantBanner restaurant={data.restaurant} />
      <MenuBrowser
        items={data.menu}
        renderAction={(item) =>
          data.waiting.has(item.id) ? (
            <Button fullWidth variant="outlined" component={Link} to="/my-alerts">Alert set · View my alerts</Button>
          ) : (
            <Button fullWidth variant="contained" startIcon={<NotificationsActiveIcon />}
              loading={subscribingId === item.id} disabled={!!subscribingId} onClick={() => subscribe(item)}>
              Notify me when available
            </Button>
          )
        }
      />
    </>
  )
}
