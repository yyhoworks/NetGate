import { onBeforeUnmount, onMounted } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'

export const DEFAULT_UNSAVED_MSG = '当前页面有尚未保存的修改，离开将丢失这些更改，确定继续吗？'

export function useUnsavedGuard(isDirty: () => boolean, message = DEFAULT_UNSAVED_MSG) {
  onBeforeRouteLeave(() => (isDirty() ? window.confirm(message) : true))

  function onBeforeUnload(event: BeforeUnloadEvent) {
    if (!isDirty()) return
    event.preventDefault()
    event.returnValue = ''
  }

  onMounted(() => window.addEventListener('beforeunload', onBeforeUnload))
  onBeforeUnmount(() => window.removeEventListener('beforeunload', onBeforeUnload))
}
