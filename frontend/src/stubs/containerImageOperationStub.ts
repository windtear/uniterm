// SSH-only container image operation composable stub. The underlying container
// client and optional image dialogs are unretained in SSH-only builds.

import { ref } from 'vue'

export function useContainerImageOperation() {
  const busy = ref(false)
  const error = ref('')

  async function run(_connId: string, _execute: (id: string) => Promise<string>): Promise<boolean> {
    return false
  }

  function cancel(): void {
    return undefined
  }

  return { busy, error, run, cancel }
}
