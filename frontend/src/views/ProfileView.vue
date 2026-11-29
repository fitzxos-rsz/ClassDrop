<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, setCsrfToken } from '../services/api'
import { clearSession, currentUser } from '../services/session'

const router = useRouter()
const password = ref('')
const confirmation = ref('')
const saving = ref(false)
const error = ref('')
const passwordHint = 'Mínimo 8 caracteres, una mayúscula, un número y un carácter especial.'
const valid = (value) => value.length >= 8 && /[A-ZÁÉÍÓÚÑ]/.test(value) && /\d/.test(value) && /[^\p{L}\p{N}\s]/u.test(value)

async function changePassword() {
  error.value = ''
  if (!valid(password.value)) { error.value = passwordHint; return }
  if (password.value !== confirmation.value) { error.value = 'Las contraseñas no coinciden.'; return }
  saving.value = true
  try {
    await api.changeMyPassword(password.value)
    clearSession(); setCsrfToken('')
    await router.replace({ name: 'login', query: { changed: '1' } })
  } catch (e) { error.value = e.message } finally { saving.value = false }
}
</script>

<template>
  <v-container class="page-container" max-width="720">
    <section class="accounts-hero mb-5">
      <div>
        <div class="eyebrow"><v-icon size="15" icon="mdi-account-cog-outline" /> Cuenta</div>
        <h1>Mi perfil</h1>
        <p>Administra tu acceso personal a la plataforma.</p>
      </div>
    </section>
    <v-card rounded="xl" border class="mb-5"><v-card-text class="pa-5">
      <div class="text-h6 font-weight-bold">{{ currentUser?.nombre }}</div>
      <div class="text-body-2 text-medium-emphasis">@{{ currentUser?.usuario }} · {{ currentUser?.roles?.join(', ') }}</div>
    </v-card-text></v-card>
    <v-card rounded="xl" border><v-card-text class="pa-5">
      <h2 class="text-h6 font-weight-bold mb-1">Cambiar contraseña</h2>
      <p class="text-body-2 text-medium-emphasis mb-5">Al guardar, se cerrará tu sesión en todos los dispositivos y tendrás que iniciar sesión de nuevo.</p>
      <v-alert v-if="error" type="error" variant="tonal" class="mb-4">{{ error }}</v-alert>
      <v-form @submit.prevent="changePassword">
        <v-text-field v-model="password" type="password" label="Nueva contraseña" :hint="passwordHint" persistent-hint variant="outlined" class="mb-3" autocomplete="new-password" />
        <v-text-field v-model="confirmation" type="password" label="Confirmar nueva contraseña" variant="outlined" autocomplete="new-password" />
        <v-btn color="primary" type="submit" :loading="saving" :disabled="!valid(password) || password !== confirmation" prepend-icon="mdi-lock-reset">Actualizar contraseña</v-btn>
      </v-form>
    </v-card-text></v-card>
  </v-container>
</template>
