import { createApp, type Plugin } from 'vue'
import { createPinia } from 'pinia'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import App from './App.vue'
import router from './router'
import './styles.css'

const application = createApp(App)
const capabilities: Plugin[] = [createPinia(), router, ElementPlus]

for (const capability of capabilities) application.use(capability)

application.config.errorHandler = (error, _instance, info) => {
  console.error('quality workspace failed', { error, info })
}
application.mount(document.querySelector<HTMLElement>('#app') ?? document.body)
