<script setup>
import { computed, onMounted, ref } from 'vue'
import { api } from '../services/api'
const emit = defineEmits(['user-loaded']); const user = ref(null); const catalog = ref([]); const reservations = ref([]); const loading = ref(true)
const greeting = computed(() => { const h = new Date().getHours(); return h < 12 ? 'Buenos días' : h < 19 ? 'Buenas tardes' : 'Buenas noches' })
onMounted(async () => { try { const me = await api.me(); user.value = me.usuario; emit('user-loaded', me.usuario); const [eq, rs] = await Promise.all([api.catalog({ limit: 100 }), api.myReservations()]); catalog.value = eq.items || []; reservations.value = rs.items || [] } finally { loading.value = false } })
const available = computed(() => catalog.value.filter(x => x.estado === 'disponible').length)
</script>
<template>
  <v-container class="page-container">
    <v-skeleton-loader v-if="loading" type="heading, card, card" />
    <template v-else>
      <section class="mb-7"><div class="d-flex align-center justify-space-between"><div><div class="text-body-2 text-medium-emphasis">{{ new Date().toLocaleDateString('es-MX', { weekday: 'long', day: 'numeric', month: 'long' }) }}</div><h1 class="text-h4 font-weight-bold mt-1">{{ greeting }}<span v-if="user">, {{ user.nombre.split(' ')[0] }}</span></h1><p class="text-body-1 text-medium-emphasis mt-2 mb-0">Encuentra el equipo que necesitas para tu clase.</p></div><v-avatar color="primary" variant="tonal" size="54"><v-icon icon="mdi-account" /></v-avatar></div></section>
      <v-row class="mb-4"><v-col cols="6" sm="3"><v-card class="stat-card" rounded="lg" border><v-card-text><v-icon color="secondary" icon="mdi-check-circle-outline" /><div class="text-h5 font-weight-bold mt-3">{{ available }}</div><div class="text-caption text-medium-emphasis">Disponibles</div></v-card-text></v-card></v-col><v-col cols="6" sm="3"><v-card class="stat-card" rounded="lg" border><v-card-text><v-icon color="accent" icon="mdi-calendar-check-outline" /><div class="text-h5 font-weight-bold mt-3">{{ reservations.length }}</div><div class="text-caption text-medium-emphasis">Mis reservas</div></v-card-text></v-card></v-col></v-row>
      <v-card class="hero-card mb-7" rounded="xl"><v-card-text class="pa-6 pa-sm-8"><v-row align="center"><v-col cols="12" sm="8"><div class="text-overline">LISTO PARA TU PRÓXIMA CLASE</div><h2 class="text-h5 font-weight-bold">Consulta equipos en tiempo real</h2><p class="mb-5">Revisa la disponibilidad y reserva en minutos.</p><v-btn to="/catalogo" color="white" variant="flat" append-icon="mdi-arrow-right">Ver disponibilidad</v-btn></v-col><v-col class="text-center d-none d-sm-block"><v-icon icon="mdi-projector-screen-outline" size="105" /></v-col></v-row></v-card-text></v-card>
      <div class="d-flex align-center justify-space-between mb-3"><h2 class="text-h6 font-weight-bold">Próximas reservas</h2><v-btn to="/reservas" variant="text" color="primary">Ver todas</v-btn></div>
      <v-card rounded="lg" border><v-list v-if="reservations.length" lines="two"><v-list-item v-for="item in reservations.slice(0, 3)" :key="item.id" prepend-icon="mdi-calendar-clock-outline"><v-list-item-title class="font-weight-medium">{{ item.recurso }}</v-list-item-title><v-list-item-subtitle>{{ item.fecha }} · {{ item.horario }}</v-list-item-subtitle><template #append><v-chip size="small" color="secondary" variant="tonal">{{ item.estado }}</v-chip></template></v-list-item></v-list><v-card-text v-else class="text-center py-8 text-medium-emphasis"><v-icon icon="mdi-calendar-blank-outline" size="38" class="mb-2" /><div>Aún no tienes reservas programadas.</div><v-btn to="/catalogo" color="primary" variant="text" class="mt-2">Buscar equipos</v-btn></v-card-text></v-card>
    </template>
  </v-container>
</template>
