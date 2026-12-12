import type { ReactNode } from 'react'
import NotificationsActiveIcon from '@mui/icons-material/NotificationsActive'
import Box from '@mui/material/Box'
import Card from '@mui/material/Card'
import CardContent from '@mui/material/CardContent'
import Chip from '@mui/material/Chip'
import Typography from '@mui/material/Typography'
import { formatPrice } from '../services/format'
import { cardHover, clampLines } from '../services/styles'
import type { MenuItem } from '../types/api'
import { AvailabilityChip, FoodTypeChip } from './Chips'
import { FoodImage } from './FoodImage'

interface Props {
  item: MenuItem
  footer: ReactNode
  waiting?: number
}

export function DishCard({ item, footer, waiting }: Props) {
  return (
    <Card variant="outlined" data-testid="menu-item" sx={{ display: 'flex', flexDirection: 'column', ...cardHover }}>
      <Box sx={{ position: 'relative' }}>
        <Box sx={{ filter: item.is_available ? undefined : 'grayscale(0.8)' }}>
          <FoodImage src={item.image_url} alt={item.name} />
        </Box>
        <Box sx={{ position: 'absolute', top: 8, right: 8, borderRadius: 4, bgcolor: 'background.paper' }}>
          <AvailabilityChip available={item.is_available} />
        </Box>
        {!!waiting && (
          <Chip size="small" color="info" icon={<NotificationsActiveIcon />} label={`${waiting} waiting`}
            sx={{ position: 'absolute', top: 8, left: 8, fontWeight: 600 }} />
        )}
      </Box>
      <CardContent sx={{ flexGrow: 1, pb: 1.5 }}>
        <Typography variant="h6" title={item.name} sx={{ lineHeight: 1.35, height: '2.7em', ...clampLines(2) }}>
          {item.name}
        </Typography>
        <Typography variant="body2" noWrap sx={{ color: 'text.secondary' }}>{item.category}</Typography>
        <Typography variant="body2" sx={{ color: 'text.secondary', mt: 0.5, height: '2.86em', ...clampLines(2) }}>
          {item.description}
        </Typography>
        <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', mt: 1.5 }}>
          <Typography sx={{ fontWeight: 700, fontSize: '1.1rem' }}>{formatPrice(item.price_paise)}</Typography>
          <FoodTypeChip type={item.food_type} />
        </Box>
      </CardContent>
      <Box sx={{ px: 2, pb: 2, display: 'flex', gap: 1, alignItems: 'center' }}>{footer}</Box>
    </Card>
  )
}
