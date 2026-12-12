import { useState } from 'react'
import RefreshIcon from '@mui/icons-material/Refresh'
import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import Card from '@mui/material/Card'
import CardContent from '@mui/material/CardContent'
import Chip, { type ChipProps } from '@mui/material/Chip'
import Link from '@mui/material/Link'
import Paper from '@mui/material/Paper'
import Skeleton from '@mui/material/Skeleton'
import Stack from '@mui/material/Stack'
import Tab from '@mui/material/Tab'
import Table from '@mui/material/Table'
import TableBody from '@mui/material/TableBody'
import TableCell from '@mui/material/TableCell'
import TableContainer from '@mui/material/TableContainer'
import TableHead from '@mui/material/TableHead'
import TableRow from '@mui/material/TableRow'
import Tabs from '@mui/material/Tabs'
import Typography from '@mui/material/Typography'
import { Link as RouterLink } from 'react-router-dom'
import { ConfirmDialog } from '../../components/ConfirmDialog'
import { EmptyState, ErrorState, PageHeader } from '../../components/States'
import { useNotify } from '../../context/NotifyContext'
import { useAsync } from '../../hooks/useAsync'
import { usePhone } from '../../hooks/usePhone'
import { customerApi } from '../../services/api'
import { errorMessage } from '../../services/client'
import { formatDate } from '../../services/format'
import type { Notification, NotificationStatus, Subscription } from '../../types/api'

const EMAIL_STATUS: Record<NotificationStatus, { label: string; color: ChipProps['color'] }> = {
  pending: { label: 'Email queued', color: 'info' },
  sending: { label: 'Sending email', color: 'info' },
  sent: { label: 'Email sent', color: 'success' },
  failed: { label: 'Email failed', color: 'error' },
  skipped: { label: 'Email skipped', color: 'default' },
}

const CANCEL_REASONS: Record<string, string> = {
  cancelled_by_customer: 'Cancelled by you',
  item_archived: 'Removed from the menu',
  delivery_uncertain: 'Cancelled: email delivery uncertain',
}

async function loadAlerts() {
  const [subscriptions, notifications] = await Promise.all([
    customerApi.subscriptions(),
    customerApi.notifications(),
  ])
  const emails = new Map<string, Notification>()
  for (const notification of notifications) {
    if (!emails.has(notification.subscription_id)) emails.set(notification.subscription_id, notification)
  }
  return { subscriptions, emails }
}

function StatusChip({ subscription }: { subscription: Subscription }) {
  if (subscription.status === 'active') return <Chip size="small" color="warning" label="Waiting" />
  if (subscription.status === 'notified') return <Chip size="small" color="success" label="Completed" />
  return <Chip size="small" label={CANCEL_REASONS[subscription.cancellation_reason ?? ''] ?? 'Cancelled'} />
}

function EmailStatus({ email }: { email?: Notification }) {
  if (!email) return 'No email'
  return (
    <>
      <Chip size="small" {...EMAIL_STATUS[email.status]} /> {formatDate(email.sent_at ?? email.created_at)}
    </>
  )
}

export function MyAlertsPage() {
  const { data, error, loading, reload } = useAsync(loadAlerts)
  const notify = useNotify()
  const [tab, setTab] = useState<'waiting' | 'history'>('waiting')
  const [cancelling, setCancelling] = useState<Subscription>()
  const [busy, setBusy] = useState(false)

  const phone = usePhone()
  const waiting = tab === 'waiting'
  const rows = data?.subscriptions.filter((subscription) => (subscription.status === 'active') === waiting)

  async function cancel() {
    if (!cancelling) return
    setBusy(true)
    try {
      await customerApi.cancel(cancelling.id)
      notify('Alert cancelled')
    } catch (caught) {
      notify(errorMessage(caught), 'error')
    }
    await reload()
    setBusy(false)
    setCancelling(undefined)
  }

  return (
    <>
      <PageHeader title="My alerts"
        action={<Button startIcon={<RefreshIcon />} variant="outlined" onClick={reload} loading={loading}>Refresh</Button>} />
      <Tabs value={tab} onChange={(_event, value) => setTab(value)} sx={{ mb: 2 }}>
        <Tab value="waiting" label="Waiting alerts" />
        <Tab value="history" label="Alert history" />
      </Tabs>
      {error && <ErrorState message={error} onRetry={reload} />}
      {!data && !error && <Skeleton variant="rounded" height={200} />}
      {rows?.length === 0 && (
        <EmptyState
          title={waiting ? 'No waiting alerts' : 'No alert history yet'}
          hint={waiting ? 'Set an alert on an out-of-stock dish.' : 'Completed and cancelled alerts appear here.'}
          action={waiting && <Button component={RouterLink} to="/restaurants" variant="contained">Browse restaurants</Button>}
        />
      )}
      {phone && !!rows?.length && (
        <Stack spacing={1.5}>
          {rows.map((subscription) => (
            <Card key={subscription.id} variant="outlined" data-testid="alert">
              <CardContent sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
                <Box sx={{ display: 'flex', gap: 1, justifyContent: 'space-between', alignItems: 'flex-start' }}>
                  <Typography variant="h6">{subscription.item_name}</Typography>
                  <StatusChip subscription={subscription} />
                </Box>
                <Link component={RouterLink} to={`/restaurants/${subscription.restaurant_id}`}>
                  {subscription.restaurant_name}
                </Link>
                <Typography variant="body2" component="div" sx={{ color: 'text.secondary' }}>
                  {waiting ? `Subscribed ${formatDate(subscription.created_at)}` : <EmailStatus email={data?.emails.get(subscription.id)} />}
                </Typography>
                {waiting && (
                  <Button fullWidth variant="outlined" color="error" onClick={() => setCancelling(subscription)}>
                    Cancel alert
                  </Button>
                )}
              </CardContent>
            </Card>
          ))}
        </Stack>
      )}
      {!phone && !!rows?.length && (
        <TableContainer component={Paper} variant="outlined">
          <Table>
            <TableHead>
              <TableRow>
                <TableCell>Food item</TableCell>
                <TableCell>Restaurant</TableCell>
                <TableCell>{waiting ? 'Subscribed' : 'Notification'}</TableCell>
                <TableCell>Status</TableCell>
                {waiting && <TableCell align="right">Action</TableCell>}
              </TableRow>
            </TableHead>
            <TableBody>
              {rows.map((subscription) => (
                <TableRow key={subscription.id}>
                  <TableCell>{subscription.item_name}</TableCell>
                  <TableCell>
                    <Link component={RouterLink} to={`/restaurants/${subscription.restaurant_id}`}>
                      {subscription.restaurant_name}
                    </Link>
                  </TableCell>
                  <TableCell>
                    {waiting ? formatDate(subscription.created_at) : <EmailStatus email={data?.emails.get(subscription.id)} />}
                  </TableCell>
                  <TableCell><StatusChip subscription={subscription} /></TableCell>
                  {waiting && (
                    <TableCell align="right">
                      <Button size="small" variant="outlined" color="error" onClick={() => setCancelling(subscription)}>
                        Cancel alert
                      </Button>
                    </TableCell>
                  )}
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </TableContainer>
      )}
      <ConfirmDialog
        open={!!cancelling}
        title="Cancel this alert?"
        message={`You will not be emailed when ${cancelling?.item_name ?? 'this item'} is back.`}
        confirmLabel="Cancel alert"
        busy={busy}
        onClose={() => setCancelling(undefined)}
        onConfirm={cancel}
      />
    </>
  )
}
