import { useState } from 'react'
import RestaurantIcon from '@mui/icons-material/Restaurant'
import Box from '@mui/material/Box'

export function FoodImage({ src, alt, height = 150 }: { src: string | null; alt: string; height?: number }) {
  const [failedSrc, setFailedSrc] = useState<string>()

  if (!src || failedSrc === src) {
    return (
      <Box
        role="img"
        aria-label={`No image for ${alt}`}
        sx={{ height, display: 'grid', placeItems: 'center', bgcolor: 'grey.100', color: 'grey.400' }}
      >
        <RestaurantIcon fontSize="large" />
      </Box>
    )
  }
  return (
    <Box
      component="img"
      src={src}
      alt={alt}
      loading="lazy"
      onError={() => setFailedSrc(src)}
      sx={{ display: 'block', width: '100%', height, objectFit: 'cover' }}
    />
  )
}
