// SSH-only stubs for pure K8s service modules. These modules are only used by
// optional K8s tab components; alias them so their source is not included in the
// SSH-only production bundle.

export interface ColoredCell { text: string; tone?: 'ok' | 'warn' | 'err' }
export interface RowUsage { cpu: number; mem: number }
export interface DetailField { label: string; value: string }
export interface DetailSection { label: string; fields: DetailField[] }
export interface ResourceDescriptor {
  kind: string
  resource: string
  namespaced: boolean
  listPath: (ns: string) => string
  watchPath: (ns: string, resourceVersion: string) => string
}
export type ResourceGroup = 'workloads' | 'network' | 'config' | 'storage' | 'rbac' | 'cluster'

export const RESOURCES: ResourceDescriptor[] = []

export function getResource(_key: string): ResourceDescriptor | undefined {
  return undefined
}

export function ingressRuleLinks(_ingress: any): { text: string; url?: string }[] {
  return []
}

export function configMapEntries(_data: Record<string, string> | undefined): [string, string][] {
  return []
}

export function age(_ts: string | undefined): string {
  return ''
}

export function genericDetailSections(): DetailSection[] {
  return []
}

export interface Usage { cpu: number; mem: number }

export function parsePodMetricsList(_raw: any): Map<string, Usage> {
  return new Map()
}

export function parseNodeMetricsList(_raw: any): Map<string, Usage> {
  return new Map()
}

export async function fetchPodMetrics(_connId: string, _ns: string): Promise<Map<string, Usage> | null> {
  return null
}

export async function fetchNodeMetrics(_connId: string): Promise<Map<string, Usage> | null> {
  return null
}

export async function deleteResource(_connId: string, _selfPath: string, _force = false): Promise<void> {
  return undefined
}

export async function restartWorkload(_connId: string, _kind: string, _ns: string, _name: string, _nowIso: string): Promise<void> {
  return undefined
}

export async function scaleWorkload(_connId: string, _apiBase: string, _ns: string, _name: string, _replicas: number): Promise<void> {
  return undefined
}

export async function cordonNode(_connId: string, _name: string, _unschedulable: boolean): Promise<void> {
  return undefined
}

export async function drainNode(_connId: string, _name: string, _timeout: string, _deleteEmptyDir: boolean, _force: boolean, _gracePeriod: number): Promise<void> {
  return undefined
}

export async function createResource(_connId: string, _collectionPath: string, _bodyYaml: string): Promise<void> {
  return undefined
}

export async function createNamespace(_connId: string, _nsName: string): Promise<void> {
  return undefined
}

export function podsOfOwner(_pods: any[], _owner: { uid: string; kind: string }, _replicaSets: any[]): any[] {
  return []
}

export function podsOnNode(_pods: any[], _nodeName: string): any[] {
  return []
}

export interface ParsedCRD { group: string; version: string; plural: string; kind: string; scope: string }

export function parseCRD(_obj: any): ParsedCRD {
  return { group: '', version: '', plural: '', kind: '', scope: 'Namespaced' }
}

export function evalJsonPath(_obj: any, _path: string): string {
  return ''
}

export function crdListPath(_crd: ParsedCRD, _ns: string): string {
  return ''
}

export function parseCpu(_q: string): number {
  return 0
}

export function parseMemory(_q: string): number {
  return 0
}

export function formatCpu(_millicores: number): string {
  return ''
}

export function formatMemory(_bytes: number): string {
  return ''
}

export function percent(_used: number, _total: number): string {
  return ''
}
