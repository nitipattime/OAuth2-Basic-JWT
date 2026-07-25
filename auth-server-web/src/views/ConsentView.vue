<script setup>
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getSession, getClientInfo, decide } from '../api/auth'

const route = useRoute()
const router = useRouter()

const clientId = route.query.client_id
const redirectUri = route.query.redirect_uri
const state = route.query.state || ''
const scope = route.query.scope || ''

const status = ref('loading') // loading | ready | error | deciding
const errorMsg = ref('')
const client = ref(null)

const scopeDescriptions = {
  profile: 'ชื่อและอีเมลของคุณ',
}

onMounted(async () => {
  if (!clientId || !redirectUri) {
    status.value = 'error'
    errorMsg.value = 'ลิงก์ authorize ไม่ถูกต้อง: ขาด client_id หรือ redirect_uri'
    return
  }

  const session = await getSession()
  if (!session.logged_in) {
    // ยังไม่ login -> เด้งไปหน้า login ก่อน แล้วค่อยวนกลับมาที่หน้านี้พร้อม query เดิม
    router.push(`/login?redirect=${encodeURIComponent(route.fullPath)}`)
    return
  }

  try {
    client.value = await getClientInfo(clientId, redirectUri)
    status.value = 'ready'
  } catch (e) {
    status.value = 'error'
    errorMsg.value = e.message
  }
})

async function respond(approve) {
  status.value = 'deciding'
  try {
    const result = await decide({
      clientId,
      redirectUri,
      state,
      scope: scope || (client.value?.scopes || []).join(' '),
      approve,
    })
    // System A ทำหน้าที่แค่บอกว่าจะไปไหนต่อ -> browser เป็นคนพาไปจริงๆ (redirect กลับ System B)
    window.location.href = result.redirect_to
  } catch (e) {
    status.value = 'error'
    errorMsg.value = e.message
  }
}
</script>

<template>
  <div class="card">
    <div v-if="status === 'loading'">กำลังตรวจสอบ...</div>

    <div v-else-if="status === 'error'">
      <h2 style="font-size: 1.1rem; color: var(--danger)">ไม่สามารถดำเนินการต่อได้</h2>
      <p class="error-text">{{ errorMsg }}</p>
    </div>

    <div v-else>
      <h1 style="font-size: 1.2rem; margin: 0 0 0.3rem">คำขอสิทธิ์เข้าถึง</h1>
      <p style="color: var(--ink-soft); font-size: 0.88rem; margin: 0 0 1.2rem">
        <strong>{{ client.name }}</strong> ต้องการเข้าถึงข้อมูลของคุณ
      </p>

      <div class="manifest">
        <div class="manifest__row" v-for="s in client.scopes" :key="s">
          <span class="manifest__check">✓</span>
          <span>{{ scopeDescriptions[s] || s }}</span>
          <code class="manifest__tag">{{ s }}</code>
        </div>
      </div>

      <div style="display: flex; gap: 0.6rem; margin-top: 1.4rem">
        <button class="btn btn-ghost" :disabled="status === 'deciding'" @click="respond(false)">
          ปฏิเสธ
        </button>
        <button class="btn btn-primary" :disabled="status === 'deciding'" @click="respond(true)">
          อนุญาต
        </button>
      </div>

      <p class="hint">คุณจะถูกพากลับไปที่ {{ client.name }} หลังจากตัดสินใจ</p>
    </div>
  </div>
</template>

<style scoped>
.manifest {
  border: 1px solid var(--border);
  border-radius: 10px;
  background: #fafbff;
  padding: 0.4rem 0.9rem;
}

.manifest__row {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  padding: 0.55rem 0;
  font-size: 0.88rem;
  border-bottom: 1px dashed var(--border);
}

.manifest__row:last-child {
  border-bottom: none;
}

.manifest__check {
  color: var(--accent);
  font-weight: 700;
}

.manifest__tag {
  margin-left: auto;
  font-family: var(--font-mono);
  font-size: 0.72rem;
  color: var(--ink-soft);
  background: #eef0fa;
  padding: 0.15rem 0.4rem;
  border-radius: 5px;
}
</style>
