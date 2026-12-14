import { Navigate, Route, Routes } from 'react-router-dom'

import { useAuth } from './auth/context'
import { AppLayout } from './components/AppLayout'
import { RequireAdmin, RequireAuth, RequirePasswordChanged } from './components/guards'
import { roleHome } from './lib/roles'
import { ChangePasswordPage } from './pages/ChangePasswordPage'
import { LoginPage } from './pages/LoginPage'
import { MyWeekPage } from './pages/MyWeekPage'
import { NotFoundPage } from './pages/NotFoundPage'
import { OverviewPage } from './pages/OverviewPage'
import { PeoplePage } from './pages/PeoplePage'
import { TeamBoardPage } from './pages/TeamBoardPage'
import { TeamsPage } from './pages/TeamsPage'

function RoleHome() {
  const { user } = useAuth()
  if (!user) return <Navigate to="/login" replace />
  return <Navigate to={roleHome(user.role)} replace />
}

export function App() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route element={<RequireAuth />}>
        <Route element={<AppLayout />}>
          <Route path="/change-password" element={<ChangePasswordPage />} />
          <Route element={<RequirePasswordChanged />}>
            <Route index element={<RoleHome />} />
            <Route path="/overview" element={<OverviewPage />} />
            <Route path="/board" element={<TeamBoardPage />} />
            <Route path="/week" element={<MyWeekPage />} />
            <Route element={<RequireAdmin />}>
              <Route path="/people" element={<PeoplePage />} />
              <Route path="/teams" element={<TeamsPage />} />
            </Route>
            <Route path="*" element={<NotFoundPage />} />
          </Route>
        </Route>
      </Route>
    </Routes>
  )
}
