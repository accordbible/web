<template>
  <div
    v-if="tooltipState.visible"
    ref="rootEl"
    class="tooltip-content bm-word-tooltip"
    :style="{ top: tooltipState.top + 'px', left: tooltipState.left + 'px', visibility: tooltipState.placed ? 'visible' : 'hidden' }"
    @mouseenter="keepTooltipOpen"
    @mouseleave="scheduleTooltipHide"
  >
    <div v-if="isPhone" class="row items-center justify-between q-mb-xs">
      <div class="text-caption text-grey">{{ store.t(tooltipTitle) }}</div>
      <q-btn flat dense round size="sm" icon="close" @click="hideTooltip" />
    </div>
    <div v-html="tooltipState.html" />
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { attachAudioRateMenus, savedAudioRate } from '../../composables/audioRate'
import { resolveAudioSrc } from '../../composables/audioPlayback'
import { tooltipState, keepTooltipOpen, scheduleTooltipHide, hideTooltip } from '../../composables/useTooltip'
import { useAppStore } from '../../stores/appStore'

const $q = useQuasar()
const store = useAppStore()
const isPhone = computed(() => $q.screen.width < 768)
const tooltipTitle = computed(() => {
  if (tooltipState.value.kind === 'note') return 'Bible Note'
  if (tooltipState.value.kind === 'morph') return 'Morphology'
  return 'Lexicon'
})
const rootEl = ref<HTMLElement | null>(null)

function rememberRate(rate: number) {
  store.settings.media_rate = rate
  store.saveSettings()
}

watch(
  () => [tooltipState.value.visible, tooltipState.value.html] as const,
  async ([visible]) => {
    if (!visible) return
    await nextTick()
    const el = rootEl.value
    if (!el) return
    attachAudioRateMenus(el, savedAudioRate(store.settings.media_rate), rememberRate, store.t('Playback Speed'))
  },
)
</script>
