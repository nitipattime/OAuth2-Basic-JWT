<script setup>
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { login } from '../api/auth'

const route = useRoute()
const router = useRouter()

const email = ref('user@example.com') // ใส่ค่า default ไว้ให้ทดสอบง่ายๆ (โปรดลบออกใน production!)
const password = ref('password123')
const error = ref('')
const loading = ref(false)

async function handleSubmit() {
  error.value = ''
  loading.value = true
  try {
    await login(email.value, password.value)
    // login สำเร็จ -> กลับไปที่หน้าเดิมที่ตั้งใจจะมา (เช่น /authorize?client_id=...)
    const redirectTo = route.query.redirect ? decodeURIComponent(route.query.redirect) : '/authorize'
    router.push(redirectTo)
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="card">
    <h1 style="font-size: 1.3rem; margin: 0 0 0.3rem">เข้าสู่ระบบ</h1>
    <p style="color: var(--ink-soft); font-size: 0.88rem; margin: 0 0 1.4rem">
      ยืนยันตัวตนกับ System A ก่อนไปต่อ
    </p>

    <form @submit.prevent="handleSubmit">
      <div class="field">
        <label for="email">อีเมล</label>
        <input id="email" v-model="email" type="email" required autocomplete="username" />
      </div>
      <div class="field">
        <label for="password">รหัสผ่าน</label>
        <input id="password" v-model="password" type="password" required autocomplete="current-password" />
      </div>

      <button class="btn btn-primary" type="submit" :disabled="loading">
        {{ loading ? 'กำลังเข้าสู่ระบบ...' : 'เข้าสู่ระบบ' }}
      </button>

      <p v-if="error" class="error-text">{{ error }}</p>
    </form>

    <p class="hint">ทดสอบด้วยบัญชี: <code>user@example.com</code> / <code>password123</code></p>
  </div>
</template>
