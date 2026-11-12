import { Float, Sparkles } from '@react-three/drei'
import { Canvas, useFrame } from '@react-three/fiber'
import { useMemo, useRef } from 'react'
import { MathUtils, type Group, type Mesh } from 'three'

import { createCoinAssets } from './coin'

function HeroCoin() {
    const ref = useRef<Mesh>(null)
    const { geometry, materials } = useMemo(() => createCoinAssets(), [])

    useFrame((state, delta) => {
        const coin = ref.current
        if (!coin) return
        coin.rotation.y += delta * 0.6
        // Lean towards the pointer for a bit of parallax.
        coin.rotation.x = MathUtils.lerp(coin.rotation.x, state.pointer.y * 0.35, 0.05)
        coin.position.x = MathUtils.lerp(coin.position.x, state.pointer.x * 0.3, 0.05)
    })

    return (
        <Float speed={2} rotationIntensity={0.3} floatIntensity={0.8}>
            <mesh ref={ref} geometry={geometry} material={materials} scale={1.6} />
        </Float>
    )
}

function OrbitingCoins({ count = 7 }: { count?: number }) {
    const group = useRef<Group>(null)
    const { geometry, materials } = useMemo(() => createCoinAssets(), [])
    const coins = useMemo(
        () =>
            Array.from({ length: count }, (_, i) => ({
                angle: (i / count) * Math.PI * 2,
                radius: 2.6 + (i % 3) * 0.35,
                height: ((i % 4) - 1.5) * 0.45,
                scale: 0.18 + (i % 3) * 0.06,
            })),
        [count],
    )

    useFrame((_, delta) => {
        const g = group.current
        if (!g) return
        g.rotation.y -= delta * 0.25
        g.children.forEach((child, i) => {
            child.rotation.y += delta * (1 + i * 0.2)
            child.rotation.x += delta * 0.5
        })
    })

    return (
        <group ref={group} rotation={[0.35, 0, 0.1]}>
            {coins.map((c) => (
                <mesh
                    key={c.angle}
                    geometry={geometry}
                    material={materials}
                    scale={c.scale}
                    position={[
                        Math.cos(c.angle) * c.radius,
                        c.height,
                        Math.sin(c.angle) * c.radius,
                    ]}
                />
            ))}
        </group>
    )
}

/** The spinning Copium coin on the landing page. */
export default function CoinHero() {
    return (
        <Canvas
            camera={{ position: [0, 0, 7], fov: 40 }}
            dpr={[1, 2]}
            gl={{ antialias: true, alpha: true }}
            aria-label="A spinning Copium coin"
        >
            <ambientLight intensity={0.4} />
            <directionalLight position={[4, 5, 6]} intensity={2.2} />
            <pointLight position={[-4, -2, 3]} intensity={30} color="#8b5cf6" />
            <HeroCoin />
            <OrbitingCoins />
            <Sparkles
                count={60}
                scale={[8, 5, 4]}
                size={2.5}
                speed={0.4}
                color="#ffd166"
                opacity={0.6}
            />
        </Canvas>
    )
}
