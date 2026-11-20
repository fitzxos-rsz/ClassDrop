<script setup>
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, setCsrfToken } from './services/api'

const route = useRoute(); const router = useRouter(); const drawer = ref(true)
const user = ref(null)
const isPublic = computed(() => route.meta.public)
const isStaff = computed(() => user.value?.permisos?.includes('gestionar_equipos'))
const isSuperAdmin = computed(() => user.value?.permisos?.includes('gestionar_cuentas'))
const nav = computed(() => isSuperAdmin.value ? [
  { title: 'Secretarias', icon: 'mdi-account-tie-outline', to: '/cuentas/secretarias' },
  { title: 'Docentes', icon: 'mdi-school-outline', to: '/cuentas/docentes' },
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
async function loadUser() { try { user.value = (await api.me()).usuario } catch { user.value = null } }
async function logout() { try { await api.logout() } finally { setCsrfToken(''); user.value = null; router.push('/login') } }
</script>

<template>
  <v-app>
    <template v-if="!isPublic">
      <v-app-bar color="primary" density="comfortable" elevation="1">
        <v-app-bar-nav-icon class="d-md-none" @click="drawer = !drawer" />
        <v-icon class="ml-2 mr-2" icon="mdi-lan-connect" />
        <v-app-bar-title class="font-weight-bold">Préstamo de equipos</v-app-bar-title>
        <v-btn icon="mdi-account-circle-outline" aria-label="Abrir perfil" @click="loadUser" />
        <v-btn icon="mdi-logout" aria-label="Cerrar sesión" @click="logout" />
      </v-app-bar>
      <v-navigation-drawer v-model="drawer" :permanent="$vuetify.display.mdAndUp" :temporary="!$vuetify.display.mdAndUp" width="270">
        <div class="pa-5 brand-block">
          <div class="d-flex align-center ga-2 mb-4">
            <v-avatar color="primary" size="34" rounded="lg"><v-icon icon="mdi-lan-connect" /></v-avatar>
            <div class="font-weight-black brand-name">Préstamo de equipos</div>
          </div>
          <div class="text-overline text-medium-emphasis">PLATAFORMA UNIVERSITARIA</div>
          <div class="text-h6 font-weight-bold">{{ isSuperAdmin ? 'Superadministración' : isStaff ? 'Control de materiales' : 'Gestión simple' }}</div>
          <div class="text-caption">{{ isSuperAdmin ? 'Gestiona accesos del personal' : isStaff ? 'Recepción y resguardo' : 'Equipos para tu clase' }}</div>
        </div>
        <v-list nav density="comfortable" color="primary">
          <template v-for="item in nav" :key="item.title"><v-list-subheader v-if="item.heading" class="font-weight-bold text-caption">{{ item.title }}</v-list-subheader><v-list-item v-else :to="item.to" :prepend-icon="item.icon" :title="item.title" rounded="lg" /></template>
        </v-list>
      </v-navigation-drawer>
    </template>
    <v-main :class="{ 'login-main': isPublic }">
      <router-view @user-loaded="user = $event" />
    </v-main>
    <v-bottom-navigation v-if="!isPublic" class="d-md-none" color="primary" grow elevation="8">
      <v-btn v-for="item in navLinks.slice(0, 4)" :key="item.to" :to="item.to" :icon="item.icon" :value="item.to"><span>{{ item.title }}</span></v-btn>
    </v-bottom-navigation>
  </v-app>
</template>
