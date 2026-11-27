import { createRouter, createWebHistory } from 'vue-router'
import LoginView from './views/LoginView.vue'
import DashboardView from './views/DashboardView.vue'
import CatalogView from './views/CatalogView.vue'
import ReservationsView from './views/ReservationsView.vue'
import PendingView from './views/PendingView.vue'
import InventoryView from './views/InventoryView.vue'
import ScanLoanView from './views/ScanLoanView.vue'
import ActivityView from './views/ActivityView.vue'
import AccountsView from './views/AccountsView.vue'
import { api } from './services/api'

const router = createRouter({ history: createWebHistory(), routes: [
  { path: '/login', name: 'login', component: LoginView, meta: { public: true } },
  { path: '/', name: 'home', component: DashboardView },
  { path: '/catalogo', name: 'catalog', component: CatalogView },
  { path: '/solicitar', name: 'request', component: ScanLoanView },
  { path: '/e/:codigo', name: 'equipment-qr', redirect: to => ({ name: 'request', query: { codigo: to.params.codigo } }) },
  { path: '/actividad', name: 'activity', component: ActivityView },
  { path: '/cuentas', redirect: '/cuentas/secretarias' },
  { path: '/cuentas/secretarias', name: 'secretaries', component: AccountsView, props: { roleName: 'Administrativo' }, meta: { permission: 'gestionar_cuentas' } },
  { path: '/cuentas/docentes', name: 'teachers', component: AccountsView, props: { roleName: 'Profesor' }, meta: { permission: 'gestionar_cuentas' } },
  { path: '/reservas', name: 'reservations', component: ReservationsView },
  { path: '/pendientes', name: 'pending', component: PendingView, meta: { permission: 'ver_pendientes' } },
  { path: '/inventario', name: 'inventory', component: InventoryView, meta: { permission: 'gestionar_equipos' } },
  { path: '/:pathMatch(.*)*', redirect: '/' },
] })

router.beforeEach(async (to) => {
  if (to.meta.public) return true
  try {
    const { usuario } = await api.me()
    if (to.meta.permission && !usuario.permisos?.includes(to.meta.permission)) return '/'
    return true
  } catch { return { name: 'login', query: { redirect: to.fullPath } } }
})
export default router
