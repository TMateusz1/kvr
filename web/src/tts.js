// Zero-dependency Web Speech helpers. All entry points no-op when the browser
// lacks speechSynthesis, so callers can use them unconditionally.

export const COMMON_LANGS = [
  { code: 'en-US', label: 'English (US)' },
  { code: 'en-GB', label: 'English (UK)' },
  { code: 'pl-PL', label: 'Polish' },
  { code: 'de-DE', label: 'German' },
  { code: 'es-ES', label: 'Spanish' },
  { code: 'fr-FR', label: 'French' },
  { code: 'it-IT', label: 'Italian' },
  { code: 'pt-BR', label: 'Portuguese (Brazil)' },
  { code: 'ja-JP', label: 'Japanese' },
  { code: 'ko-KR', label: 'Korean' },
  { code: 'zh-CN', label: 'Chinese (Simplified)' },
  { code: 'ru-RU', label: 'Russian' },
  { code: 'uk-UA', label: 'Ukrainian' },
  { code: 'nl-NL', label: 'Dutch' },
  { code: 'sv-SE', label: 'Swedish' },
  { code: 'ar-SA', label: 'Arabic' },
];

export function ttsSupported() {
  return typeof window !== 'undefined' && 'speechSynthesis' in window && typeof SpeechSynthesisUtterance !== 'undefined';
}

function normalizeTag(tag) {
  return String(tag || '').trim().toLowerCase().replace(/_/g, '-');
}

const QUALITY_VOICE = /(premium|enhanced|natural|google)/i;
const VOICE_PREFS_KEY = 'kvr.tts-voices';

function readVoicePrefs() {
  try {
    const raw = JSON.parse(localStorage.getItem(VOICE_PREFS_KEY) || '{}');
    return raw && typeof raw === 'object' ? raw : {};
  } catch {
    return {};
  }
}

export function getPreferredVoiceURI(lang = '') {
  const key = normalizeTag(lang) || '_default';
  return readVoicePrefs()[key] || '';
}

export function setPreferredVoiceURI(lang = '', voiceURI = '') {
  const key = normalizeTag(lang) || '_default';
  const prefs = readVoicePrefs();
  if (voiceURI) prefs[key] = voiceURI;
  else delete prefs[key];
  try {
    localStorage.setItem(VOICE_PREFS_KEY, JSON.stringify(prefs));
  } catch { /* storage unavailable */ }
}

export function listVoices(lang = '') {
  if (!ttsSupported()) return [];
  const voices = window.speechSynthesis.getVoices();
  const lower = normalizeTag(lang);
  let filtered = voices;
  if (lower) {
    const primary = lower.split('-')[0];
    const exact = voices.filter((v) => normalizeTag(v.lang) === lower);
    filtered = exact.length
      ? exact
      : voices.filter((v) => normalizeTag(v.lang).split('-')[0] === primary);
  }
  return [...filtered].sort((a, b) => {
    const qa = QUALITY_VOICE.test(a.name || '') ? 0 : 1;
    const qb = QUALITY_VOICE.test(b.name || '') ? 0 : 1;
    if (qa !== qb) return qa - qb;
    return (a.name || '').localeCompare(b.name || '');
  });
}

function pickVoice(voices, tag) {
  const lower = normalizeTag(tag);
  if (!lower || !voices.length) return null;
  const primary = lower.split('-')[0];
  const exact = voices.filter((v) => normalizeTag(v.lang) === lower);
  const byPrimary = exact.length
    ? exact
    : voices.filter((v) => normalizeTag(v.lang).split('-')[0] === primary);
  if (!byPrimary.length) return null;
  const preferred = getPreferredVoiceURI(tag);
  if (preferred) {
    const chosen = byPrimary.find((v) => (v.voiceURI || v.name) === preferred)
      || voices.find((v) => (v.voiceURI || v.name) === preferred);
    if (chosen) return chosen;
  }
  return byPrimary.find((v) => QUALITY_VOICE.test(v.name || ''))
    || byPrimary.find((v) => v.default)
    || byPrimary.find((v) => v.localService)
    || byPrimary[0];
}

export function activeVoice(lang = '') {
  if (!ttsSupported()) return null;
  const voices = window.speechSynthesis.getVoices();
  const tag = lang?.trim() || '';
  if (tag) return pickVoice(voices, tag);
  const preferred = getPreferredVoiceURI('');
  if (preferred) {
    const chosen = voices.find((v) => (v.voiceURI || v.name) === preferred);
    if (chosen) return chosen;
  }
  return voices.find((v) => v.default) || voices[0] || null;
}

export function onVoicesChanged(handler) {
  if (!ttsSupported() || typeof window.speechSynthesis.addEventListener !== 'function') {
    return () => {};
  }
  window.speechSynthesis.addEventListener('voiceschanged', handler);
  return () => window.speechSynthesis.removeEventListener('voiceschanged', handler);
}

// Warm up browser voice list early (Chrome/Safari load voices asynchronously).
if (ttsSupported()) {
  try {
    window.speechSynthesis.getVoices();
  } catch { /* ignore */ }
}

let playback;

// Firefox's live macOS speech can click on completion. Play the same
// voice as a local WAV so the recording runs through its trailing silence.
async function playEwa(utterance, signal) {
  let audio;
  let url;
  const cleanup = () => {
    signal.removeEventListener('abort', cleanup);
    if (audio) {
      audio.onended = audio.onerror = null;
      audio.pause();
    }
    if (url) URL.revokeObjectURL(url);
  };
  const fallback = () => {
    cleanup();
    if (!signal.aborted) window.speechSynthesis.speak(utterance);
  };
  try {
    const response = await window.fetch('/api/speech/ewa', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ text: utterance.text }),
      signal,
    });
    if (!response.ok) return fallback();
    const blob = await response.blob();
    if (signal.aborted) return;
    url = URL.createObjectURL(blob);
    audio = new window.Audio(url);
    signal.addEventListener('abort', cleanup);
    audio.onended = cleanup;
    await audio.play();
    if (!signal.aborted) audio.onerror = fallback;
  } catch {
    fallback();
  }
}

export function speak(text, lang = '') {
  if (!ttsSupported() || !text?.trim()) return false;
  const synth = window.speechSynthesis;
  playback?.abort();
  playback = new AbortController();
  const { signal } = playback;
  const content = text.trim();
  const tag = lang?.trim() || '';

  const run = () => {
    if (signal.aborted) return;
    synth.cancel();
    const utterance = new SpeechSynthesisUtterance(content);
    if (tag) {
      utterance.lang = tag;
      const voice = pickVoice(synth.getVoices(), tag);
      if (voice) utterance.voice = voice;
    } else {
      const preferred = getPreferredVoiceURI('');
      if (preferred) {
        const voice = synth.getVoices().find((v) => (v.voiceURI || v.name) === preferred);
        if (voice) {
          utterance.voice = voice;
          utterance.lang = voice.lang;
        }
      }
    }
    const voice = utterance.voice;
    if (voice?.voiceURI?.startsWith('urn:moz-tts:osx:') &&
        /\bewa\b/i.test(voice.name) && /premium/i.test(voice.name + voice.voiceURI)) {
      void playEwa(utterance, signal);
    } else {
      synth.speak(utterance);
    }
  };

  if (tag && synth.getVoices().length === 0 && typeof synth.addEventListener === 'function') {
    let done = false;
    const finish = () => {
      if (done) return;
      done = true;
      synth.removeEventListener('voiceschanged', finish);
      clearTimeout(timer);
      run();
    };
    const timer = setTimeout(finish, 250);
    synth.addEventListener('voiceschanged', finish, { once: true });
    return true;
  }

  run();
  return true;
}

export function stopSpeaking() {
  playback?.abort();
  playback = undefined;
  if (ttsSupported()) window.speechSynthesis.cancel();
}
