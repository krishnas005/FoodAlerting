import Card from '@mui/material/Card'
import CardActionArea from '@mui/material/CardActionArea'
import CardContent from '@mui/material/CardContent'
import Chip from '@mui/material/Chip'
import Typography from '@mui/material/Typography'
import { Link } from 'react-router-dom'
import { cardHover, clampLines } from '../services/styles'
import type { Restaurant } from '../types/api'
import { FoodImage } from './FoodImage'

type Props = Pick<Restaurant, 'name' | 'cuisine' | 'address' | 'description' | 'image_url'> & {
  to?: string
}

export function RestaurantCard({ name, cuisine, address, description, image_url, to }: Props) {
  const content = (
    <>
      <FoodImage src={image_url} alt={name} height={170} />
      <CardContent>
        <Typography variant="h6" noWrap>{name}</Typography>
        <Chip size="small" color="primary" variant="outlined" label={cuisine} sx={{ my: 0.5 }} />
        <Typography variant="body2" sx={{ color: 'text.secondary', height: '2.86em', ...clampLines(2) }}>
          {description}
        </Typography>
        <Typography variant="caption" component="p" noWrap sx={{ color: 'text.secondary', mt: 1 }}>{address}</Typography>
      </CardContent>
    </>
  )
  return (
    <Card variant="outlined" sx={to ? cardHover : undefined}>
      {to ? (
        <CardActionArea component={Link} to={to} sx={{ height: '100%' }}>{content}</CardActionArea>
      ) : (
        content
      )}
    </Card>
  )
}
