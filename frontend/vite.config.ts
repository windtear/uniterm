import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath } from 'node:url'

const version = process.env.VITE_VERSION || 'dev'
const sshOnly = process.env.VITE_SSH_ONLY === 'true'

// SSH-only replacement modules. The Go `ssh_only` build tag excludes the
// matching backend packages; these aliases keep retained shell, terminal and
// MCP code compiling while optional UI tabs/services are absent from the bundle.
const stubUrl = (name: string) => new URL(`./src/stubs/${name}`, import.meta.url)
const optionalComponentStub = stubUrl('OptionalComponentStub.vue')

const componentPaths = [
  // Top-level component imports use './Name.vue' and retain the directoryless
  // alias key so Vite resolves them to the shared stub as well.
  './RecordList.vue',
  './TerminalPlayer.vue',
  './ImportDialog.vue',
  './ExportDialog.vue',
  './UpdateDialog.vue',
  'RDPTabContent.vue',
  'VNCTabContent.vue',
  'SPICETabContent.vue',
  'X11DesktopTabContent.vue',
  'RemoteDesktopToolbar.vue',
  'RemoteDesktopKeysMenu.vue',
  'RemoteDesktopZoomSelect.vue',
  'RemoteDisplaySelect.vue',
  'RemoteMobileControls.vue',
  'DesktopRegionEditor.vue',
  'DBTabContent.vue',
  'RedisTabContent.vue',
  'MongoDBTabContent.vue',
  'ElasticsearchTabContent.vue',
  'MonitorTabContent.vue',
  'K8sTabContent.vue',
  'ContainerTabContent.vue',
  'K8sBreadcrumb.vue',
  'K8sCreateDialog.vue',
  'K8sDetailDrawer.vue',
  'K8sOverview.vue',
  'K8sResourceList.vue',
  'K8sTree.vue',
  'ContainerCommitDialog.vue',
  'ContainerCreateDialog.vue',
  'ContainerDetailDrawer.vue',
  'ContainersView.vue',
  'ContainerTree.vue',
  'ImageArchiveDialog.vue',
  'ImageDetailDrawer.vue',
  'ImagesView.vue',
  'ImageTransferDialog.vue',
  'RegistryLoginDialog.vue',
  'OverviewView.vue',
  'DBObjectList.vue',
  'DBQueryEditor.vue',
  'DBResultGrid.vue',
  'DBTableStructure.vue',
  'DBTreePanel.vue',
  'DBCellEditorDialog.vue',
  'ElasticsearchIndexView.vue',
  'MongoDBCollectionView.vue',
  'netscan/NetworkScanTabContent.vue',
  'packetcap/PacketCaptureTabContent.vue',
  'packetcap/FieldTree.vue',
  'firewall/FirewallTabContent.vue',
  'localsrv/LocalServices.vue',
  'MonitorOverviewSidebar.vue',
  'ExportDialog.vue',
  'ImportDialog.vue',
  'UpdateDialog.vue',
  'RecordList.vue',
  'TerminalPlayer.vue',
]

const sshOnlyAliases: Record<string, string> = Object.fromEntries([
  ...componentPaths.flatMap(path => {
    const bare = path.startsWith('./') ? path.slice(2) : path
    return [
      [`./components/${bare}`, optionalComponentStub.href],
      [`./${bare}`, optionalComponentStub.href],
      [`../components/${bare}`, optionalComponentStub.href],
    ]
  }),
  ...[
    ['services/terminalRecorder', 'terminalRecorderStub.ts'],
    ['./terminalRecorder', 'terminalRecorderStub.ts'],
    ['../services/terminalRecorder', 'terminalRecorderStub.ts'],
    ['composables/useUpdateCheck', 'useUpdateCheckStub.ts'],
    ['stores/containerStore', 'containerStoreStub.ts'],
    ['stores/k8sStore', 'k8sStoreStub.ts'],
    ['services/containerClient', 'containerClientStub.ts'],
    ['services/k8sClient', 'k8sClientStub.ts'],
    ['services/k8sResources', 'k8sPureServiceStubs.ts'],
    ['services/k8sMetrics', 'k8sPureServiceStubs.ts'],
    ['services/k8sActions', 'k8sPureServiceStubs.ts'],
    ['services/k8sCrd', 'k8sPureServiceStubs.ts'],
    ['services/k8sQuantity', 'k8sPureServiceStubs.ts'],
    ['composables/useContainerImageOperation', 'containerImageOperationStub.ts'],
    ['composables/useDbSqlHistory', 'dbSqlHistoryStub.ts'],
    ['composables/useRemoteDesktopPreferences', 'remoteDesktopPreferencesStub.ts'],
    ['composables/useRemoteCaptureCredentials', 'remoteCaptureCredentialsStub.ts'],
  ].flatMap(([modulePath, stub]) => [
    [`./${modulePath}`, stubUrl(stub).href],
    [`../${modulePath}`, stubUrl(stub).href],
  ]),
  ...['container', 'database', 'redis', 'mongodb', 'elasticsearch', 'k8s'].flatMap(type => [
    [`./types/${type}`, stubUrl('optionalTypesStub.ts').href],
    [`../types/${type}`, stubUrl('optionalTypesStub.ts').href],
  ]),
])

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@novnc-internals': fileURLToPath(new URL('./node_modules/@novnc/novnc/core', import.meta.url)),
      ...(sshOnly ? sshOnlyAliases : {})
    }
  },
  define: {
    'import.meta.env.VITE_VERSION': JSON.stringify(version),
    'import.meta.env.VITE_SSH_ONLY': JSON.stringify(String(sshOnly))
  },
  // esnext everywhere so the dev server's esbuild transform also accepts
  // top-level await (used by @novnc/novnc). `build.target` alone only affects
  // the production bundle; without this the `wails3 dev` Vite server crashes.
  build: {
    target: 'esnext'
  },
  esbuild: {
    target: 'esnext'
  },
  // NOTE: no optimizeDeps target needed on Vite 8 (rolldown pre-bundling does
  // no syntax downleveling, so TLA in deps passes through untouched; the old
  // optimizeDeps.esbuildOptions.target is deprecated and has no rolldown
  // equivalent).
  server: {
    host: '127.0.0.1',
    port: 34115,
    strictPort: true
  }
})
