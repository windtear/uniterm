// Minimal type-only stubs for optional database, Redis, MongoDB, Elasticsearch,
// K8s and container modules. Optional components are alias-stubbed in Vite;
// retained forms still reference a small subset of these types, so keep the
// declarations type-compatible without pulling optional implementations.

export interface K8sContextInfo {
  name: string
  cluster?: string
  user?: string
  namespace?: string
  current?: boolean
}

export interface K8sTab {
  type: 'k8s'
  id: string
  panelId: string
  name: string
  connectionId: string
  connId: string | null
  namespace: string
  locked?: boolean
}

export interface K8sWatchEvent {
  type: string
  object?: any
}

export interface ParsedCRD {
  group: string
  version: string
  plural: string
  kind: string
  scope: 'Namespaced' | 'Cluster'
  printerColumns?: { name: string; jsonPath: string; type?: string }[]
}

export const OVERVIEW_KEY = '__overview__'

export type NavFrame =
  | { kind: 'overview' }
  | { kind: 'list'; resourceKey: string; namespace: string; nameFilter?: string }
  | { kind: 'owned'; resourceKey: string; ownerKind: string; ownerName: string; ownerUid: string; namespace: string }
  | { kind: 'custom'; crd: ParsedCRD; namespace: string }

export interface ContainerInfo {
  id: string
  name: string
  image: string
  state: string
  status: string
  ports: string
  createdAt: string
}

export interface PortMapping {
  hostIp?: string
  hostPort: string
  containerPort: string
  protocol: string
}

export interface ContainerMount {
  source: string
  destination: string
  rw: boolean
}

export interface ContainerDetail {
  id: string
  name: string
  image: string
  state: string
  status: string
  startedAt: string
  finishedAt: string
  exitCode?: number
  oomKilled: boolean
  pid: number
  restartPolicy: string
  entrypoint: string
  command: string
  workDir: string
  user: string
  networkMode: string
  ip: string
  gateway: string
  ports: PortMapping[]
  mounts: ContainerMount[]
  env: string[]
}

export interface InspectResult {
  detail: ContainerDetail
  raw: string
}

export interface ContainerImage {
  id: string
  repository: string
  tag: string
  size: string
  createdAt: string
}

export interface ContainerTransferOptions {
  platform?: string
  allTags?: boolean
  insecure?: boolean
}

export interface ContainerLoginOptions {
  registry?: string
  username: string
  password: string
  insecure?: boolean
}

export interface ImageLayer {
  id: string
  createdBy: string
  size: string
  createdAt: string
}

export interface ContainerVolume {
  name: string
  driver: string
  mountpoint: string
  createdAt: string
}

export interface RuntimeInfo {
  clientVersion: string
  serverVersion: string
  clientComponent: string
  serverComponent: string
  os: string
  arch: string
  kernelVersion: string
  driver: string
  ncpu: string
  memTotal: string
}

export interface ContainerStats {
  id: string
  name: string
  cpuPercent: string
  memUsage: string
  memPercent: string
  netIO: string
  blockIO: string
}

export interface ContainerCreateOptions {
  interactive?: boolean
  tty?: boolean
  image: string
  name: string
  ports: PortMapping[]
  volumes: string[]
  env: string[]
  restart: string
  command: string[]
}

export interface ContainerTab {
  type: 'container'
  id: string
  panelId: string
  name: string
  connectionId: string
  runtime: 'docker' | 'podman' | 'nerdctl' | 'wslc'
  locked?: boolean
}

export interface ContainerCommitOptions {
  image: string
  author?: string
  message?: string
}

export interface TableInfo { name: string; schema?: string; type?: string; rowCount?: number; columns?: ColumnInfo[] }
export interface ColumnInfo { name: string; type: string; nullable?: boolean; primary?: boolean; defaultValue?: string; comment?: string }
export interface IndexInfo { name: string; columns: string[]; unique?: boolean }
export interface SchemaResult { tables: TableInfo[]; views?: TableInfo[] }
export interface QueryResultColumn { name: string; type?: string }
export interface QueryResult { columns: QueryResultColumn[]; rows: Record<string, unknown>[]; rowCount?: number; affectedRows?: number }
export interface ExecResult { success: boolean; message: string; rows?: Record<string, unknown>[]; rowCount?: number; affectedRows?: number }
export interface HistoryEntry { id: string; sql: string; time: number }
export interface ColumnDef { name: string; type: string; editable?: boolean; width?: number }
export interface IndexDef { name: string; columns: string[]; unique?: boolean }

export interface ScanResult { keys: KeyNode[]; cursor: number; total: number }
export interface RedisKeyInfo { name: string; type: string; ttl: number; size?: number }
export interface KeyNode { name: string; fullPath: string; type: string; ttl: number; children?: KeyNode[] }
export interface FieldEntry { field: string; value: string }
export interface ScoredMember { member: string; score: number }

export interface MongoIndexInfo { name: string; keys: Record<string, number>; unique?: boolean; sparse?: boolean; ttl?: number }
export interface MongoQueryResult { documents: Record<string, unknown>[]; columns: string[]; total: number }

export interface EsIndexInfo { name: string; aliases?: string[]; documents?: number; size?: string; mappings?: Record<string, unknown> }
export interface EsClusterHealth { status: string; clusterName?: string; numberOfNodes?: number }
export interface EsClusterInfo { version?: string; clusterName?: string; nodes?: unknown[] }
export interface EsSearchResult { hits: Record<string, unknown>[]; total: number; aggs?: Record<string, unknown> }
export interface EsRestResult { status: number; body: unknown; raw: string }
