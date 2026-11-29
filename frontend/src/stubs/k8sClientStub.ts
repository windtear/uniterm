// SSH-only K8s client stub. The K8s backend bindings are excluded by the
// `ssh_only` Go build tag; retained ConnectionForm code only lists contexts,
// and optional K8s tabs are replaced through Vite aliases.

export interface WatchHandle {
  id: string
  stop: () => void
}

export interface LogHandle {
  stop(): void
}

export interface K8sContextInfoStub {
  name: string
  context?: string
  cluster?: string
  user?: string
  namespace?: string
  current?: boolean
}

export interface K8sWatchEventStub {
  type: string
  object?: { metadata?: { uid?: string; name?: string; resourceVersion?: string } }
}

export async function listContexts(_source: string, _sourceIsPath: boolean): Promise<K8sContextInfoStub[]> {
  return []
}

export async function connect(_source: string, _sourceIsPath: boolean, _contextName: string, _proxyId = '', _tunnelSSHConnId = '', _tunnelSSHUser = '', _tunnelSSHPassword = ''): Promise<string> {
  return ''
}

export function disconnect(_connID: string): void {
  return undefined
}

export async function requestJSON<T = any>(_connID: string, _method: string, _path: string, _body: any = null, _contentType = ''): Promise<{ status: number; data: T | null; raw: string }> {
  return { status: 0, data: null, raw: '' }
}

export async function startWatch(_connID: string, _path: string, _onEvent: (ev: K8sWatchEventStub) => void, _onEnd?: (err: string) => void): Promise<WatchHandle> {
  return { id: '', stop: () => undefined }
}

export async function startLogStream(_connId: string, _ns: string, _pod: string, _container: string, _tailLines: number, _timestamps: boolean, _previous: boolean, _onLine: (line: string) => void, _onEnd: (err: string) => void): Promise<LogHandle> {
  return { stop: () => undefined }
}

export async function execSession(_connId: string, _ns: string, _pod: string, _container: string): Promise<string> {
  return ''
}
