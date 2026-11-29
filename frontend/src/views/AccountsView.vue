<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { api } from '../services/api'
const props = defineProps({ roleName: { type: String, required: true } })
const users = ref([]); const roles = ref([]); const loading = ref(true); const accountDialog = ref(false); const resetDialog = ref(false); const deleteDialog = ref(false); const selected = ref(null); const error = ref(''); const notice = ref(''); const search = ref(''); const saving = ref(false)
const empty = () => ({ id: '', nombre: '', usuario: '', email: '', password: '' }); const form = ref(empty()); const newPassword = ref('')
const passwordHint = 'Mínimo 8 caracteres, una mayúscula, un número y un carácter especial.'
const isPasswordCompliant = (value) => value.length >= 8 && /[A-ZÁÉÍÓÚÑ]/.test(value) && /\d/.test(value) && /[^\p{L}\p{N}\s]/u.test(value)
const title = computed(() => props.roleName === 'Administrativo' ? 'Secretarias' : props.roleName === 'SuperAdministrador' ? 'Superadministradores' : 'Docentes'); const singleTitle = computed(() => props.roleName === 'Administrativo' ? 'Secretaría' : props.roleName === 'SuperAdministrador' ? 'Superadministrador' : 'Docente'); const icon = computed(() => props.roleName === 'Administrativo' ? 'mdi-account-tie-outline' : props.roleName === 'SuperAdministrador' ? 'mdi-shield-crown-outline' : 'mdi-school-outline')
const roleId = computed(() => roles.value.find(x => x.nombre === props.roleName)?.id || '')
const visibleUsers = computed(() => users.value.filter(x => x.activo && x.roles?.includes(props.roleName) && (!search.value || `${x.nombre} ${x.usuario}`.toLowerCase().includes(search.value.toLowerCase()))))
async function load() { loading.value = true; try { const [u, r] = await Promise.all([api.users({ limit: 100 }), api.roles()]); users.value = u.items || []; roles.value = r.items || [] } catch (e) { error.value = e.message } finally { loading.value = false } }
function create() { form.value = empty(); error.value = ''; accountDialog.value = true }
function edit(user) { selected.value = user; form.value = { id: user.id, nombre: user.nombre, usuario: user.usuario, email: user.email?.endsWith('@cuenta.local') ? '' : user.email, password: '' }; error.value = ''; accountDialog.value = true }
async function save() { if (!form.value.id && !isPasswordCompliant(form.value.password)) { error.value = passwordHint; return }; saving.value = true; error.value = ''; try { if (form.value.id) { await api.updateUser(form.value.id, { nombre: form.value.nombre, usuario: form.value.usuario, email: form.value.email }) } else { await api.createUser({ nombre: form.value.nombre, usuario: form.value.usuario, email: form.value.email, password: form.value.password, roles: [roleId.value] }) } accountDialog.value = false; notice.value = `${singleTitle.value} ${form.value.id ? 'actualizado' : 'creado'} correctamente.`; await load() } catch (e) { error.value = e.message } finally { saving.value = false } }
function openReset(user) { selected.value = user; newPassword.value = ''; resetDialog.value = true }
async function resetPassword() { if (!isPasswordCompliant(newPassword.value)) { error.value = passwordHint; return }; saving.value = true; try { await api.setUserPassword(selected.value.id, newPassword.value); resetDialog.value = false; notice.value = `Contraseña de ${selected.value.nombre} restablecida.` } catch (e) { error.value = e.message } finally { saving.value = false } }
function openDelete(user) { selected.value = user; deleteDialog.value = true }
async function remove() { saving.value = true; try { await api.setUserActive(selected.value.id, false); deleteDialog.value = false; notice.value = 'Cuenta desactivada y retirada de la lista.'; await load() } catch (e) { error.value = e.message } finally { saving.value = false } }
watch(() => props.roleName, load); onMounted(load)
</script>
<template>
  <v-container class="page-container accounts-page">
    <section class="accounts-hero">
      <div>
        <div class="eyebrow"><v-icon size="15" icon="mdi-shield-account-outline" /> Superadministración</div>
        <h1>{{ title }}</h1>
        <p>Administra los accesos de {{ title.toLowerCase() }} desde un solo lugar.</p>
      </div>
      <div class="d-flex align-center ga-3">
        <div class="accounts-count"><strong>{{ visibleUsers.length }}</strong><span>{{ visibleUsers.length === 1 ? singleTitle : title }}</span></div>
        <v-btn color="primary" size="large" :prepend-icon="icon" @click="create">Agregar {{ singleTitle.toLowerCase() }}</v-btn>
      </div>
    </section>

    <v-alert v-if="notice" type="success" variant="tonal" class="mb-4" closable @click:close="notice = ''">{{ notice }}</v-alert>
    <v-alert v-if="error" type="error" variant="tonal" class="mb-4" closable @click:close="error = ''">{{ error }}</v-alert>

    <v-card class="accounts-toolbar mb-5" rounded="xl" border>
      <v-card-text class="d-flex align-center ga-3">
        <v-avatar color="primary" variant="tonal" rounded="lg"><v-icon icon="mdi-magnify" /></v-avatar>
        <v-text-field v-model="search" :label="`Buscar ${singleTitle.toLowerCase()} por nombre o usuario`" density="comfortable" variant="plain" hide-details clearable />
      </v-card-text>
    </v-card>

    <v-skeleton-loader v-if="loading" type="list-item-avatar-two-line@4" />
    <div v-else-if="visibleUsers.length" class="accounts-list">
      <v-card v-for="user in visibleUsers" :key="user.id" class="account-row" rounded="xl" border>
        <v-card-text class="d-flex align-center ga-4 pa-4">
          <v-avatar color="secondary" variant="tonal" size="48" rounded="lg"><v-icon :icon="icon" /></v-avatar>
          <div class="flex-grow-1 min-w-0">
            <div class="font-weight-bold text-body-1 text-truncate">{{ user.nombre }}</div>
            <div class="text-caption text-medium-emphasis d-flex align-center ga-1"><v-icon size="15" icon="mdi-at" />{{ user.usuario }}</div>
          </div>
          <v-chip size="small" color="success" variant="tonal" prepend-icon="mdi-check-circle-outline" class="d-none d-sm-flex">Activo</v-chip>
          <div class="account-actions d-flex ga-1">
            <v-btn icon="mdi-key-outline" variant="text" aria-label="Restablecer contraseña" @click="openReset(user)" />
            <v-btn icon="mdi-pencil-outline" variant="text" aria-label="Editar cuenta" @click="edit(user)" />
            <v-btn v-if="!user.cuenta_inicial" icon="mdi-delete-outline" color="error" variant="text" aria-label="Desactivar cuenta" @click="openDelete(user)" />
          </div>
        </v-card-text>
      </v-card>
    </div>
    <v-card v-else class="empty-accounts" rounded="xl" border>
      <v-card-text class="text-center py-12">
        <v-avatar color="primary" variant="tonal" size="58" class="mb-3"><v-icon :icon="icon" size="30" /></v-avatar>
        <div class="text-h6 font-weight-bold">Aún no hay {{ title.toLowerCase() }}</div>
        <div class="text-body-2 text-medium-emphasis mt-1">Crea la primera cuenta para habilitar su acceso.</div>
        <v-btn class="mt-5" color="primary" variant="tonal" :prepend-icon="icon" @click="create">Agregar {{ singleTitle.toLowerCase() }}</v-btn>
      </v-card-text>
    </v-card>

    <v-dialog v-model="accountDialog" max-width="580"><v-card class="account-dialog" rounded="xl"><div class="account-dialog-header"><v-avatar class="account-dialog-icon" rounded="lg" size="48"><v-icon :icon="form.id ? 'mdi-account-edit-outline' : icon" size="27" /></v-avatar><div><h2>{{ form.id ? `Editar ${singleTitle.toLowerCase()}` : `Agregar ${singleTitle.toLowerCase()}` }}</h2><p>{{ form.id ? 'Actualiza los datos de acceso del personal.' : 'Crea una cuenta con acceso seguro a la plataforma.' }}</p></div></div><v-card-text class="account-dialog-body"><v-form @submit.prevent="save"><v-text-field v-model="form.nombre" label="Nombre completo *" prepend-inner-icon="mdi-account-outline" variant="outlined" required /><v-text-field v-model="form.usuario" label="Usuario *" prefix="@" prepend-inner-icon="mdi-at" variant="outlined" required /><v-text-field v-if="!form.id" v-model="form.password" label="Contraseña *" prepend-inner-icon="mdi-lock-outline" type="password" :hint="passwordHint" persistent-hint variant="outlined" required /><v-text-field v-model="form.email" label="Correo de contacto (opcional)" prepend-inner-icon="mdi-email-outline" type="email" variant="outlined" /><div class="dialog-actions d-flex justify-end ga-3"><v-btn variant="text" @click="accountDialog = false">Cancelar</v-btn><v-btn type="submit" color="primary" :loading="saving" :disabled="!form.id && !isPasswordCompliant(form.password)" prepend-icon="mdi-content-save-outline">Guardar</v-btn></div></v-form></v-card-text></v-card></v-dialog>
    <v-dialog v-model="resetDialog" max-width="480"><v-card class="account-dialog" rounded="xl"><div class="account-dialog-header"><v-avatar class="account-dialog-icon" rounded="lg" size="48"><v-icon icon="mdi-key-variant" size="27" /></v-avatar><div><h2>Restablecer contraseña</h2><p>Asigna un nuevo acceso para {{ selected?.nombre }}.</p></div></div><v-card-text class="account-dialog-body"><v-text-field v-model="newPassword" label="Nueva contraseña *" prepend-inner-icon="mdi-lock-reset" type="password" :hint="passwordHint" persistent-hint variant="outlined" /><div class="dialog-actions d-flex justify-end ga-3"><v-btn variant="text" @click="resetDialog = false">Cancelar</v-btn><v-btn color="primary" :loading="saving" :disabled="!isPasswordCompliant(newPassword)" prepend-icon="mdi-key-variant" @click="resetPassword">Restablecer</v-btn></div></v-card-text></v-card></v-dialog>
    <v-dialog v-model="deleteDialog" max-width="480"><v-card class="account-dialog" rounded="xl"><div class="account-dialog-header"><v-avatar class="account-dialog-icon" rounded="lg" size="48"><v-icon icon="mdi-account-remove-outline" size="27" /></v-avatar><div><h2>Desactivar cuenta</h2><p>La persona perderá acceso inmediatamente. Su historial institucional se conservará.</p></div></div><v-card-text class="account-dialog-body"><p>¿Confirmas que deseas desactivar el acceso de <strong>{{ selected?.nombre }}</strong>?</p><div class="dialog-actions d-flex justify-end ga-3"><v-btn variant="text" @click="deleteDialog = false">Cancelar</v-btn><v-btn color="error" :loading="saving" prepend-icon="mdi-account-off-outline" @click="remove">Sí, desactivar</v-btn></div></v-card-text></v-card></v-dialog>
  </v-container>
</template>
