import type { ReactNode } from 'react'
import Box from '@mui/material/Box'
import Card from '@mui/material/Card'
import CardContent from '@mui/material/CardContent'
import Typography from '@mui/material/Typography'
import { usePageTitle } from '../../hooks/usePageTitle'

export function AuthCard({ title, children }: { title: string; children: ReactNode }) {
  usePageTitle(title)
  return (
    <Box sx={{ minHeight: '100vh', display: 'grid', placeItems: 'center', p: 2 }}>
      <Box sx={{ width: '100%', maxWidth: 420 }}>
        <Typography variant="h4" sx={{ color: 'primary.main', textAlign: 'center' }}>FoodAlert</Typography>
        <Typography sx={{ color: 'text.secondary', textAlign: 'center', mb: 3 }}>
          Never miss your favourite dish again.
        </Typography>
        <Card variant="outlined">
          <CardContent sx={{ p: 3 }}>
            <Typography variant="h5" component="h1" sx={{ mb: 2 }}>{title}</Typography>
            {children}
          </CardContent>
        </Card>
      </Box>
    </Box>
  )
}
