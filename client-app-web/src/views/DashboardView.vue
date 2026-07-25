<script setup>
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { getProfile, logout } from '../api/client'

const router = useRouter()

const status = ref('loading') // loading | ready | error
const profile = ref(null)
const errorMsg = ref('')

onMounted(async () => {
  try {
    profile.value = await getProfile()
    status.value = 'ready'
  } catch (e) {
    status.value = 'error'
    errorMsg.value = e.message
  }
})

async function handleLogout() {
  await logout()
  router.push('/')
}
</script>

<template>
  <div class="card">
    <div v-if="status === 'loading'">กำลังโหลดโปรไฟล์...</div>

    <div v-else-if="status === 'error'">
      <h2 style="font-size: 1.1rem; color: var(--danger)">โหลดโปรไฟล์ไม่สำเร็จ</h2>
      <p class="error-text">{{ errorMsg }}</p>
      <p class="hint">มักเกิดจาก access_token หมดอายุ (15 นาที) ลอง login ใหม่</p>
      <button class="btn btn-ghost" style="margin-top: 1rem" @click="router.push('/')">
        กลับหน้าแรก
      </button>
    </div>

    <div v-else>
      <h1 style="font-size: 1.2rem; margin: 0 0 0.3rem">ยินดีต้อนรับ 🎉</h1>
      <p style="color: var(--ink-soft); font-size: 0.88rem; margin: 0 0 1.2rem">
        ข้อมูลนี้ดึงมาจาก System A ผ่าน access_token แบบสดๆ
      </p>

      <div class="profile-box">
        <div class="profile-row">
          <span>ชื่อ</span>
          <span>{{ profile.name }}</span>
        </div>
        <div class="profile-row">
          <span>อีเมล</span>
          <span>{{ profile.email }}</span>
        </div>
        <div class="profile-row">
          <span>User ID (sub)</span>
          <code>{{ profile.sub }}</code>
        </div>
      </div>

      <button class="btn btn-ghost" style="width: 100%; margin-top: 1.4rem" @click="handleLogout">
        ออกจากระบบ (เฉพาะ System B)
      </button>
    </div>
  </div>
</template>

<style scoped>
.profile-box {
  border: 1px solid var(--border);
  border-radius: 10px;
  background: #fffafb;
  padding: 0.2rem 0.9rem;
}
</style>
