import { Routes, Route, Navigate } from 'react-router-dom'
import { useAuthStore } from './store/auth'
import Layout from './components/Layout'
import Login from './pages/Login'
import Dashboard from './pages/Dashboard'
import Chains from './pages/Chains'
import ChainEdit from './pages/ChainEdit'
import Lessons from './pages/Lessons'
import LessonEdit from './pages/LessonEdit'
import Tests from './pages/Tests'
import Users from './pages/Users'

function PrivateRoute({ children }: { children: React.ReactNode }) {
  const isAuthenticated = useAuthStore((state) => state.isAuthenticated)
  return isAuthenticated ? <>{children}</> : <Navigate to="/login" />
}

function App() {
  return (
    <Routes>
      <Route path="/login" element={<Login />} />
      <Route
        path="/"
        element={
          <PrivateRoute>
            <Layout />
          </PrivateRoute>
        }
      >
        <Route index element={<Dashboard />} />
        <Route path="chains" element={<Chains />} />
        <Route path="chains/new" element={<ChainEdit />} />
        <Route path="chains/:id" element={<ChainEdit />} />
        <Route path="chains/:chainId/lessons" element={<Lessons />} />
        <Route path="lessons/:id" element={<LessonEdit />} />
        <Route path="lessons/:lessonId/tests" element={<Tests />} />
        <Route path="users" element={<Users />} />
      </Route>
    </Routes>
  )
}

export default App
