import { useCallback, useEffect, useState } from 'react'
import Box from '@mui/material/Box'
import { RestaurantCard } from '../../components/RestaurantCard'
import { SearchField } from '../../components/SearchField'
import { CardGrid, CardGridSkeleton, EmptyState, ErrorState, PageHeader } from '../../components/States'
import { useAsync } from '../../hooks/useAsync'
import { publicApi } from '../../services/api'

export function RestaurantsPage() {
  const [input, setInput] = useState('')
  const [search, setSearch] = useState('')

  useEffect(() => {
    const timer = setTimeout(() => setSearch(input.trim()), 300)
    return () => clearTimeout(timer)
  }, [input])

  const load = useCallback(() => publicApi.restaurants(search), [search])
  const { data: restaurants, error, reload } = useAsync(load)

  return (
    <>
      <PageHeader title="Restaurants" subtitle="Find a menu and set alerts for dishes that are out of stock." />
      <Box sx={{ mb: 3 }}>
        <SearchField label="Search by name" value={input} onChange={setInput} />
      </Box>
      {error && <ErrorState message={error} onRetry={reload} />}
      {!restaurants && !error && <CardGridSkeleton />}
      {restaurants?.length === 0 && (
        <EmptyState title="No restaurants found" hint={search ? 'Try a different name.' : 'Check back soon.'} />
      )}
      <CardGrid>
        {restaurants?.map((restaurant) => (
          <RestaurantCard key={restaurant.id} {...restaurant} to={`/restaurants/${restaurant.id}`} />
        ))}
      </CardGrid>
    </>
  )
}
