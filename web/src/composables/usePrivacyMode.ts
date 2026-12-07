import { ref } from 'vue'

const STORAGE_KEY = 'netgate.privacyMode'

function readInitial(): boolean {
  try {
    return typeof window !== 'undefined' && window.localStorage.getItem(STORAGE_KEY) === '1'
  } catch {
    return false
  }
}

const privacyMode = ref<boolean>(readInitial())

export function usePrivacyMode() {
  function setPrivacyMode(next: boolean) {
    privacyMode.value = next
    try {
      window.localStorage.setItem(STORAGE_KEY, next ? '1' : '0')
    } catch {
      // Ignore storage quota / private mode restrictions.
    }
  }

  function togglePrivacyMode() {
    setPrivacyMode(!privacyMode.value)
  }

  return {
    privacyMode,
    setPrivacyMode,
    togglePrivacyMode
  }
}
