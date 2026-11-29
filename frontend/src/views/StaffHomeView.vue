<script setup>
import { currentUser } from '../services/session'
import StaffDashboard from '../components/StaffDashboard.vue'
</script>

<template>
  <StaffDashboard v-if="currentUser" :user="currentUser" />
</template>
