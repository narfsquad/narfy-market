import * as THREE from 'three'

import logoUrl from '@/assets/narf-logo.png'
import { FACE_STOPS, GLOW, RIM } from '@/lib/coin-colors'

const SIZE = 1024

// Decoded once and shared by every coin (hero, orbiting coins, coin rain).
let logo: Promise<HTMLImageElement> | null = null

function loadLogo() {
    if (logo) return logo
    const image = new Image()
    image.src = logoUrl
    logo = image.decode().then(() => image)
    return logo
}

/** Paints the coin face: a gold gradient, an engraved ring and the Narfsquad logo. */
function paintFace(ctx: CanvasRenderingContext2D, image: HTMLImageElement | null) {
    const gradient = ctx.createRadialGradient(
        SIZE * 0.4,
        SIZE * 0.35,
        40,
        SIZE / 2,
        SIZE / 2,
        SIZE / 2,
    )
    for (const stop of FACE_STOPS) gradient.addColorStop(stop.offset, stop.color)
    ctx.fillStyle = gradient
    ctx.fillRect(0, 0, SIZE, SIZE)

    ctx.strokeStyle = 'rgba(11, 8, 20, 0.3)'
    ctx.lineWidth = 16
    ctx.beginPath()
    ctx.arc(SIZE / 2, SIZE / 2, SIZE * 0.42, 0, Math.PI * 2)
    ctx.stroke()

    if (!image) return
    // Fit the logo into the ring with some breathing room.
    const maxWidth = SIZE * 0.68
    const width = Math.min(maxWidth, (image.width / image.height) * maxWidth)
    const height = (image.height / image.width) * width
    ctx.drawImage(image, (SIZE - width) / 2, (SIZE - height) / 2, width, height)
}

/** Creates the face texture, shared by both sides of the coin. */
function createFaceTexture() {
    const canvas = document.createElement('canvas')
    canvas.width = SIZE
    canvas.height = SIZE
    const ctx = canvas.getContext('2d')
    if (!ctx) return null

    paintFace(ctx, null)
    const texture = new THREE.CanvasTexture(canvas)
    texture.colorSpace = THREE.SRGBColorSpace
    texture.anisotropy = 8
    texture.center.set(0.5, 0.5)
    // Cylinder cap UVs are turned by 90° relative to the canvas.
    texture.rotation = Math.PI / 2

    void loadLogo()
        .then((image) => {
            paintFace(ctx, image)
            texture.needsUpdate = true
        })
        // Without the logo the coin still renders as a plain Copium coin.
        .catch(() => undefined)
    return texture
}

function faceMaterial() {
    return new THREE.MeshStandardMaterial({
        map: createFaceTexture(),
        metalness: 0.25,
        roughness: 0.35,
        emissive: GLOW,
        emissiveIntensity: 0.06,
    })
}

/**
 * Shared coin geometry and materials. A cylinder has three material groups:
 * the rim (0), the top face (1) and the bottom face (2).
 */
export function createCoinAssets() {
    const geometry = new THREE.CylinderGeometry(1, 1, 0.16, 96)
    geometry.rotateX(Math.PI / 2)

    const rim = new THREE.MeshStandardMaterial({
        color: RIM,
        metalness: 0.6,
        roughness: 0.25,
        emissive: GLOW,
        emissiveIntensity: 0.18,
    })
    const face = faceMaterial()
    return { geometry, materials: [rim, face, face] }
}
