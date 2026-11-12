// Gold palette of the Copium coin, shared by the 3D coin and the flat icon.

/** Radial gradient of the coin face, from the highlight to the edge. */
export const FACE_STOPS = [
    { offset: 0, color: '#fff8dc' },
    { offset: 0.5, color: '#ffe38f' },
    { offset: 0.85, color: '#f5b923' },
    { offset: 1, color: '#b07d0a' },
] as const

/** Polished edge of the 3D coin. */
export const RIM = '#d9a21b'

/** Warm glow so the coin keeps its colour in the dark scene. */
export const GLOW = '#ffb703'
