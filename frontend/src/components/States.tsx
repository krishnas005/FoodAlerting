import type { ReactNode } from 'react'
import Alert from '@mui/material/Alert'
import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import Skeleton from '@mui/material/Skeleton'
import Typography from '@mui/material/Typography'
import { usePageTitle } from '../hooks/usePageTitle'

interface HeaderProps {
  title: string
  subtitle?: string
  action?: ReactNode
  tab?: string
}

export function PageHeader({ title, subtitle, action, tab }: HeaderProps) {
  usePageTitle(tab ?? title)
  return (
    <Box sx={{ mb: 3 }}>
      <Box sx={{ display: 'flex', gap: 2, alignItems: 'center', justifyContent: 'space-between', minHeight: 40 }}>
        <Typography variant="h4" component="h1" sx={{ minWidth: 0, overflowWrap: 'anywhere' }}>{title}</Typography>
        {action && <Box sx={{ flexShrink: 0 }}>{action}</Box>}
      </Box>
      {subtitle && <Typography sx={{ color: 'text.secondary', mt: 0.5 }}>{subtitle}</Typography>}
    </Box>
  )
}

export function ErrorState({ message, onRetry }: { message: string; onRetry: () => void }) {
  return (
    <Alert severity="error" sx={{ mb: 2 }} action={<Button color="inherit" onClick={onRetry}>Retry</Button>}>
      {message}
    </Alert>
  )
}

export function EmptyState({ title, hint, action }: { title: string; hint?: string; action?: ReactNode }) {
  return (
    <Box sx={{ textAlign: 'center', py: 8 }}>
      <Typography variant="h6">{title}</Typography>
      {hint && <Typography sx={{ color: 'text.secondary', mb: 2 }}>{hint}</Typography>}
      {action}
    </Box>
  )
}

export function CardGridSkeleton({ count = 6, height = 220 }: { count?: number; height?: number }) {
  return (
    <CardGrid>
      {Array.from({ length: count }, (_, index) => (
        <Skeleton key={index} variant="rounded" height={height} />
      ))}
    </CardGrid>
  )
}

export function CardGrid({ children }: { children: ReactNode }) {
  return (
    <Box sx={{ display: 'grid', gap: 2, gridTemplateColumns: 'repeat(auto-fill, minmax(260px, 1fr))' }}>
      {children}
    </Box>
  )
}
