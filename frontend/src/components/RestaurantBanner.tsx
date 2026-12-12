import Box from '@mui/material/Box'
import Card from '@mui/material/Card'
import CardContent from '@mui/material/CardContent'
import Typography from '@mui/material/Typography'
import type { Restaurant } from '../types/api'
import { FoodImage } from './FoodImage'

export function RestaurantBanner({ restaurant }: { restaurant: Restaurant }) {
  return (
    <Card variant="outlined" sx={{ mb: 3, display: 'flex', flexDirection: { xs: 'column', sm: 'row' } }}>
      <Box sx={{ width: { sm: 280 }, flexShrink: 0 }}>
        <FoodImage src={restaurant.image_url} alt={restaurant.name} height={180} />
      </Box>
      <CardContent sx={{ alignSelf: 'center' }}>
        <Typography variant="h4" component="h1">{restaurant.name}</Typography>
        <Typography sx={{ color: 'primary.main', fontWeight: 600 }}>{restaurant.cuisine}</Typography>
        <Typography variant="body2" sx={{ color: 'text.secondary' }}>{restaurant.address}</Typography>
        {restaurant.description && <Typography sx={{ mt: 1 }}>{restaurant.description}</Typography>}
      </CardContent>
    </Card>
  )
}
