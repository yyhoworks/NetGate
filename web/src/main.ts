import { createApp } from 'vue'
import './theme/tokens.css'
import App from './App.vue'
import { router } from './router'

createApp(App).use(router).mount('#app')
