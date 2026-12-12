import { useState } from 'react'
import RefreshIcon from '@mui/icons-material/Refresh'
import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import LinearProgress from '@mui/material/LinearProgress'
import Paper from '@mui/material/Paper'
import Skeleton from '@mui/material/Skeleton'
import Table from '@mui/material/Table'
import TableBody from '@mui/material/TableBody'
import TableCell from '@mui/material/TableCell'
import TableContainer from '@mui/material/TableContainer'
import TableHead from '@mui/material/TableHead'
import TableRow from '@mui/material/TableRow'
import Typography from '@mui/material/Typography'
import { EmptyState, ErrorState, PageHeader } from '../../components/States'
import { useNotify } from '../../context/NotifyContext'
import { useAsync } from '../../hooks/useAsync'
import { ownerApi } from '../../services/api'
import { errorMessage } from '../../services/client'
import type { DemandRow } from '../../types/api'

export function DemandPage() {
  const { data: rows, error, loading, reload } = useAsync(ownerApi.demand)
  const notify = useNotify()
  const [restocking, setRestocking] = useState<string>()

  const highest = rows?.[0]?.waiting_customers ?? 1
  const total = rows?.reduce((sum, row) => sum + row.waiting_customers, 0) ?? 0

  async function restock(row: DemandRow) {
    setRestocking(row.item_id)
    try {
      await ownerApi.setAvailability(row.item_id, true)
      notify(`${row.name} is back in stock. Waiting customers will be emailed.`)
    } catch (caught) {
      notify(errorMessage(caught), 'error')
    }
    await reload()
    setRestocking(undefined)
  }

  return (
    <>
      <PageHeader
        title="Customer demand"
        subtitle={rows?.length ? `${total} waiting ${total === 1 ? 'alert' : 'alerts'} across ${rows.length} ${rows.length === 1 ? 'item' : 'items'}` : 'Out-of-stock items customers are waiting for'}
        action={<Button startIcon={<RefreshIcon />} variant="outlined" onClick={reload} loading={loading}>Refresh</Button>}
      />
      {error && <ErrorState message={error} onRetry={reload} />}
      {!rows && !error && <Skeleton variant="rounded" height={240} />}
      {rows?.length === 0 && (
        <EmptyState title="No pending demand" hint="Nobody is waiting for an out-of-stock item right now." />
      )}
      {!!rows?.length && (
        <TableContainer component={Paper} variant="outlined">
          <Table>
            <TableHead>
              <TableRow>
                <TableCell>Menu item</TableCell>
                <TableCell sx={{ display: { xs: 'none', sm: 'table-cell' } }}>Category</TableCell>
                <TableCell>Waiting<Box component="span" sx={{ display: { xs: 'none', sm: 'inline' } }}> customers</Box></TableCell>
                <TableCell align="right">Action</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {rows.map((row) => (
                <TableRow key={row.item_id}>
                  <TableCell sx={{ width: { xs: '100%', sm: 'auto' } }}>
                    {row.name}
                    <Typography variant="caption" component="p" sx={{ color: 'text.secondary', display: { sm: 'none' } }}>
                      {row.category}
                    </Typography>
                  </TableCell>
                  <TableCell sx={{ display: { xs: 'none', sm: 'table-cell' } }}>{row.category}</TableCell>
                  <TableCell>
                    <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                      <Typography sx={{ fontWeight: 600, width: 32 }}>{row.waiting_customers}</Typography>
                      <LinearProgress
                        variant="determinate"
                        value={(row.waiting_customers / highest) * 100}
                        aria-label={`Demand for ${row.name}`}
                        sx={{ flexGrow: 1, height: 8, borderRadius: 4, width: 160, display: { xs: 'none', sm: 'block' } }}
                      />
                    </Box>
                  </TableCell>
                  <TableCell align="right">
                    <Button size="small" variant="contained" loading={restocking === row.item_id}
                      disabled={!!restocking} onClick={() => restock(row)}>
                      Restock
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </TableContainer>
      )}
    </>
  )
}
