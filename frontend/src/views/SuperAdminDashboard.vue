<script setup>
import { computed, onMounted, ref } from 'vue'
import { api } from '../services/api'
import { currentUser } from '../services/session'

const users = ref([])
const loading = ref(true)
const secretaries = computed(() => users.value.filter(user => user.roles?.includes('Administrativo')).length)
const teachers = computed(() => users.value.filter(user => user.roles?.includes('Profesor')).length)
const active = computed(() => users.value.filter(user => user.activo).length)

onMounted(async () => {
  try { users.value = (await api.users({ limit: 100 })).items || [] } finally { loading.value = false }
})
</script>

<template>
  <v-container class="page-container dashboard-page">
    <v-skeleton-loader v-if="loading" type="heading, card, card" />
    <template v-else>
      <section class="dashboard-heading mb-6">
        <div>
          <div class="eyebrow"><v-icon icon="mdi-shield-crown-outline" size="15" /> SUPERADMINISTRACIÓN</div>
          <h1>Hola, {{ currentUser?.nombre?.split(' ')[0] }}</h1>
          <p>Administra accesos y supervisa la operación completa de la plataforma.</p>
        </div>
        <v-chip color="secondary" variant="tonal" prepend-icon="mdi-shield-check-outline" size="small">Acceso completo</v-chip>
      </section>
      <v-row class="dashboard-stats mb-6">
        <v-col cols="6" sm="4"><v-card class="metric-card" rounded="xl" border><v-card-text><v-avatar color="primary" variant="tonal" rounded="lg"><v-icon icon="mdi-account-group-outline" /></v-avatar><div class="metric-number">{{ active }}</div><div class="metric-label">Cuentas activas</div></v-card-text></v-card></v-col>
        <v-col cols="6" sm="4"><v-card class="metric-card" rounded="xl" border><v-card-text><v-avatar color="secondary" variant="tonal" rounded="lg"><v-icon icon="mdi-account-tie-outline" /></v-avatar><div class="metric-number">{{ secretaries }}</div><div class="metric-label">Secretarías</div></v-card-text></v-card></v-col>
        <v-col cols="6" sm="4"><v-card class="metric-card" rounded="xl" border><v-card-text><v-avatar color="accent" variant="tonal" rounded="lg"><v-icon icon="mdi-school-outline" /></v-avatar><div class="metric-number">{{ teachers }}</div><div class="metric-label">Docentes</div></v-card-text></v-card></v-col>
      </v-row>
      <v-row>
        <v-col cols="12" md="6"><v-card rounded="xl" class="staff-action-card h-100"><v-card-text class="pa-6"><v-avatar class="action-icon" rounded="lg"><v-icon icon="mdi-account-cog-outline" size="28" /></v-avatar><h2>Gestionar cuentas</h2><p>Crea, edita o desactiva cuentas de Secretaría y Docentes.</p><v-btn to="/cuentas/secretarias" color="white" variant="flat">Abrir cuentas</v-btn></v-card-text></v-card></v-col>
        <v-col cols="12" md="6"><v-card rounded="xl" class="staff-alert-card h-100" border><v-card-text class="pa-6"><v-avatar class="action-icon action-icon-light" rounded="lg"><v-icon icon="mdi-view-dashboard-outline" size="28" /></v-avatar><h2>Operación de materiales</h2><p>Consulta inventario, préstamos, reservas y pendientes operativos.</p><v-btn to="/control" color="primary" variant="flat">Abrir control</v-btn></v-card-text></v-card></v-col>
      </v-row>
    </template>
  </v-container>
</template>
