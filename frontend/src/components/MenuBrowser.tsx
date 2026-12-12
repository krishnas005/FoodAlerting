import { useState, type ReactNode } from 'react'
import Box from '@mui/material/Box'
import Chip from '@mui/material/Chip'
import FormControlLabel from '@mui/material/FormControlLabel'
import Switch from '@mui/material/Switch'
import Typography from '@mui/material/Typography'
import { matchesSearch } from '../services/search'
import { sortItems, type SortKey } from '../services/sort'
import type { MenuItem } from '../types/api'
import { DishCard } from './DishCard'
import { SearchField } from './SearchField'
import { SortSelect } from './SortSelect'
import { CardGrid, EmptyState } from './States'

interface Props {
  items: MenuItem[]
  renderAction: (item: MenuItem) => ReactNode
}

export function MenuBrowser({ items, renderAction }: Props) {
  const [search, setSearch] = useState('')
  const [category, setCategory] = useState<string>()
  const [vegOnly, setVegOnly] = useState(false)
  const [sort, setSort] = useState<SortKey>('name')

  if (items.length === 0) return <EmptyState title="This menu is empty" hint="Check back soon." />

  const categories = [...new Set(items.map((item) => item.category))].sort()
  const visible = sortItems(items, sort).filter(
    (item) =>
      (!category || item.category === category) &&
      (!vegOnly || item.food_type === 'veg') &&
      matchesSearch(item, search),
  )

  return (
    <>
      <Box sx={{ display: 'flex', gap: 2, mb: 2, flexWrap: 'wrap', alignItems: 'center' }}>
        <SearchField label="Search dishes" value={search} onChange={setSearch} />
        <SortSelect value={sort} onChange={setSort} sx={{ width: { xs: '100%', sm: 220 } }} />
        <FormControlLabel label="Veg only"
          control={<Switch checked={vegOnly} onChange={(event) => setVegOnly(event.target.checked)} />} />
      </Box>
      {categories.length > 1 && (
        <Box sx={{ display: 'flex', gap: 1, mb: 3, flexWrap: 'wrap' }}>
          <Chip label="All" color={category ? 'default' : 'primary'} onClick={() => setCategory(undefined)} />
          {categories.map((name) => (
            <Chip key={name} label={name} color={category === name ? 'primary' : 'default'}
              onClick={() => setCategory(name)} />
          ))}
        </Box>
      )}
      {visible.length === 0 && <EmptyState title="No dishes match" hint="Try another word or remove a filter." />}
      <CardGrid>
        {visible.map((item) => (
          <DishCard key={item.id} item={item}
            footer={item.is_available ? (
              <Typography variant="body2" sx={{ flexGrow: 1, textAlign: 'center', lineHeight: '40px', color: 'success.main' }}>
                In stock now
              </Typography>
            ) : (
              renderAction(item)
            )} />
        ))}
      </CardGrid>
    </>
  )
}
