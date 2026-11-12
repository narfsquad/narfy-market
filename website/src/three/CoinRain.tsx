import { Canvas, useFrame } from '@react-three/fiber'
import { useMemo, useRef, useState } from 'react'
import * as THREE from 'three'

import type { Burst } from '@/lib/celebrate'

import { createCoinAssets } from './coin'

const GRAVITY = -9

interface Particle {
    /** Seconds until this coin is launched. */
    delay: number
    position: THREE.Vector3
    velocity: THREE.Vector3
    rotation: THREE.Euler
    spin: THREE.Vector3
    scale: number
}

/** Coins start below the screen and get launched upwards in a fountain. */
function spawnParticles({ coins, spread, power }: Burst): Particle[] {
    return Array.from({ length: coins }, () => ({
        delay: Math.random() * spread,
        position: new THREE.Vector3((Math.random() - 0.5) * 3, -5, (Math.random() - 0.5) * 2),
        velocity: new THREE.Vector3(
            (Math.random() - 0.5) * 8,
            (8.5 + Math.random() * 6) * power,
            (Math.random() - 0.5) * 3,
        ),
        rotation: new THREE.Euler(Math.random() * 6, Math.random() * 6, 0),
        spin: new THREE.Vector3(Math.random() * 10, Math.random() * 10, Math.random() * 4),
        scale: 0.16 + Math.random() * 0.16,
    }))
}

function Coins({ burst }: { burst: Burst }) {
    const mesh = useRef<THREE.InstancedMesh>(null)
    const { geometry, materials } = useMemo(() => createCoinAssets(), [])
    const dummy = useMemo(() => new THREE.Object3D(), [])
    // Lazy state initializer: random once per mount, stable across renders.
    const [particles] = useState(() => spawnParticles(burst))

    useFrame((_, rawDelta) => {
        const instanced = mesh.current
        if (!instanced) return
        const delta = Math.min(rawDelta, 1 / 30)
        particles.forEach((p, i) => {
            // Waiting coins stay parked below the visible area.
            p.delay -= delta
            if (p.delay <= 0) {
                p.velocity.y += GRAVITY * delta
                p.position.addScaledVector(p.velocity, delta)
                p.rotation.x += p.spin.x * delta
                p.rotation.y += p.spin.y * delta
            }
            dummy.position.copy(p.position)
            dummy.rotation.copy(p.rotation)
            dummy.scale.setScalar(p.scale)
            dummy.updateMatrix()
            instanced.setMatrixAt(i, dummy.matrix)
        })
        instanced.instanceMatrix.needsUpdate = true
    })

    return <instancedMesh ref={mesh} args={[geometry, materials, particles.length]} />
}

/** A burst of Copium coins after a successful bet, sized to the bet. */
export default function CoinRain({ burst }: { burst: Burst }) {
    return (
        <div className="pointer-events-none fixed inset-0 z-50" aria-hidden>
            <Canvas camera={{ position: [0, 0, 8], fov: 50 }} dpr={[1, 1.5]} gl={{ alpha: true }}>
                <ambientLight intensity={0.8} />
                <directionalLight position={[3, 5, 5]} intensity={2.5} />
                <Coins burst={burst} />
            </Canvas>
        </div>
    )
}
