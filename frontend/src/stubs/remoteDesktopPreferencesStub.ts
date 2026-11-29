// SSH-only remote desktop preferences stub. RDP/VNC/SPICE sessions are absent
// from this profile, so the shared preference composable returns inert refs.

import { computed, ref } from 'vue'
import type { ConnectionConfig } from '../types/session'

export function useRemoteDesktopPreferences(_config: () => ConnectionConfig | null) {
  const zoom = ref<number | 'adaptive' | 'stretch'>(1)
  const scaleViewport = computed(() => zoom.value === 'adaptive')
  const viewOnly = ref(false)
  const showDotCursor = ref(false)

  return { zoom, scaleViewport, viewOnly, showDotCursor }
}
