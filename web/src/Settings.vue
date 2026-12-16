<script setup>
import { computed, ref, watch } from 'vue';
import SecretInput from './SecretInput.vue';
import { api } from './api';

const props = defineProps({
  settings: { type: Object, default: null },
  saveAi: { type: Function, required: true },
  save: { type: Function, required: true },
  saveScheduler: { type: Function, required: true },
  saveRegistration: { type: Function, required: true },
});
const emit = defineEmits(['error']);

const pathInput = ref('');
const saving = ref(false);

const override = computed(() => Boolean(props.settings && props.settings.override));
const dbPathText = computed(() => (props.settings && props.settings.dbPath) || '—');
const nextPathText = computed(
  () => (props.settings && (props.settings.nextPath || props.settings.dbPath)) || '—',
);
const configPathText = computed(() => (props.settings && props.settings.configPath) || '—');

watch(
  () => props.settings?.nextPath || props.settings?.dbPath,
  (path) => { pathInput.value = path || ''; },
  { immediate: true },
);

async function savePath() {
  const dbPath = pathInput.value.trim();
  if (!dbPath || saving.value) return;
  saving.value = true;
  try {
    await props.save(dbPath);
  } catch (err) {
    emit('error', err.message);
  } finally {
    saving.value = false;
  }
}

const downloadingBackup = ref(false);
// Fetch to a blob so error responses surface as toasts instead of navigating away.
async function downloadBackup() {
  if (downloadingBackup.value) return;
  downloadingBackup.value = true;
  try {
    const response = await fetch(api.backupUrl, { credentials: 'same-origin' });
    if (!response.ok) {
      const data = await response.json().catch(() => null);
      throw new Error(data?.error || 'Backup failed');
    }
    const match = (response.headers.get('Content-Disposition') || '').match(/filename="?([^";]+)"?/);
    const url = URL.createObjectURL(await response.blob());
    const link = document.createElement('a');
    link.href = url;
    link.download = match ? match[1] : 'kvr-backup.db';
    document.body.appendChild(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
  } catch (err) {
    emit('error', err.message);
  } finally {
    downloadingBackup.value = false;
  }
}

const scheduler = ref(props.settings?.scheduler || 'sm2');
const savingScheduler = ref(false);
watch(
  () => props.settings?.scheduler,
  (value) => { scheduler.value = value || 'sm2'; },
);

async function saveSchedulerChoice() {
  if (savingScheduler.value) return;
  savingScheduler.value = true;
  try {
    await props.saveScheduler(scheduler.value);
  } catch (err) {
    emit('error', err.message);
  } finally {
    savingScheduler.value = false;
  }
}

const requireToken = ref(props.settings?.registration?.requireToken || false);
const appToken = ref('');
const savingRegistration = ref(false);
const tokenSet = computed(() => Boolean(props.settings?.registration?.tokenSet));
watch(
  () => props.settings?.registration?.requireToken,
  (value) => { requireToken.value = Boolean(value); },
);

async function saveRegistrationSettings() {
  if (savingRegistration.value) return;
  savingRegistration.value = true;
  try {
    await props.saveRegistration({ requireToken: requireToken.value, appToken: requireToken.value ? appToken.value.trim() : '' });
    appToken.value = '';
  } catch (err) {
    emit('error', err.message);
  } finally {
    savingRegistration.value = false;
  }
}

const enabled = ref(props.settings?.ai?.enabled || false);
const model = ref(props.settings?.ai?.model || '');
const baseURL = ref(props.settings?.ai?.baseURL || 'https://api.openai.com/v1');
const apiKey = ref('');
const savingAI = ref(false);
watch(baseURL, () => { apiKey.value = ''; });
const reuseKey = computed(() => props.settings?.ai?.keySet
  && props.settings.ai.baseURL === baseURL.value.trim().replace(/\/+$/, ''));

async function saveAISettings() {
  if (savingAI.value) return;
  savingAI.value = true;
  try {
    const options = enabled.value
      ? { enabled: true, model: model.value.trim(), baseURL: baseURL.value.trim(), apiKey: apiKey.value.trim() }
      : { enabled: false, model: props.settings.ai.model, baseURL: props.settings.ai.baseURL, apiKey: '' };
    await props.saveAi(options);
    model.value = props.settings.ai.model;
    baseURL.value = props.settings.ai.baseURL;
    apiKey.value = '';
  } catch (err) {
    emit('error', err.message);
  } finally {
    savingAI.value = false;
  }
}
</script>

<template>
  <section id="view-settings" class="min-h-[calc(100vh_-_56px)]" aria-label="Settings">
    <div class="settings-grid mx-auto grid max-w-[860px] grid-cols-[repeat(2,1fr)] items-start gap-4 px-5 pb-20 pt-8">
      <div class="panel">
        <h2 class="panel-title flex items-center gap-2.5"><svg class="icon" aria-hidden="true"><use href="#i-db"/></svg>Database status</h2>
        <dl class="m-0 flex flex-col gap-3.5">
          <div class="status-row">
            <dt class="flex items-center gap-[7px]"><svg class="icon" aria-hidden="true"><use href="#i-db"/></svg>Active database</dt>
            <dd><code id="set-dbpath">{{ dbPathText }}</code></dd>
          </div>
          <div class="status-row">
            <dt class="flex items-center gap-[7px]"><svg class="icon" aria-hidden="true"><use href="#i-chevron"/></svg>Next launch</dt>
            <dd><code id="set-nextpath">{{ nextPathText }}</code></dd>
          </div>
          <div class="status-row">
            <dt class="flex items-center gap-[7px]"><svg class="icon" aria-hidden="true"><use href="#i-folder"/></svg>Config file</dt>
            <dd><code id="set-configpath">{{ configPathText }}</code></dd>
          </div>
        </dl>
        <p id="set-override" class="badge badge-warn" :hidden="!override">
          <svg class="icon" aria-hidden="true"><use href="#i-alert"/></svg>
          Path overridden by <code>-db</code> flag or <code>KVR_DB</code> — the path is read-only.
        </p>
        <div class="mt-4 flex flex-col items-start gap-2.5">
          <button type="button" id="backup-download-btn" class="btn btn-primary"
                  :disabled="downloadingBackup" @click="downloadBackup">
            <svg class="icon" aria-hidden="true"><use href="#i-db"/></svg><span>Download backup</span>
          </button>
          <p class="panel-note flex items-start gap-2">
            <svg class="icon" aria-hidden="true"><use href="#i-info"/></svg>
            Creates a consistent SQLite snapshot while KVR stays running.
          </p>
        </div>
      </div>

      <div class="panel">
        <h2 class="panel-title flex items-center gap-2.5"><svg class="icon" aria-hidden="true"><use href="#i-edit"/></svg>Change database path</h2>
        <p class="panel-text">
          Point KVR at another SQLite file. The path must be absolute and writable; it is validated
          before saving. The switch happens on the next restart — nothing is copied automatically.
        </p>
        <form id="path-form" class="path-form flex flex-col gap-2.5" @submit.prevent="savePath">
          <label for="dbpath-input">New database path</label>
          <input type="text" id="dbpath-input" v-model="pathInput" required autocomplete="off" spellcheck="false"
                 :disabled="override"
                 placeholder="/Users/you/.local/share/kvr/flashcards.db">
          <button type="submit" id="path-save-btn" class="btn btn-primary" :disabled="override || saving">
            <svg class="icon" aria-hidden="true"><use href="#i-check"/></svg><span>Save path</span>
          </button>
        </form>
        <p id="override-note" class="panel-note flex items-start gap-2" :hidden="!override">
          <svg class="icon" aria-hidden="true"><use href="#i-info"/></svg>
          Remove the <code>-db</code> flag or <code>KVR_DB</code> environment variable to change the path here.
        </p>
      </div>

      <form v-if="settings?.ai" class="panel col-span-full min-w-0" @submit.prevent="saveAISettings">
        <h2 class="panel-title flex items-center gap-2.5">
          <svg class="icon" aria-hidden="true"><use href="#i-info"/></svg>AI features
        </h2>
        <p v-if="settings.aiWarning" role="alert" class="form-error">
          {{ settings.aiWarning }}. Saving here replaces the invalid AI configuration.
        </p>
        <label class="inline-flex cursor-pointer items-center gap-2.5 text-sm font-semibold">
          <input id="ai-enabled" v-model="enabled" type="checkbox" class="size-4 accent-orange"
                 :disabled="savingAI">
          Enable AI
        </label>
        <p class="panel-text">
          Only buttons marked AI send requests to your provider. Each request includes the deck title and description.
          Hints share both sides of a card, summaries share card pairs and rating counts, and generation shares your focus.
        </p>
        <div v-if="enabled" class="mb-4 grid gap-3 sm:grid-cols-2">
          <div class="field col-span-full flex min-w-0 flex-col gap-1.5">
            <label for="ai-url">OpenAI-compatible API base URL</label>
            <input id="ai-url" v-model="baseURL" type="url" required :disabled="savingAI"
                   autocomplete="off" spellcheck="false" placeholder="https://api.openai.com/v1">
            <span class="text-xs leading-relaxed text-muted [overflow-wrap:anywhere]">
              For OpenRouter use https://openrouter.ai/api/v1. Changing the URL requires entering a key again.
              KVR stores the key in your local config file.
            </span>
          </div>
          <div class="field flex min-w-0 flex-col gap-1.5">
            <label for="ai-model">Model</label>
            <input id="ai-model" v-model="model" type="text" required :disabled="savingAI"
                   autocomplete="off" spellcheck="false" placeholder="Provider model ID">
          </div>
          <div class="field flex min-w-0 flex-col gap-1.5">
            <label for="ai-key">API key</label>
            <input id="ai-key" v-model="apiKey" type="password" :required="!reuseKey" :disabled="savingAI"
                   autocomplete="new-password" :placeholder="reuseKey ? 'Leave blank to keep saved key' : 'Enter a key for this URL'">
          </div>
        </div>
        <p v-else-if="settings.ai.keySet" class="panel-text">Turning AI off keeps your key in the local config file.</p>
        <button id="ai-save" type="submit" class="btn btn-primary" :disabled="savingAI">
          <svg class="icon" aria-hidden="true"><use href="#i-check"/></svg>Save AI settings
        </button>
      </form>

      <form class="panel col-span-full" @submit.prevent="saveSchedulerChoice">
        <h2 class="panel-title flex items-center gap-2.5"><svg class="icon" aria-hidden="true"><use href="#i-clock"/></svg>Spaced repetition scheduler</h2>
        <p class="panel-text">
          Choose the algorithm behind future review intervals. Cards keep their current schedule until the next review.
        </p>
        <div class="mb-4 flex flex-col gap-2.5">
          <label class="inline-flex cursor-pointer items-start gap-2.5 text-sm">
            <input id="scheduler-sm2" v-model="scheduler" type="radio" name="scheduler" value="sm2"
                   class="mt-0.5 size-4 accent-orange" :disabled="savingScheduler">
            <span><strong>SM-2 (Classic)</strong> — Simple ease-based intervals (1d / 3d / 5d).</span>
          </label>
          <label class="inline-flex cursor-pointer items-start gap-2.5 text-sm">
            <input id="scheduler-fsrs" v-model="scheduler" type="radio" name="scheduler" value="fsrs"
                   class="mt-0.5 size-4 accent-orange" :disabled="savingScheduler">
            <span><strong>FSRS (Adaptive)</strong> — Memory-model scheduler that uses your review history to tune intervals.</span>
          </label>
        </div>
        <button id="scheduler-save-btn" type="submit" class="btn btn-primary" :disabled="savingScheduler">
          <svg class="icon" aria-hidden="true"><use href="#i-check"/></svg>Save scheduler
        </button>
      </form>

      <form v-if="settings?.registration" class="panel col-span-full" @submit.prevent="saveRegistrationSettings">
        <h2 class="panel-title flex items-center gap-2.5"><svg class="icon" aria-hidden="true"><use href="#i-user"/></svg>Registration</h2>
        <p class="panel-text">
          Limit new accounts to people who have your shared token. Existing users can still sign in.
        </p>
        <div class="mb-4 flex flex-col gap-3">
          <label class="inline-flex cursor-pointer items-center gap-2.5 text-sm font-semibold">
            <input id="registration-require-token" v-model="requireToken" type="checkbox" class="size-4 accent-orange"
                   :disabled="savingRegistration">
            Require APP_TOKEN to create an account
          </label>
          <span v-if="!requireToken && tokenSet" class="text-xs text-muted">A token is saved for when you enable registration restrictions.</span>
          <div v-if="requireToken" class="field flex min-w-0 flex-col gap-1.5">
            <label for="registration-token">APP_TOKEN</label>
            <SecretInput id="registration-token" v-model="appToken" label="registration token" :required="!tokenSet"
                   :disabled="savingRegistration" autocomplete="new-password"
                   :placeholder="tokenSet ? 'Leave blank to keep saved token' : 'Enter a token to share with new users'" />
            <span class="text-xs leading-relaxed text-muted">
              {{ tokenSet
                ? 'A token is saved and never shown here. Leave blank to keep it, or type a new one to replace it.'
                : 'Use a long, random token of up to 256 bytes. Share it privately.' }}
            </span>
          </div>
        </div>
        <button id="registration-save-btn" type="submit" class="btn btn-primary" :disabled="savingRegistration">
          <svg class="icon" aria-hidden="true"><use href="#i-check"/></svg>Save registration settings
        </button>
      </form>

      <div class="panel col-span-full">
        <h2 class="panel-title flex items-center gap-2.5"><svg class="icon" aria-hidden="true"><use href="#i-sync"/></svg>Sync &amp; safety</h2>
        <ul class="guidance-list m-0 grid list-none grid-cols-[repeat(2,1fr)] gap-3.5 p-0">
          <li class="flex items-start gap-3">
            <svg class="icon" aria-hidden="true"><use href="#i-x"/></svg>
            <span><strong>Quit KVR before syncing.</strong> Close the app before your sync tool touches the database file.</span>
          </li>
          <li class="flex items-start gap-3">
            <svg class="icon" aria-hidden="true"><use href="#i-clock"/></svg>
            <span><strong>Wait for sync to finish</strong> before switching machines, so you always open the latest copy.</span>
          </li>
          <li class="flex items-start gap-3">
            <svg class="icon" aria-hidden="true"><use href="#i-db"/></svg>
            <span><strong>Keep backups.</strong> SQLite is a single file — copy it somewhere safe before big changes.</span>
          </li>
          <li class="flex items-start gap-3">
            <svg class="icon" aria-hidden="true"><use href="#i-alert"/></svg>
            <span><strong>Local files only.</strong> Remote mounts and simultaneous replicas cannot guarantee locking or consistency.</span>
          </li>
        </ul>
      </div>
    </div>
  </section>
</template>
