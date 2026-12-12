import { useState } from 'react'
import MenuIcon from '@mui/icons-material/Menu'
import NotificationsActiveIcon from '@mui/icons-material/NotificationsActive'
import AppBar from '@mui/material/AppBar'
import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import Container from '@mui/material/Container'
import Drawer from '@mui/material/Drawer'
import IconButton from '@mui/material/IconButton'
import List from '@mui/material/List'
import ListItemButton from '@mui/material/ListItemButton'
import ListItemText from '@mui/material/ListItemText'
import Toolbar from '@mui/material/Toolbar'
import Typography from '@mui/material/Typography'
import { NavLink, Outlet } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import type { Role } from '../types/api'

const LINKS: Record<Role, { to: string; label: string }[]> = {
  customer: [
    { to: '/restaurants', label: 'Restaurants' },
    { to: '/my-alerts', label: 'My alerts' },
  ],
  owner: [
    { to: '/owner/dashboard', label: 'Dashboard' },
    { to: '/owner/menu', label: 'Menu' },
    { to: '/owner/demand', label: 'Demand' },
    { to: '/owner/setup', label: 'Restaurant' },
    { to: '/owner/preview', label: 'Customer view' },
  ],
}

export function AppLayout() {
  const { user, logout } = useAuth()
  const [drawerOpen, setDrawerOpen] = useState(false)
  const links = user ? LINKS[user.role] : []

  return (
    <>
      <AppBar position="sticky" elevation={0} color="inherit" sx={{ borderBottom: 1, borderColor: 'divider' }}>
        <Toolbar sx={{ gap: 1 }}>
          <IconButton
            color="inherit"
            aria-label="Open navigation"
            onClick={() => setDrawerOpen(true)}
            sx={{ display: { md: 'none' } }}
          >
            <MenuIcon />
          </IconButton>
          <NotificationsActiveIcon color="primary" />
          <Typography variant="h6" sx={{ mr: 3, color: 'primary.main', fontWeight: 700 }}>FoodAlert</Typography>
          <Box component="nav" sx={{ flexGrow: 1, display: { xs: 'none', md: 'flex' }, gap: 1 }}>
            {links.map((link) => (
              <Button key={link.to} component={NavLink} to={link.to} color="inherit"
                sx={{ '&.active': { bgcolor: 'primary.main', color: 'primary.contrastText' } }}>
                {link.label}
              </Button>
            ))}
          </Box>
          <Box sx={{ flexGrow: { xs: 1, md: 0 } }} />
          <Typography variant="body2" sx={{ display: { xs: 'none', sm: 'block' } }}>{user?.name}</Typography>
          <Button color="inherit" onClick={logout}>Log out</Button>
        </Toolbar>
      </AppBar>
      <Drawer open={drawerOpen} onClose={() => setDrawerOpen(false)}>
        <List sx={{ width: 220 }}>
          {links.map((link) => (
            <ListItemButton key={link.to} component={NavLink} to={link.to} onClick={() => setDrawerOpen(false)}
              sx={{ '&.active': { bgcolor: 'action.selected' } }}>
              <ListItemText primary={link.label} />
            </ListItemButton>
          ))}
        </List>
      </Drawer>
      <Container component="main" maxWidth="lg" sx={{ py: 4 }}>
        <Outlet />
      </Container>
    </>
  )
}
