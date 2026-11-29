// SSH-only recorder stub. The backend recorder package and its Wails bridge
// are excluded by the `ssh_only` Go build tag; this keeps retained terminal
// lifecycle code compiling without linking any recording service.

export interface RecordingMeta {
  filePath: string
  fileName: string
  sessionId: string
  startTime: number
  duration: number
  size: number
}

export interface ParsedCastHeader {
  version: number
  width: number
  height: number
  timestamp: number
  env?: Record<string, string>
}

export interface CastEvent {
  time: number
  type: 'o' | 'i' | string
  data: string
}

export interface ParsedCast {
  header: ParsedCastHeader | null
  events: CastEvent[]
  duration: number
}

export class TerminalRecorder {
  isRecording(): boolean {
    return false
  }

  getFilePath(): string | null {
    return null
  }

  getSessionId(): string | null {
    return null
  }

  getBytesWritten(): number {
    return 0
  }

  async start(_sessionId: string, _width: number, _height: number, _title = ''): Promise<string> {
    return ''
  }

  writeData(_data: string): void {
    // Recording is disabled in SSH-only builds.
  }

  async stop(): Promise<string> {
    return ''
  }

  async checkBackendRecording(): Promise<boolean> {
    return false
  }
}

export function maybeWarnSensitive(_warnText: string): void {
  // No recording means no sensitive-data recording warning in SSH-only builds.
}

export function getSessionRecorder(_sessionId: string): TerminalRecorder {
  return new TerminalRecorder()
}

export async function disposeSessionRecorder(_sessionId: string): Promise<void> {
  return undefined
}

export function parseCastContent(_content: string): ParsedCast {
  return { header: null, events: [], duration: 0 }
}
