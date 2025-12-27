import './assets/main.css'

import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { globalLoader } from 'vue-global-loader'
import { createNotivue } from 'notivue'

import App from './App.vue'
import router from './router'

import 'notivue/notification.css'
import 'notivue/animations.css'

const notivue = createNotivue({ position: 'top-center' })
const app = createApp(App)

app.use(createPinia())
app.use(router)

app.use(notivue)
app.use(globalLoader)

app.mount('#app')
