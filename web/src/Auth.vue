<script setup>
import { computed, nextTick, ref } from 'vue'
import { api } from './api'

defineProps({
  notice: { type: String, default: '' },
})

const emit = defineEmits(['authenticated', 'clear-notice'])

const USERNAME_RE = /^[A-Za-z0-9_-]{3,32}$/
const MIN_PASSWORD = 15
const MAX_PASSWORD = 128

const mode = ref('login')
const username = ref('')
const password = ref('')
const showPassword = ref(false)
const busy = ref(false)
const error = ref('')
const usernameInput = ref(null)
const passwordInput = ref(null)

const isRegister = computed(() => mode.value === 'register')
const trimmedUsername = computed(() => username.value.trim())
const passwordLength = computed(() => [...password.value].length)
const usernameValid = computed(() => USERNAME_RE.test(trimmedUsername.value))
const passwordLengthValid = computed(
  () => passwordLength.value >= MIN_PASSWORD && passwordLength.value <= MAX_PASSWORD,
)

function setMode(next) {
  if (busy.value || mode.value === next) return
  mode.value = next
  error.value = ''
  emit('clear-notice')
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
    if (!passwordLengthValid.value) {
      error.value = 'Password must be 15–128 characters and avoid common passwords.'
      passwordInput.value?.focus()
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
      ? await api.register(name, pass)
      : await api.login(name, pass)
    password.value = ''
    showPassword.value = false
    emit('authenticated', me)
  } catch (err) {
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

          <div class="field flex flex-col gap-1.5">
            <div class="flex items-center justify-between gap-2">
              <label for="auth-password">Password</label>
              <span v-if="isRegister" class="auth-count"
                    :class="{ 'is-ok': passwordLengthValid, 'is-bad': passwordLength > MAX_PASSWORD }">
                {{ passwordLength }} / 15–128
              </span>
            </div>
            <div class="relative flex items-center">
              <input id="auth-password" ref="passwordInput" v-model="password" name="password"
                     :type="showPassword ? 'text' : 'password'" required class="w-full pr-11"
                     :autocomplete="isRegister ? 'new-password' : 'current-password'"
                     :disabled="busy"
                     :placeholder="isRegister ? 'At least 15 characters' : 'Enter your password'"
                     :aria-describedby="isRegister ? 'auth-password-hint' : undefined">
              <button type="button" class="icon-btn password-toggle"
                      :aria-label="showPassword ? 'Hide password' : 'Show password'"
                      :aria-pressed="String(showPassword)" :disabled="busy"
                      @click="showPassword = !showPassword">
                <svg class="icon" aria-hidden="true"><use :href="showPassword ? '#i-eye-off' : '#i-eye'"/></svg>
              </button>
            </div>
            <p v-if="isRegister" id="auth-password-hint" class="auth-hint"
               :class="{ 'is-ok': passwordLengthValid, 'is-bad': passwordLength > MAX_PASSWORD }">
              15–128 characters. Use a unique passphrase and avoid common passwords.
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
.auth-hint.is-ok,
.auth-count.is-ok {
  color: var(--green);
}
.auth-hint.is-bad,
.auth-count.is-bad {
  color: var(--danger);
}

.auth-count {
  font-size: 0.74rem;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  color: var(--faint);
  transition: color 0.15s;
}

.password-toggle {
  position: absolute;
  right: 5px;
  width: 32px;
  height: 32px;
}

</style>
