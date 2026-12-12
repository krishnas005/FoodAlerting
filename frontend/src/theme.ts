import { createTheme } from '@mui/material/styles'

const CONTROL = 40
const SMALL_CONTROL = 32

export const theme = createTheme({
  palette: {
    primary: { main: '#2e7d52' },
    success: { main: '#2e7d32' },
    background: { default: '#fafaf8' },
  },
  shape: { borderRadius: 10 },
  typography: {
    h4: { fontWeight: 700, fontSize: '1.75rem' },
    h6: { fontWeight: 600, fontSize: '1.1rem' },
    button: { textTransform: 'none', fontWeight: 600 },
  },
  components: {
    MuiButton: {
      defaultProps: { disableElevation: true },
      styleOverrides: {
        root: {
          whiteSpace: 'nowrap',
          variants: [
            { props: { size: 'medium' }, style: { minHeight: CONTROL } },
            { props: { size: 'small' }, style: { minHeight: SMALL_CONTROL } },
          ],
        },
      },
    },
    MuiTextField: { defaultProps: { size: 'small' } },
    MuiTableCell: {
      styleOverrides: {
        root: { padding: '12px 16px' },
        head: ({ theme }) => ({ fontWeight: 600, color: theme.palette.text.secondary }),
      },
    },
  },
})
