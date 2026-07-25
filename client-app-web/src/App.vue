<script setup>
</script>

<template>
  <div class="shell">
    <header class="shell__brand">
      <span class="mark">B</span>
      <div>
        <div class="brand-name">Client App Demo</div>
        <div class="brand-sub">System B</div>
      </div>
    </header>
    <main class="shell__main">
      <RouterView />
    </main>
    <footer class="shell__footer">OAuth2 Demo · Relying Party / Client</footer>
  </div>
</template>

<style>
:root {
  --bg: #fbf5f6;
  --surface: #ffffff;
  --border: #f0dfe2;
  --ink: #241318;
  --ink-soft: #7a6469;
  --primary: #9f1239;
  --primary-dark: #7c1130;
  --accent: #0f9d94;
  --danger: #b91c1c;
  --radius: 14px;
  --font-display: 'Space Grotesk', sans-serif;
  --font-body: 'Inter', sans-serif;
  --font-mono: 'JetBrains Mono', monospace;
}

* {
  box-sizing: border-box;
}

html,
body {
  margin: 0;
  background: var(--bg);
  color: var(--ink);
  font-family: var(--font-body);
}

.shell {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.shell__brand {
  display: flex;
  align-items: center;
  gap: 0.7rem;
  padding: 1.5rem 2rem;
}

.mark {
  width: 36px;
  height: 36px;
  border-radius: 10px;
  background: linear-gradient(135deg, var(--primary), var(--primary-dark));
  color: white;
  font-family: var(--font-display);
  font-weight: 700;
  display: grid;
  place-items: center;
}

.brand-name {
  font-family: var(--font-display);
  font-weight: 600;
  font-size: 0.95rem;
  line-height: 1.2;
}

.brand-sub {
  font-size: 0.78rem;
  color: var(--ink-soft);
}

.shell__main {
  flex: 1;
  display: grid;
  place-items: center;
  padding: 1rem;
}

.shell__footer {
  text-align: center;
  font-size: 0.75rem;
  color: var(--ink-soft);
  padding: 1.5rem;
}

.card {
  width: 100%;
  max-width: 420px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  padding: 2rem;
  box-shadow: 0 20px 40px -24px rgba(124, 17, 48, 0.2);
  animation: rise 0.35s ease;
}

@keyframes rise {
  from {
    opacity: 0;
    transform: translateY(6px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

h1,
h2 {
  font-family: var(--font-display);
}

.btn {
  padding: 0.7rem 1.1rem;
  border-radius: 9px;
  border: none;
  font-family: var(--font-body);
  font-weight: 600;
  font-size: 0.95rem;
  cursor: pointer;
}

.btn-primary {
  background: var(--primary);
  color: white;
}

.btn-primary:hover {
  background: var(--primary-dark);
}

.btn-ghost {
  background: transparent;
  color: var(--ink-soft);
  border: 1px solid var(--border);
}

.error-text {
  color: var(--danger);
  font-size: 0.85rem;
  margin-top: 0.6rem;
}

.hint {
  font-size: 0.78rem;
  color: var(--ink-soft);
  margin-top: 1rem;
  line-height: 1.5;
}

.profile-row {
  display: flex;
  justify-content: space-between;
  padding: 0.6rem 0;
  border-bottom: 1px dashed var(--border);
  font-size: 0.88rem;
}

.profile-row:last-child {
  border-bottom: none;
}

.profile-row span:first-child {
  color: var(--ink-soft);
}

.profile-row code {
  font-family: var(--font-mono);
  font-size: 0.78rem;
}
</style>
