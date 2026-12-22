import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { Quasar, Notify, Dialog, Dark, Loading } from 'quasar'
import '@quasar/extras/material-icons/material-icons.css'
import 'quasar/dist/quasar.css'
import './assets/css/bible.css'
import App from './App.vue'
import { initBridge } from './bridge/wails'

async function bootstrap() {
  try {
    await initBridge()
  } catch (err) {
    console.warn('Web bridge init warning:', err)
  }
  const app = createApp(App)
  app.use(createPinia())
  app.use(Quasar, {
    plugins: { Notify, Dialog, Dark, Loading },
  })
  app.mount('#app')
}

void bootstrap()
