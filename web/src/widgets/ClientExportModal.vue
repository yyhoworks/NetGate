<script setup lang="ts">
import { ref, watch } from 'vue'
import QRCode from 'qrcode'

const props = defineProps<{
  open: boolean
  title: string
  snippet: string
  privacyMode?: boolean
}>()

const emit = defineEmits<{
  close: []
  copy: [text: string]
}>()

const qrDataUrl = ref('')

watch(
  () => [props.open, props.snippet, props.privacyMode] as const,
  async ([isOpen, text, masked]) => {
    if (!isOpen || !text || masked) {
      qrDataUrl.value = ''
      return
    }
    qrDataUrl.value = await QRCode.toDataURL(text, { margin: 1, width: 136 })
  },
  { immediate: true }
)
</script>

<template>
  <div v-if="open" class="backdrop" @click.self="emit('close')">
    <div class="modal" role="dialog" aria-modal="true">
      <div class="modal-hd">
        <h3>{{ title }}</h3>
        <button type="button" class="btn sm subtle" @click="emit('close')">关闭</button>
      </div>
      <div class="export-grid">
        <pre class="code-box mono">{{ snippet }}</pre>
        <div class="qr-card">
          <template v-if="privacyMode">
            <span class="tag warn pill">二维码已隐藏</span>
            <span class="faint qr-tip">关闭顶栏「隐藏隐私」后可扫码导入</span>
          </template>
          <template v-else>
            <img v-if="qrDataUrl" :src="qrDataUrl" alt="客户端连接二维码" width="124" height="124" />
            <span class="faint">扫码导入当前端口</span>
          </template>
        </div>
      </div>
      <div class="modal-foot">
        <button type="button" class="btn subtle" @click="emit('close')">取消</button>
        <button type="button" class="btn pri" @click="emit('copy', snippet)">复制配置</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.backdrop {
  position: fixed;
  inset: 0;
  background: var(--line-strong);
  z-index: 40;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}
.modal {
  width: 100%;
  max-width: 560px;
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: var(--r-modal);
  box-shadow: var(--shadow-pop);
  padding: 20px 22px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.modal-hd {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.modal-hd h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
}
.export-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 144px;
  gap: 12px;
  align-items: start;
}
.code-box {
  background: var(--fill);
  border-radius: var(--r-tile);
  padding: 12px;
  font-size: 11.5px;
  line-height: 1.5;
  white-space: pre-wrap;
  word-break: break-all;
  margin: 0;
}
.qr-card {
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: var(--r-tile);
  padding: 10px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  font-size: 11px;
  min-height: 144px;
  text-align: center;
}
.qr-tip { line-height: 1.4; }
.modal-foot {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  padding-top: 8px;
  border-top: 1px solid var(--line);
}
</style>
