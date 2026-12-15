<script setup>
import { computed, ref, watch } from 'vue';

const props = defineProps({
  settings: { type: Object, default: null },
  save: { type: Function, required: true },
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
  () => props.settings,
  (s) => { pathInput.value = (s && (s.nextPath || s.dbPath)) || ''; },
  { immediate: true, deep: true },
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
          Path overridden by <code>-db</code> flag or <code>KVR_DB</code> — settings are read-only.
        </p>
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
