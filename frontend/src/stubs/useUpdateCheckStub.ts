// SSH-only update-check stub. The backend update package and Wails bridge are
// excluded by the `ssh_only` Go build tag, so retained shell code gets an
// empty implementation instead of linking updater bindings.

import { reactive, ref } from 'vue'
import type { UpdateInfo } from '../types/settings'

type UpdatePhase = 'idle' | 'downloading' | 'verifying' | 'applying' | 'restarting' | 'error'

const updateInfo = ref<UpdateInfo | null>(null)
const checking = ref(false)
const autoCheck = ref(true)
const source = ref<'auto' | 'github' | 'gitee'>('auto')
const updateDialogVisible = ref(false)
const updatePhase = ref<UpdatePhase>('idle')
const downloadProgress = ref({ received: 0, total: -1, percent: 0 })
const updateError = ref('')

const state = reactive({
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

export function useUpdateCheck() {
  return state
}
