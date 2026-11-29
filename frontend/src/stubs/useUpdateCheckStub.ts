// SSH-only update-check stub. The backend update package and Wails bridge are
// excluded by the `ssh_only` Go build tag, so retained shell code gets an
// empty implementation instead of linking updater bindings. The persisted
// auto-check preference still mirrors settings.json so any retained UI bound
// to it reflects the saved value instead of a hard-coded checked default.

import { reactive, ref, watch } from 'vue'
import type { UpdateInfo } from '../types/settings'
import { useSettingsStore } from '../stores/settingsStore'

type UpdatePhase = 'idle' | 'downloading' | 'verifying' | 'applying' | 'restarting' | 'error'

function settingsStore() {
  return useSettingsStore()
}

function createState() {
  const settings = settingsStore()
  const updateInfo = ref<UpdateInfo | null>(null)
  const checking = ref(false)
  const autoCheck = ref(settings.settings.autoCheckUpdate)
  const source = ref<'auto' | 'github' | 'gitee'>(settings.settings.updateSource === 'github' || settings.settings.updateSource === 'gitee' ? settings.settings.updateSource : 'auto')
  const updateDialogVisible = ref(false)
  const updatePhase = ref<UpdatePhase>('idle')
  const downloadProgress = ref({ received: 0, total: -1, percent: 0 })
  const updateError = ref('')

  watch(autoCheck, (enabled) => {
    const current = settingsStore()
    if (current.settings.autoCheckUpdate === enabled) return
    current.settings.autoCheckUpdate = enabled
    current.save()
  })

  return reactive({
    updateInfo,
    checking,
    autoCheck,
    source,
    async checkForUpdate(_showStatus = false): Promise<UpdateInfo | null> {
      return null
    },
    setSource(_v: 'auto' | 'github' | 'gitee'): void {
      // Update source preference has no retained action in SSH-only builds.
    },
    async initAutoCheck(): Promise<void> {
      const current = settingsStore()
      autoCheck.value = current.settings.autoCheckUpdate
      source.value = current.settings.updateSource === 'github' || current.settings.updateSource === 'gitee' ? current.settings.updateSource : 'auto'
      return undefined
    },
    dispose(): void {
      return undefined
    },
    updateDialogVisible,
    updatePhase,
    downloadProgress,
    updateError,
    async startUpdate(): Promise<void> {
      return undefined
    },
    openUpdateDialog(): void {
      return undefined
    },
    closeUpdateDialog(): void {
      return undefined
    },
  })
}

export function useUpdateCheck() {
  return createState()
}
