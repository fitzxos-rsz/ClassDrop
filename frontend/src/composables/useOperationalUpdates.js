import { onBeforeUnmount, onMounted, ref } from 'vue'

const pollIntervalMs = 20_000
const refreshDebounceMs = 500

// Combina consistencia periódica con avisos inmediatos. Los avisos SSE no
// incluyen datos sensibles: siempre se vuelve a consultar la API autorizada.
export function useOperationalUpdates(load, { sse = false } = {}) {
  const connected = ref(false)
  let timer
  let source
  let queued = false

  async function refresh() {
    if (document.visibilityState !== 'visible') return
    await load()
  }

  function scheduleRefresh() {
    if (queued) return
    queued = true
    window.setTimeout(async () => {
      queued = false
      await refresh()
    }, refreshDebounceMs)
  }

  function startPolling() {
    stopPolling()
    timer = window.setInterval(refresh, pollIntervalMs)
  }
  function stopPolling() {
    if (timer) window.clearInterval(timer)
    timer = undefined
  }
  function visibilityChanged() {
    if (document.visibilityState === 'visible') {
      scheduleRefresh()
      startPolling()
    } else {
      stopPolling()
    }
  }
  function startEvents() {
    if (!sse || !window.EventSource) return
    source = new EventSource('/api/v1/notificaciones/secretaria', { withCredentials: true })
    source.addEventListener('ready', () => { connected.value = true })
    source.addEventListener('actualizacion', scheduleRefresh)
    source.onerror = () => { connected.value = false }
  }
  function stopEvents() {
    if (source) source.close()
    source = undefined
    connected.value = false
  }

  onMounted(() => {
    document.addEventListener('visibilitychange', visibilityChanged)
    startPolling()
    startEvents()
  })
  onBeforeUnmount(() => {
    document.removeEventListener('visibilitychange', visibilityChanged)
    stopPolling()
    stopEvents()
  })

  return { connected, refresh }
}
