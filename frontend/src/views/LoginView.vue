<script setup>
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, setCsrfToken } from '../services/api'
const router = useRouter(); const route = useRoute(); const emit = defineEmits(['user-loaded'])
const username = ref(''); const password = ref(''); const visible = ref(false); const loading = ref(false); const error = ref('')
async function login() {
  error.value = ''; loading.value = true
  try { const data = await api.login(username.value, password.value); setCsrfToken(data.csrf_token); emit('user-loaded', data.usuario); const redirect = typeof route.query.redirect === 'string' && route.query.redirect.startsWith('/') ? route.query.redirect : (data.usuario.permisos?.includes('gestionar_cuentas') ? '/cuentas/secretarias' : '/'); router.push(redirect) }
  catch (e) { error.value = e.message }
  finally { loading.value = false }
}
</script>
<template>
  <div class="login-stage">
    <div class="login-orb orb-one" /><div class="login-orb orb-two" /><div class="login-orb orb-three" />
    <div class="login-ribbon ribbon-one" /><div class="login-ribbon ribbon-two" /><div class="login-squiggle squiggle-one">〰</div><div class="login-squiggle squiggle-two">〰</div>
    <main class="login-scene">
      <div class="login-backdrop" />
      <v-card class="login-card" rounded="xl" elevation="0">
        <v-card-text class="login-card-content">
          <div class="login-logo"><v-icon icon="mdi-projector-screen-variant-outline" size="28" /></div>
          <div class="text-overline login-overline">PLATAFORMA UNIVERSITARIA</div>
          <h1 class="login-title">Préstamo de equipos</h1>
          <p class="login-subtitle">Accede para gestionar tus materiales académicos.</p>
          <v-alert v-if="error" type="error" variant="tonal" density="compact" class="mb-4" :text="error" />
          <v-form @submit.prevent="login">
            <label class="login-label" for="login-username">Usuario</label>
            <v-text-field id="login-username" v-model="username" autocomplete="username" placeholder="Tu usuario" prepend-inner-icon="mdi-account-outline" variant="solo" density="comfortable" hide-details required class="mb-4" />
            <label class="login-label" for="login-password">Contraseña</label>
            <v-text-field id="login-password" v-model="password" :type="visible ? 'text' : 'password'" autocomplete="current-password" placeholder="Tu contraseña" prepend-inner-icon="mdi-lock-outline" :append-inner-icon="visible ? 'mdi-eye-off-outline' : 'mdi-eye-outline'" @click:append-inner="visible = !visible" variant="solo" density="comfortable" hide-details required class="mb-5" />
            <v-btn type="submit" class="login-submit" size="large" block :loading="loading">Ingresar</v-btn>
          </v-form>
          <p class="login-help"><v-icon icon="mdi-shield-check-outline" size="15" /> Acceso seguro para personal autorizado</p>
        </v-card-text>
      </v-card>
    </main>
  </div>
</template>
