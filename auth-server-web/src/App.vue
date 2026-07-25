<script setup>
</script>

<template>
  <div class="shell">
    <header class="shell__brand">
      <span class="mark">A</span>
      <div>
        <div class="brand-name">System A</div>
        <div class="brand-sub">Identity Provider</div>
      </div>
    </header>
    <main class="shell__main">
      <RouterView />
    </main>
    <footer class="shell__footer">OAuth2 Demo · Authorization Server</footer>
  </div>
</template>

<style>
:root {
  --bg: #f4f5fa;
  --surface: #ffffff;
  --border: #e1e3ee;
  --ink: #1b1e2e;
  --ink-soft: #666b80;
  --primary: #2f3b8f;
  --primary-dark: #232a6e;
  --accent: #12a594;
  --danger: #d1453b;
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
  max-width: 400px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  padding: 2rem;
  box-shadow: 0 20px 40px -24px rgba(35, 42, 110, 0.25);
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

.field {
  margin-bottom: 1rem;
}

.field label {
  display: block;
  font-size: 0.82rem;
  font-weight: 500;
  margin-bottom: 0.35rem;
  color: var(--ink-soft);
}

.field input {
  width: 100%;
  padding: 0.65rem 0.8rem;
  border-radius: 9px;
  border: 1px solid var(--border);
  font-family: var(--font-body);
  font-size: 0.95rem;
}

.field input:focus {
  outline: 2px solid var(--primary);
  outline-offset: 1px;
}

.btn {
  width: 100%;
  padding: 0.7rem;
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
  margin-top: 0.5rem;
}

.hint {
  font-size: 0.78rem;
  color: var(--ink-soft);
  margin-top: 1rem;
  line-height: 1.5;
}
</style>
