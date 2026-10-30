import { createApp } from 'vue'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import '@mdi/font/css/materialdesignicons.css'
import 'vuetify/styles'
import './styles.css'
import App from './App.vue'
import router from './router'

const vuetify = createVuetify({
  components,
  directives,
  theme: { defaultTheme: 'universityTheme', themes: { universityTheme: { dark: false, colors: {
    primary: '#0B3A6E', secondary: '#047857', accent: '#F59E0B', surface: '#FFFFFF', background: '#F5F7FA', error: '#B42318',
  } } } },
})

createApp(App).use(router).use(vuetify).mount('#app')
