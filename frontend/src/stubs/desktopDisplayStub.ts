// SSH-only desktop-display geometry stub. RDP/VNC/SPICE panes are unretained
// in this profile; session config only carries these shape types for JSON
// round-trip compatibility, so no display engine or canvas logic is linked.

export interface DesktopRect {
  x: number
  y: number
  width: number
  height: number
}

export interface DesktopDisplay extends DesktopRect {
  id: number
  primary?: boolean
}

export interface DesktopRegion extends DesktopRect {
  id: string
  name: string
}

export interface DesktopView {
  selected: string
  regions?: DesktopRegion[]
  region?: DesktopRect
}

export interface DesktopPreview {
  dataUrl: string
  width: number
  height: number
}

export interface DesktopDisplayState {
  displays: DesktopDisplay[]
  width: number
  height: number
  view: DesktopView
}

export function validDesktopRect(_rect: DesktopRect, _width: number, _height: number): boolean {
  return false
}

export function parseExtendedDisplays(_bytes: Uint8Array): DesktopDisplay[] {
  return []
}

export function captureVncPreview(_rfb: unknown): DesktopPreview {
  return { dataUrl: '', width: 0, height: 0 }
}

export function installVncDisplays(
  _rfb: unknown,
  _initial: DesktopView,
  _onChange: (_state: DesktopDisplayState) => void,
): { select: (_view: DesktopView) => void; destroy: () => void } {
  return { select: () => undefined, destroy: () => undefined }
}
