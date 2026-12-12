import { Navigate, Route, Routes } from 'react-router-dom'
import { RequireRole } from './components/RequireRole'
import { AppLayout } from './layouts/AppLayout'
import { OwnerGate, RequireRestaurant } from './layouts/OwnerGate'
import { LoginPage } from './pages/auth/LoginPage'
import { RegisterPage } from './pages/auth/RegisterPage'
import { MyAlertsPage } from './pages/customer/MyAlertsPage'
import { RestaurantMenuPage } from './pages/customer/RestaurantMenuPage'
import { RestaurantsPage } from './pages/customer/RestaurantsPage'
import { DashboardPage } from './pages/owner/DashboardPage'
import { DemandPage } from './pages/owner/DemandPage'
import { MenuPage } from './pages/owner/MenuPage'
import { PreviewPage } from './pages/owner/PreviewPage'
import { SetupPage } from './pages/owner/SetupPage'

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route path="/register" element={<RegisterPage />} />

      <Route element={<RequireRole role="customer" />}>
        <Route element={<AppLayout />}>
          <Route path="/restaurants" element={<RestaurantsPage />} />
          <Route path="/restaurants/:restaurantId" element={<RestaurantMenuPage />} />
          <Route path="/my-alerts" element={<MyAlertsPage />} />
        </Route>
      </Route>

      <Route element={<RequireRole role="owner" />}>
        <Route element={<AppLayout />}>
          <Route element={<OwnerGate />}>
            <Route path="/owner/setup" element={<SetupPage />} />
            <Route element={<RequireRestaurant />}>
              <Route path="/owner/dashboard" element={<DashboardPage />} />
              <Route path="/owner/menu" element={<MenuPage />} />
              <Route path="/owner/demand" element={<DemandPage />} />
              <Route path="/owner/preview" element={<PreviewPage />} />
            </Route>
          </Route>
        </Route>
      </Route>

      <Route path="*" element={<Navigate to="/login" replace />} />
    </Routes>
  )
}
