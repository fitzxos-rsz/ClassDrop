const API = '/api/v1'
let csrfToken = sessionStorage.getItem('csrf_token') || ''

export class ApiError extends Error {
  constructor(message, status, code) { super(message); this.status = status; this.code = code }
}

export function setCsrfToken(token) {
  csrfToken = token || ''
  if (csrfToken) sessionStorage.setItem('csrf_token', csrfToken)
  else sessionStorage.removeItem('csrf_token')
}

export async function request(path, options = {}) {
  const headers = { Accept: 'application/json', ...options.headers }
  if (options.body) headers['Content-Type'] = 'application/json'
  if (csrfToken && !['GET', 'HEAD'].includes((options.method || 'GET').toUpperCase())) headers['X-CSRF-Token'] = csrfToken
  let response
  try { response = await fetch(`${API}${path}`, { credentials: 'include', ...options, headers }) }
  catch { throw new ApiError('No fue posible conectar con el servidor.', 0, 'NETWORK_ERROR') }
  if (response.status === 204) return null
  const body = await response.json().catch(() => ({}))
  if (!response.ok) throw new ApiError(body.message || 'Ocurrió un error al procesar la solicitud.', response.status, body.code)
  return body
}

export const api = {
  login: (usuario, password) => request('/auth/login', { method: 'POST', body: JSON.stringify({ usuario, password }) }),
  logout: () => request('/auth/logout', { method: 'POST' }),
  me: () => request('/auth/me'),
  changeMyPassword: (password) => request('/auth/cambiar-password', { method: 'POST', body: JSON.stringify({ password }) }),
  users: (params = {}) => request(`/usuarios/?${new URLSearchParams(params)}`),
  roles: () => request('/roles/'),
  createUser: (payload) => request('/usuarios/', { method: 'POST', body: JSON.stringify(payload) }),
  updateUser: (id, payload) => request(`/usuarios/${id}`, { method: 'PATCH', body: JSON.stringify(payload) }),
  setUserActive: (id, activo) => request(`/usuarios/${id}/activo`, { method: 'PATCH', body: JSON.stringify({ activo }) }),
  setUserRoles: (id, roles) => request(`/usuarios/${id}/roles`, { method: 'PUT', body: JSON.stringify({ roles }) }),
  setUserPassword: (id, password) => request(`/usuarios/${id}/password`, { method: 'PATCH', body: JSON.stringify({ password }) }),
  catalog: (params = {}) => request(`/equipos/?${new URLSearchParams(params)}`),
  myReservations: () => request('/reservas/mias'),
	myLoans: (params = {}) => request(`/prestamos/mios?${new URLSearchParams(params)}`),
	loans: (params = {}) => request(`/prestamos/?${new URLSearchParams(params)}`),
	loan: (id) => request(`/prestamos/${id}`),
	loanHistory: (id) => request(`/prestamos/${id}/historial`),
  reservations: () => request('/reservas/'),
  createReservation: (payload) => request('/reservas/', { method: 'POST', body: JSON.stringify(payload) }),
  cancelReservation: (id) => request(`/reservas/${id}`, { method: 'DELETE' }),
  pendingSummary: () => request('/pendientes/resumen'),
  pending: () => request('/pendientes'),
  locations: () => request('/ubicaciones/'),
  createLocation: (payload) => request('/ubicaciones/', { method: 'POST', body: JSON.stringify(payload) }),
  createEquipment: (payload) => request('/equipos/', { method: 'POST', body: JSON.stringify(payload) }),
  updateEquipment: (id, payload) => request(`/equipos/${id}`, { method: 'PATCH', body: JSON.stringify(payload) }),
  changeEquipmentState: (id, payload) => request(`/equipos/${id}/estado`, { method: 'PATCH', body: JSON.stringify(payload) }),
  equipmentByCode: (code) => request(`/equipos/por-codigo/${encodeURIComponent(code)}`),
  equipmentHistory: (id) => request(`/equipos/${id}/historial`),
  confirmReturn: (id) => request(`/prestamos/${id}/confirmar-devolucion`, { method: 'POST' }),
  forceClose: (id, motivo) => request(`/prestamos/${id}/cierre-forzado`, { method: 'POST', body: JSON.stringify({ motivo }) }),
  scanLoan: (codigo, fin) => request('/prestamos/escanear', { method: 'POST', body: JSON.stringify({ codigo, fin }) }),
  updateLoanLocation: (id, ubicacion_id) => request(`/prestamos/${id}/ubicacion`, { method: 'PATCH', body: JSON.stringify({ ubicacion_id }) }),
  returnLoan: (id) => request(`/prestamos/${id}/devolver`, { method: 'POST' }),
  qrUrl: (id) => `${API}/equipos/${id}/qr.png`,
}
