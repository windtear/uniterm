// SSH-only container client stub. Backend container bindings are excluded
// with the `ssh_only` Go build tag; optional dialog/component importers only
// reach these functions after their owning tab has also been stubbed out.

export interface StreamHandle {
  id: string
  stop: () => void
}

export async function connect(_id: string, _creds?: unknown): Promise<void> {
  return undefined
}

export function disconnect(_id: string): void {
  return undefined
}

export async function list(_id: string): Promise<unknown[]> {
  return []
}

export async function inspect(_id: string, _cid: string): Promise<unknown | null> {
  return null
}

export async function action(_id: string, _cid: string, _act: string): Promise<void> {
  return undefined
}

export async function rename(_id: string, _cid: string, _name: string): Promise<void> {
  return undefined
}

export async function stats(_id: string): Promise<unknown[]> {
  return []
}

export async function images(_id: string): Promise<unknown[]> {
  return []
}

export async function removeImage(_id: string, _imageID: string): Promise<void> {
  return undefined
}

export async function create(_id: string, _opts: unknown): Promise<void> {
  return undefined
}

export async function namespaces(_id: string): Promise<string[]> {
  return []
}

export async function setNamespace(_connId: string, _ns: string): Promise<void> {
  return undefined
}

export async function execSession(_connId: string, _cid: string, _shell: string): Promise<string> {
  return ''
}

export async function startLogs(_connId: string, _cid: string, _tail: number, _timestamps: boolean, _onLine: (l: string) => void, _onEnd?: (e: string) => void): Promise<StreamHandle> {
  return { id: '', stop: () => undefined }
}

export async function startPull(_connId: string, _image: string, _opts: unknown, _onLine: (l: string) => void, _onEnd?: (e: string) => void): Promise<StreamHandle> {
  return { id: '', stop: () => undefined }
}

export async function startPush(_connId: string, _image: string, _opts: unknown, _onLine: (l: string) => void, _onEnd?: (e: string) => void): Promise<StreamHandle> {
  return { id: '', stop: () => undefined }
}

export async function tagImage(_connId: string, _image: string, _repoTag: string): Promise<void> {
  return undefined
}

export async function imagePrune(_connId: string): Promise<void> {
  return undefined
}

export async function imageInspect(_connId: string, _imageID: string): Promise<string> {
  return ''
}

export async function imageHistory(_connId: string, _imageID: string): Promise<unknown[]> {
  return []
}

export async function runtimeInfo(_connId: string): Promise<unknown> {
  return null
}

export async function registryLogin(_connId: string, _opts: unknown): Promise<void> {
  return undefined
}

export async function prepareImageOperation(_connId: string): Promise<string> {
  return ''
}

export async function cancelImageOperation(_id: string): Promise<void> {
  return undefined
}

export async function loadImage(_id: string, _path: string): Promise<string> {
  return ''
}

export async function commitImage(_operationId: string, _containerId: string, _opts: unknown): Promise<string> {
  return ''
}
