import { createRouter, createWebHistory } from 'vue-router'
import LoginView from './views/LoginView.vue'
import ProfessorHomeView from './views/ProfessorHomeView.vue'
import StaffHomeView from './views/StaffHomeView.vue'
import SuperAdminDashboard from './views/SuperAdminDashboard.vue'
import CatalogView from './views/CatalogView.vue'
import ReservationsView from './views/ReservationsView.vue'
import PendingView from './views/PendingView.vue'
import InventoryView from './views/InventoryView.vue'
import ScanLoanView from './views/ScanLoanView.vue'
import ActivityView from './views/ActivityView.vue'
import AccountsView from './views/AccountsView.vue'
import ProfileView from './views/ProfileView.vue'
import { defaultRouteFor, hasPermission, restoreSession } from './services/session'

const router = createRouter({ history: createWebHistory(), routes: [
  { path: '/login', name: 'login', component: LoginView, meta: { public: true } },
  { path: '/', name: 'home' },
  { path: '/docente', name: 'teacher-home', component: ProfessorHomeView },
  { path: '/control', name: 'staff-home', component: StaffHomeView, meta: { permission: 'gestionar_equipos' } },
  { path: '/superadministracion', name: 'superadmin-home', component: SuperAdminDashboard, meta: { permission: 'gestionar_cuentas' } },
  { path: '/perfil', name: 'profile', component: ProfileView },
  { path: '/catalogo', name: 'catalog', component: CatalogView },
  { path: '/solicitar', name: 'request', component: ScanLoanView },
  { path: '/e/:codigo', name: 'equipment-qr', redirect: to => ({ name: 'request', query: { codigo: to.params.codigo } }) },
  { path: '/actividad', name: 'activity', component: ActivityView },
  { path: '/cuentas', redirect: '/cuentas/secretarias' },
  { path: '/cuentas/secretarias', name: 'secretaries', component: AccountsView, props: { roleName: 'Administrativo' }, meta: { permission: 'gestionar_cuentas' } },
  { path: '/cuentas/docentes', name: 'teachers', component: AccountsView, props: { roleName: 'Profesor' }, meta: { permission: 'gestionar_cuentas' } },
  { path: '/cuentas/superadministradores', name: 'superadmins', component: AccountsView, props: { roleName: 'SuperAdministrador' }, meta: { permission: 'gestionar_cuentas' } },
  { path: '/reservas', name: 'reservations', component: ReservationsView },
  { path: '/pendientes', name: 'pending', component: PendingView, meta: { permission: 'ver_pendientes' } },
  { path: '/inventario', name: 'inventory', component: InventoryView, meta: { permission: 'gestionar_equipos' } },
  { path: '/:pathMatch(.*)*', redirect: '/' },
] })

router.beforeEach(async (to) => {
  if (to.meta.public) return true
  try {
    const usuario = await restoreSession()
    if (!usuario) return { name: 'login', query: { redirect: to.fullPath } }
    if (to.name === 'home') return defaultRouteFor(usuario)
    if (to.meta.permission && !hasPermission(usuario, to.meta.permission)) return defaultRouteFor(usuario)
    return true
  } catch { return { name: 'login', query: { redirect: to.fullPath } } }
})
export default router
