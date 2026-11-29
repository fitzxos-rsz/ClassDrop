<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, setCsrfToken } from './services/api'
import { clearSession, currentUser, hasPermission, restoreSession, sessionReady } from './services/session'

const route = useRoute(); const router = useRouter(); const drawer = ref(true)
const user = currentUser
const isPublic = computed(() => route.meta.public)
const isStaff = computed(() => hasPermission(user.value, 'gestionar_equipos'))
const isSuperAdmin = computed(() => hasPermission(user.value, 'gestionar_cuentas'))
const nav = computed(() => isSuperAdmin.value ? [
  { title: 'Inicio', icon: 'mdi-view-dashboard-outline', to: '/superadministracion' },
  { title: 'Secretarias', icon: 'mdi-account-tie-outline', to: '/cuentas/secretarias' },
  { title: 'Docentes', icon: 'mdi-school-outline', to: '/cuentas/docentes' },
  { title: 'Superadministradores', icon: 'mdi-shield-crown-outline', to: '/cuentas/superadministradores' },
  { title: 'Control', icon: 'mdi-clipboard-pulse-outline', to: '/control' },
  { title: 'Inventario', icon: 'mdi-package-variant-closed-plus', to: '/inventario' },
  { title: 'Pendientes', icon: 'mdi-clipboard-alert-outline', to: '/pendientes' },
  { title: 'Reservas', icon: 'mdi-calendar-clock-outline', to: '/reservas' },
] : isStaff.value ? [
  { title: 'Control', icon: 'mdi-view-dashboard-outline', to: '/' },
  { title: 'Inventario', icon: 'mdi-package-variant-closed-plus', to: '/inventario' },
  { title: 'Pendientes', icon: 'mdi-clipboard-alert-outline', to: '/pendientes' },
  { title: 'Reservas', icon: 'mdi-calendar-clock-outline', to: '/reservas' },
] : [
  { title: 'Inicio', icon: 'mdi-view-dashboard-outline', to: '/' },
  { title: 'Escanear', icon: 'mdi-qrcode-scan', to: '/solicitar' },
  { title: 'Disponibilidad', icon: 'mdi-projector-screen-outline', to: '/catalogo' },
  { title: 'Mi actividad', icon: 'mdi-calendar-clock-outline', to: '/actividad' },
])
const navLinks = computed(() => nav.value.filter((item) => !item.heading))
async function loadUser() { await restoreSession() }
async function logout() { try { await api.logout() } finally { setCsrfToken(''); clearSession(); router.push('/login') } }
onMounted(restoreSession)
</script>

<template>
  <v-app>
    <template v-if="sessionReady && !isPublic">
      <v-app-bar class="main-app-bar" density="comfortable" elevation="0">
        <v-app-bar-nav-icon class="d-md-none" @click="drawer = !drawer" />
        <v-avatar class="app-mark ml-2 mr-2" size="34" rounded="lg"><v-icon icon="mdi-cube-outline" /></v-avatar>
        <v-app-bar-title class="font-weight-bold">Préstamo de equipos</v-app-bar-title>
        <v-btn icon="mdi-bell-outline" aria-label="Ver notificaciones" />
        <v-btn class="account-top-button d-none d-sm-flex" prepend-icon="mdi-account-circle-outline" variant="text" to="/perfil">{{ user?.nombre || 'Mi cuenta' }}</v-btn>
        <v-btn icon="mdi-logout" aria-label="Cerrar sesión" @click="logout" />
      </v-app-bar>
      <v-navigation-drawer v-model="drawer" class="main-drawer" :permanent="$vuetify.display.mdAndUp" :temporary="!$vuetify.display.mdAndUp" width="282">
        <div class="pa-5 brand-block">
          <div class="d-flex align-center ga-2 mb-4">
            <v-avatar class="drawer-mark" size="38" rounded="lg"><v-icon icon="mdi-cube-outline" /></v-avatar>
            <div class="font-weight-black brand-name">Préstamo de equipos</div>
          </div>
          <div class="text-overline text-medium-emphasis">PLATAFORMA UNIVERSITARIA</div>
          <div class="text-h6 font-weight-bold">{{ isSuperAdmin ? 'Superadministración' : isStaff ? 'Control de materiales' : 'Gestión simple' }}</div>
          <div class="text-caption">{{ isSuperAdmin ? 'Gestiona accesos del personal' : isStaff ? 'Recepción y resguardo' : 'Equipos para tu clase' }}</div>
        </div>
        <div class="drawer-section-label">MENÚ PRINCIPAL</div>
        <v-list nav density="comfortable" color="primary" class="drawer-nav">
          <template v-for="item in nav" :key="item.title"><v-list-subheader v-if="item.heading" class="font-weight-bold text-caption">{{ item.title }}</v-list-subheader><v-list-item v-else :to="item.to" :prepend-icon="item.icon" :title="item.title" rounded="lg" /></template>
        </v-list>
      </v-navigation-drawer>
    </template>
    <v-main :class="{ 'login-main': isPublic }">
      <v-container v-if="!sessionReady && !isPublic" class="page-container"><v-skeleton-loader type="heading, card, card" /></v-container>
      <router-view v-else />
    </v-main>
    <v-bottom-navigation v-if="sessionReady && !isPublic" class="d-md-none" color="primary" grow elevation="8">
      <v-btn v-for="item in navLinks.slice(0, 4)" :key="item.to" :to="item.to" :icon="item.icon" :value="item.to"><span>{{ item.title }}</span></v-btn>
    </v-bottom-navigation>
  </v-app>
</template>
