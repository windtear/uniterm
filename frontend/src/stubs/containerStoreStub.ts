// SSH-only container store stub. The Docker/container client and its Pinia
// session state are excluded by the `ssh_only` Go build tag; retained shell
// code only closes a stale session id, so this keeps an empty session map.

import { defineStore } from 'pinia'

export interface ContainerStubSession {
  connId: string
  runtime: string
  containers: unknown[]
  images: unknown[]
  namespaces: string[]
  namespace: string
  loading: boolean
  refreshing: boolean
  imagesLoading: boolean
  error: string
  info: unknown
}

export const useContainerStore = defineStore('container', {
  state: () => ({ sessions: {} as Record<string, ContainerStubSession> }),
  actions: {
    async open(_tab: unknown, _creds?: unknown): Promise<void> {
      return undefined
    },
    async refresh(_tabId: string): Promise<void> {
      return undefined
    },
    async action(_tabId: string, _cid: string, _act: string): Promise<void> {
      return undefined
    },
    async rename(_tabId: string, _cid: string, _name: string): Promise<void> {
      return undefined
    },
    async loadDetail(_tabId: string, _cid: string): Promise<unknown | null> {
      return null
    },
    async loadImages(_tabId: string): Promise<void> {
      return undefined
    },
    async loadInfo(_tabId: string): Promise<void> {
      return undefined
    },
    async loadImageInspect(_tabId: string, _imageId: string): Promise<string | null> {
      return null
    },
    async loadImageHistory(_tabId: string, _imageId: string): Promise<unknown[]> {
      return []
    },
    async loadNamespaces(_tabId: string): Promise<void> {
      return undefined
    },
    async setNamespace(_tabId: string, _ns: string): Promise<void> {
      return undefined
    },
    async createContainer(_tabId: string, _opts: unknown): Promise<void> {
      return undefined
    },
    async openContainerExec(_tab: unknown, _c: unknown, _shell = 'sh'): Promise<void> {
      return undefined
    },
    async openContainerFiles(_tab: unknown, _c: unknown): Promise<void> {
      return undefined
    },
    close(_tabId: string): void {
      return undefined
    },
  },
})
