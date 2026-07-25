<script setup>
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getMe, loginUrl } from '../api/client'

const route = useRoute()
const router = useRouter()

const checking = ref(true)
const deniedError = ref(route.query.error === 'access_denied')

onMounted(async () => {
  const me = await getMe()
  if (me.logged_in) {
    router.push('/dashboard')
    return
  }
  checking.value = false
})

function handleLogin() {
  // full-page redirect ไป backend ของเราเอง (:8000/login)
  // backend จะเป็นคนสร้าง state แล้ว redirect ต่อไป System A ให้เอง
  window.location.href = loginUrl()
}
</script>

<template>
  <div class="card" v-if="!checking">
    <h1 style="font-size: 1.3rem; margin: 0 0 0.4rem">Client App Demo</h1>
    <p style="color: var(--ink-soft); font-size: 0.9rem; margin: 0 0 1.4rem">
      แอปนี้ไม่มีระบบ login เป็นของตัวเอง — ใช้ตัวตนจาก <strong>System A</strong> แทน
    </p>

    <button class="btn btn-primary" style="width: 100%" @click="handleLogin">
      Login with System A
    </button>

    <p v-if="deniedError" class="error-text">คุณปฏิเสธคำขอเข้าถึงข้อมูล เลยยังเข้าใช้งานไม่ได้</p>

    <p class="hint">
      กดปุ่มนี้แล้วจะถูกพาไปหน้า login/consent ของ System A (คนละโดเมน/พอร์ตกันจริงๆ)
      พอกด Allow จะถูกพากลับมาที่นี่พร้อม session ที่ login ค้างไว้
    </p>
  </div>
</template>
