<script setup>
import { currentUser } from '../services/session'
import ProfessorDashboard from '../components/ProfessorDashboard.vue'
</script>

<template>
  <ProfessorDashboard v-if="currentUser" :user="currentUser" />
</template>
