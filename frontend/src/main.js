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
    primary: '#D9824B', secondary: '#91A883', accent: '#9FC4D8', surface: '#FFFDFC', background: '#FFF7EF', error: '#C97963', warning: '#D9A14A', info: '#88B5C9', success: '#7E9D75',
  } } } },
})

createApp(App).use(router).use(vuetify).mount('#app')
