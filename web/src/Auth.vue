<script setup>
import { computed, nextTick, ref } from 'vue'
import NewPasswordField from './NewPasswordField.vue'
import SecretInput from './SecretInput.vue'
import { api } from './api'

defineProps({
  notice: { type: String, default: '' },
})

const emit = defineEmits(['authenticated', 'clear-notice'])

const USERNAME_RE = /^[A-Za-z0-9_-]{3,32}$/
const mode = ref('login')
const username = ref('')
const password = ref('')
const busy = ref(false)
const error = ref('')
const usernameInput = ref(null)
const passwordInput = ref(null)
const requireToken = ref(false)
const appToken = ref('')
const tokenInput = ref(null)

async function loadRegistration() {
  try {
    requireToken.value = Boolean((await api.registration())?.requireToken)
  } catch {
    requireToken.value = false
  }
}

const isRegister = computed(() => mode.value === 'register')
const trimmedUsername = computed(() => username.value.trim())
const usernameValid = computed(() => USERNAME_RE.test(trimmedUsername.value))

function setMode(next) {
  if (busy.value || mode.value === next) return
  mode.value = next
  error.value = ''
  emit('clear-notice')
  appToken.value = ''
  if (next === 'register') loadRegistration()
  nextTick(() => {
    if (!trimmedUsername.value) usernameInput.value?.focus()
    else passwordInput.value?.focus()
  })
}

async function submit() {
  if (busy.value) return
  error.value = ''
  emit('clear-notice')

  const name = trimmedUsername.value
  const pass = password.value

  if (!name) {
    error.value = 'Username is required.'
    usernameInput.value?.focus()
    return
  }

  if (isRegister.value) {
    if (!USERNAME_RE.test(name)) {
      error.value = 'Username must be 3–32 ASCII letters, digits, underscores, or hyphens.'
      usernameInput.value?.focus()
      return
    }
    error.value = passwordInput.value.validate()
    if (error.value) return
    if (requireToken.value && !appToken.value.trim()) {
      error.value = 'Registration token is required.'
      tokenInput.value?.focus()
      return
    }
  } else if (!pass) {
    error.value = 'Password is required.'
    passwordInput.value?.focus()
    return
  }

  busy.value = true
  try {
    const me = isRegister.value
      ? await api.register(name, pass, requireToken.value ? appToken.value.trim() : '')
      : await api.login(name, pass)
    password.value = ''
    appToken.value = ''
    emit('authenticated', me)
  } catch (err) {
    if (isRegister.value && err.status === 403) await loadRegistration()
    error.value = err.message || (isRegister.value ? 'Could not create account.' : 'Sign in failed.')
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <main id="view-auth" class="auth-shell flex min-h-screen flex-col items-center justify-center px-4 py-10">
    <div class="w-full max-w-[430px]">
      <div class="mb-6 flex flex-col items-center gap-2 text-center">
        <div class="flex items-center gap-3">
          <svg class="size-9" viewBox="0 0 32 32" aria-hidden="true" focusable="false">
            <defs>
              <linearGradient id="auth-logo-grad" x1="0" y1="0" x2="1" y2="1">
                <stop offset="0" stop-color="#FFA45C"/>
                <stop offset="1" stop-color="#FF8533"/>
              </linearGradient>
            </defs>
            <rect x="8" y="5" width="17" height="22" rx="4" transform="rotate(-14 16 16)" fill="#FF8533" opacity="0.25"/>
            <rect x="8" y="5" width="17" height="22" rx="4" transform="rotate(-7 16 16)" fill="#FF8533" opacity="0.5"/>
            <rect x="8" y="5" width="17" height="22" rx="4" fill="url(#auth-logo-grad)"/>
            <path d="M12.5 12h8M12.5 16h5.5" stroke="#0B0E14" stroke-width="2" stroke-linecap="round"/>
          </svg>
          <span class="auth-wordmark">KVR</span>
        </div>
        <p class="m-0 text-sm text-muted">Key-Value Repeater</p>
      </div>

      <section class="panel auth-panel" :aria-label="isRegister ? 'Create account' : 'Sign in'">
        <div class="period-picker auth-mode mb-6 grid grid-cols-2 gap-1" role="group" aria-label="Authentication mode">
          <button id="auth-mode-login" type="button" class="period-btn text-center"
                  :aria-pressed="String(!isRegister)" :disabled="busy" @click="setMode('login')">
            Sign in
          </button>
          <button id="auth-mode-register" type="button" class="period-btn text-center"
                  :aria-pressed="String(isRegister)" :disabled="busy" @click="setMode('register')">
            Create account
          </button>
        </div>

        <div class="mb-5">
          <h1 id="auth-title" class="m-0 text-xl font-bold tracking-tight">
            {{ isRegister ? 'Create your account' : 'Welcome back' }}
          </h1>
          <p class="mb-0 mt-1.5 text-sm leading-relaxed text-muted">
            {{ isRegister
              ? 'Start with an empty deck. Save your password somewhere safe. Password resets are unavailable.'
              : 'Sign in to access your decks, study queue, and review stats.' }}
          </p>
        </div>

        <p v-if="notice" id="auth-notice" class="badge badge-warn mb-4 flex items-start gap-2" role="status">
          <svg class="icon mt-0.5 shrink-0" aria-hidden="true"><use href="#i-info"/></svg>
          <span>{{ notice }}</span>
        </p>

        <form id="auth-form" class="flex flex-col gap-4" novalidate @submit.prevent="submit">
          <div class="field flex flex-col gap-1.5">
            <label for="auth-username">Username</label>
            <input id="auth-username" ref="usernameInput" v-model="username" name="username" type="text"
                   required autofocus autocomplete="username" autocapitalize="off" autocorrect="off"
                   spellcheck="false" :disabled="busy" placeholder="e.g. alex_kvr"
                   :aria-describedby="isRegister ? 'auth-username-hint' : undefined">
            <p v-if="isRegister" id="auth-username-hint" class="auth-hint"
               :class="{ 'is-ok': trimmedUsername && usernameValid, 'is-bad': trimmedUsername && !usernameValid }">
              3–32 ASCII letters, digits, underscores (<code>_</code>), or hyphens (<code>-</code>).
            </p>
          </div>

          <NewPasswordField v-if="isRegister" id="auth-password" ref="passwordInput" v-model="password"
                            label="Password" :disabled="busy" />
          <div v-else class="field flex flex-col gap-1.5">
            <label for="auth-password">Password</label>
            <SecretInput id="auth-password" ref="passwordInput" v-model="password" name="password"
                         label="password" required autocomplete="current-password"
                         :disabled="busy" placeholder="Enter your password" />
          </div>

          <div v-if="isRegister && requireToken" class="field flex flex-col gap-1.5">
            <label for="auth-token">Registration token (APP_TOKEN)</label>
            <SecretInput id="auth-token" ref="tokenInput" v-model="appToken" name="appToken"
                     label="token" required
                     autocomplete="off" autocapitalize="off" autocorrect="off" spellcheck="false"
                     :disabled="busy" placeholder="Token from your admin"
                     aria-describedby="auth-token-hint" />
            <p id="auth-token-hint" class="auth-hint">
              Registration requires a token. Ask the admin for the current one.
            </p>
          </div>

          <p v-if="error" id="auth-error" class="form-error mb-0" role="alert">{{ error }}</p>

          <button id="auth-submit" type="submit" class="btn btn-primary mt-1 h-11 w-full" :disabled="busy">
            <svg v-if="busy" class="icon spinning" aria-hidden="true"><use href="#i-sync"/></svg>
            <span>
              {{ isRegister
                ? (busy ? 'Creating account…' : 'Create account')
                : (busy ? 'Signing in…' : 'Sign in') }}
            </span>
          </button>
        </form>

      </section>
    </div>
  </main>
</template>

<style scoped>
.auth-wordmark {
  font-weight: 800;
  font-size: 1.35rem;
  letter-spacing: 0.16em;
}

.auth-panel {
  border-color: var(--line-strong);
  box-shadow: var(--shadow), inset 0 1px 0 rgba(255, 255, 255, 0.06);
  animation: rise 0.3s ease;
}

.auth-mode {
  background: var(--obsidian);
}

.auth-hint {
  margin: 0;
  font-size: 0.78rem;
  line-height: 1.45;
  color: var(--faint);
  transition: color 0.15s;
}
.auth-hint code {
  font-size: 0.74rem;
  padding: 1px 5px;
}
.auth-hint.is-ok { color: var(--green); }
.auth-hint.is-bad { color: var(--danger); }
</style>
