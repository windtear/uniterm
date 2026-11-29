// Compile-time SSH-only frontend profile. The matching Go build tag is
// `ssh_only`. Vite inlines `import.meta.env.VITE_SSH_ONLY`; unset means full
// upstream UI for ordinary development/upstream builds.
export const SSH_ONLY = import.meta.env.VITE_SSH_ONLY === 'true'

export const SSH_ONLY_CONNECTION_TYPES = new Set(['ssh', 'sftp', 'scp', 'local', 'wsl', 'wsl-file', 'local-file'])

export function isSSHOnlyConnectionType(type: string | null | undefined): boolean {
  return SSH_ONLY_CONNECTION_TYPES.has(type ?? '')
}

export function isSSHOnlyConnectionConfig(config: { type?: string } | null | undefined): boolean {
  return SSH_ONLY && isSSHOnlyConnectionType(config?.type)
}
