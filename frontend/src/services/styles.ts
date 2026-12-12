export const cardHover = {
  transition: 'box-shadow 0.2s, transform 0.2s',
  '&:hover': { boxShadow: 4, transform: 'translateY(-2px)' },
}

export const clampLines = (lines: number) => ({
  display: '-webkit-box',
  WebkitBoxOrient: 'vertical',
  WebkitLineClamp: lines,
  overflow: 'hidden',
})
