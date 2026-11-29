// SSH-only K8s store stub. The K8s client, resources and Pinia state are
// unreachable in `ssh_only` builds; retained shell code only reads connection
// status, so this exposes an empty status surface.

import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useK8sStore = defineStore('k8s', () => {
  const connStatus = ref<Map<string, 'connecting' | 'connected' | 'error'>>(new Map())

  function setConnStatus(_connectionId: string, _status: 'connecting' | 'connected' | 'error'): void {
    return undefined
  }

  function getConnStatus(_connectionId: string): '' | 'connecting' | 'connected' | 'error' {
    return ''
  }

  async function subscribe(_connID: string, _resourceKey: string, _ns: string): Promise<void> {
    return undefined
  }

  function unsubscribe(_connID: string, _resourceKey: string, _ns: string): void {
    return undefined
  }

  function getItems(_connID: string, _resourceKey: string, _ns: string): any[] {
    return []
  }

  function getError(_connID: string, _resourceKey: string, _ns: string): string {
    return ''
  }

  function isLoading(_connID: string, _resourceKey: string, _ns: string): boolean {
    return false
  }

  return {
    subscribe,
    unsubscribe,
    getItems,
    getError,
    isLoading,
    connStatus,
    setConnStatus,
    getConnStatus,
  }
})
