<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../services/api'
import ProfessorDashboard from '../components/ProfessorDashboard.vue'
import StaffDashboard from '../components/StaffDashboard.vue'
const emit = defineEmits(['user-loaded']); const user = ref(null); const loading = ref(true)
onMounted(async () => { try { user.value = (await api.me()).usuario; emit('user-loaded', user.value) } finally { loading.value = false } })
</script>
<template>
  <v-container v-if="loading" class="page-container"><v-skeleton-loader type="heading, card, card" /></v-container>
  <StaffDashboard v-else-if="user?.permisos?.includes('gestionar_equipos')" :user="user" />
  <ProfessorDashboard v-else :user="user" />
</template>
