import { useState } from 'react'
import AddIcon from '@mui/icons-material/Add'
import ArchiveIcon from '@mui/icons-material/Archive'
import EditIcon from '@mui/icons-material/Edit'
import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import IconButton from '@mui/material/IconButton'
import Tooltip from '@mui/material/Tooltip'
import MenuItem from '@mui/material/MenuItem'
import TextField from '@mui/material/TextField'
import { ConfirmDialog } from '../../components/ConfirmDialog'
import { DishCard } from '../../components/DishCard'
import { SearchField } from '../../components/SearchField'
import { SortSelect } from '../../components/SortSelect'
import { CardGrid, CardGridSkeleton, EmptyState, ErrorState, PageHeader } from '../../components/States'
import { useNotify } from '../../context/NotifyContext'
import { useAsync } from '../../hooks/useAsync'
import { ownerApi } from '../../services/api'
import { errorMessage } from '../../services/client'
import { matchesSearch } from '../../services/search'
import { sortItems, type SortKey } from '../../services/sort'
import type { MenuItem as Item } from '../../types/api'
import { ItemDialog } from './ItemDialog'

async function loadMenu() {
  const [items, demand] = await Promise.all([ownerApi.menu(), ownerApi.demand()])
  return { items, waiting: new Map(demand.map((row) => [row.item_id, row.waiting_customers])) }
}

export function MenuPage() {
  const { data, error, reload } = useAsync(loadMenu)
  const items = data?.items
  const notify = useNotify()
  const [category, setCategory] = useState('all')
  const [availability, setAvailability] = useState('all')
  const [search, setSearch] = useState('')
  const [sort, setSort] = useState<SortKey>('name')
  const [editing, setEditing] = useState<Item | null>()
  const [archiving, setArchiving] = useState<Item>()
  const [busyId, setBusyId] = useState<string>()

  const categories = [...new Set(items?.map((item) => item.category))].sort()
  const activeCategory = categories.includes(category) ? category : 'all'
  const visible = items && sortItems(items, sort).filter(
    (item) =>
      (activeCategory === 'all' || item.category === activeCategory) &&
      (availability === 'all' || item.is_available === (availability === 'available')) &&
      matchesSearch(item, search),
  )

  async function run(item: Item, action: () => Promise<unknown>, success: string) {
    setBusyId(item.id)
    try {
      await action()
      notify(success)
    } catch (caught) {
      notify(errorMessage(caught), 'error')
    }
    await reload()
    setBusyId(undefined)
  }

  const addButton = (
    <Button variant="contained" startIcon={<AddIcon />} onClick={() => setEditing(null)}>Add item</Button>
  )

  return (
    <>
      <PageHeader title="Menu" action={addButton} />
      {error && <ErrorState message={error} onRetry={reload} />}
      {!items && !error && <CardGridSkeleton height={320} />}
      {items?.length === 0 && <EmptyState title="Your menu is empty" hint="Add your first dish to get started." />}
      {!!items?.length && (
        <Box sx={{ display: 'grid', gap: 2, mb: 3, gridTemplateColumns: { xs: '1fr 1fr', md: '320px 200px 200px 220px' } }}>
          <Box sx={{ gridColumn: { xs: '1 / -1', md: 'auto' } }}>
            <SearchField label="Search dishes" value={search} onChange={setSearch} />
          </Box>
          <TextField select label="Category" value={activeCategory}
            onChange={(event) => setCategory(event.target.value)}>
            <MenuItem value="all">All categories</MenuItem>
            {categories.map((name) => <MenuItem key={name} value={name}>{name}</MenuItem>)}
          </TextField>
          <TextField select label="Availability" value={availability}
            onChange={(event) => setAvailability(event.target.value)}>
            <MenuItem value="all">All items</MenuItem>
            <MenuItem value="available">Available</MenuItem>
            <MenuItem value="out">Out of stock</MenuItem>
          </TextField>
          <SortSelect value={sort} onChange={setSort} sx={{ gridColumn: { xs: '1 / -1', md: 'auto' } }} />
        </Box>
      )}
      {!!items?.length && visible?.length === 0 && <EmptyState title="No items match these filters" />}
      <CardGrid>
        {visible?.map((item) => (
          <DishCard key={item.id} item={item} waiting={data?.waiting.get(item.id)}
            footer={
              <>
                <Button variant={item.is_available ? 'outlined' : 'contained'} loading={busyId === item.id}
                  disabled={!!busyId} sx={{ flexGrow: 1 }}
                  onClick={() =>
                    run(item, () => ownerApi.setAvailability(item.id, !item.is_available),
                      item.is_available ? `${item.name} marked out of stock` : `${item.name} is back in stock`)
                  }>
                  {item.is_available ? 'Mark out of stock' : 'Mark available'}
                </Button>
                <Tooltip title="Edit">
                  <IconButton aria-label="Edit" disabled={!!busyId} onClick={() => setEditing(item)}>
                    <EditIcon />
                  </IconButton>
                </Tooltip>
                <Tooltip title="Archive">
                  <IconButton aria-label="Archive" color="error" disabled={!!busyId} onClick={() => setArchiving(item)}>
                    <ArchiveIcon />
                  </IconButton>
                </Tooltip>
              </>
            } />
        ))}
      </CardGrid>

      {editing !== undefined && (
        <ItemDialog
          item={editing}
          onClose={() => setEditing(undefined)}
          onSaved={(message) => {
            setEditing(undefined)
            notify(message)
            void reload()
          }}
        />
      )}
      <ConfirmDialog
        open={!!archiving}
        title="Archive this item?"
        message={`${archiving?.name ?? 'This item'} will be removed from your menu and any waiting alerts for it will be cancelled.`}
        confirmLabel="Archive"
        busy={!!busyId}
        onClose={() => setArchiving(undefined)}
        onConfirm={async () => {
          if (!archiving) return
          await run(archiving, () => ownerApi.archiveItem(archiving.id), `${archiving.name} archived`)
          setArchiving(undefined)
        }}
      />
    </>
  )
}
