import { createRouter, createWebHistory } from 'vue-router'
import LoginView from '../views/LoginView.vue'
import ConsentView from '../views/ConsentView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', name: 'login', component: LoginView },
    // /authorize คือหน้าที่ System B ส่ง user มาที่ครั้งแรก (พร้อม client_id, redirect_uri, state)
    { path: '/authorize', name: 'authorize', component: ConsentView },
    { path: '/', redirect: '/authorize' },
  ],
})

export default router
