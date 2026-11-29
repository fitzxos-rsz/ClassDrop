import { ref } from 'vue'
import { api } from './api'

// Estado de sesión único para la aplicación y el guard de rutas.
export const currentUser = ref(null)
export const sessionReady = ref(false)
let restoring

export async function restoreSession() {
  if (sessionReady.value) return currentUser.value
  if (!restoring) {
    restoring = api.me()
      .then(({ usuario }) => { currentUser.value = usuario; return usuario })
      .catch(() => { currentUser.value = null; return null })
      .finally(() => { sessionReady.value = true; restoring = undefined })
  }
  return restoring
}

export function setSessionUser(usuario) {
  currentUser.value = usuario || null
  sessionReady.value = true
}

export function clearSession() {
  currentUser.value = null
  sessionReady.value = true
}

export function hasPermission(usuario, permiso) {
  return !!usuario?.permisos?.includes(permiso)
}

export function defaultRouteFor(usuario) {
  if (hasPermission(usuario, 'gestionar_cuentas')) return '/cuentas/secretarias'
  if (hasPermission(usuario, 'gestionar_equipos')) return '/control'
  return '/docente'
}
