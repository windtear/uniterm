// SSH-only remote capture credentials stub. Packet capture and firewall panels
// are optional in this profile; tunnel credentials themselves remain retained
// through their own composable.

export function useRemoteCaptureCredentials() {
  async function resolveRemoteCaptureCredentials(_connId: string): Promise<{ user: string; password: string } | null> {
    return null
  }

  function invalidRemoteCaptureCredentials(_connId: string): void {
    return undefined
  }

  return { resolveRemoteCaptureCredentials, invalidRemoteCaptureCredentials }
}
