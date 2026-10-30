<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, setCsrfToken } from '../services/api'
const router = useRouter(); const emit = defineEmits(['user-loaded'])
const email = ref(''); const password = ref(''); const visible = ref(false); const loading = ref(false); const error = ref('')
async function login() {
  error.value = ''; loading.value = true
  try { const data = await api.login(email.value, password.value); setCsrfToken(data.csrf_token); emit('user-loaded', data.usuario); router.push('/') }
  catch (e) { error.value = e.message }
  finally { loading.value = false }
}
</script>
<template>
  <v-container class="fill-height login-wrap" fluid>
    <v-row justify="center" align="center"><v-col cols="12" sm="9" md="7" lg="5" xl="4">
      <v-card class="login-card" rounded="xl" elevation="8">
        <div class="login-heading pa-8 pb-7 text-center">
          <v-avatar color="white" size="58"><v-icon color="primary" icon="mdi-projector-screen" size="34" /></v-avatar>
          <h1 class="text-h5 font-weight-bold mt-4">Préstamo de equipos</h1>
          <p class="mb-0 mt-2 text-body-2">Gestiona tus recursos académicos desde cualquier dispositivo.</p>
        </div>
        <v-card-text class="pa-7 pa-sm-9">
          <h2 class="text-h6 font-weight-bold mb-1">Bienvenido</h2><p class="text-body-2 text-medium-emphasis mb-6">Ingresa con tu cuenta institucional.</p>
          <v-alert v-if="error" type="error" variant="tonal" density="compact" class="mb-5" :text="error" />
          <v-form @submit.prevent="login"><v-text-field v-model="email" label="Correo institucional" type="email" autocomplete="email" prepend-inner-icon="mdi-email-outline" variant="outlined" density="comfortable" required />
            <v-text-field v-model="password" label="Contraseña" :type="visible ? 'text' : 'password'" autocomplete="current-password" prepend-inner-icon="mdi-lock-outline" :append-inner-icon="visible ? 'mdi-eye-off-outline' : 'mdi-eye-outline'" @click:append-inner="visible = !visible" variant="outlined" density="comfortable" required />
            <v-btn type="submit" color="primary" size="large" block :loading="loading" class="mt-2">Iniciar sesión</v-btn>
          </v-form>
        </v-card-text>
      </v-card>
    </v-col></v-row>
  </v-container>
</template>
