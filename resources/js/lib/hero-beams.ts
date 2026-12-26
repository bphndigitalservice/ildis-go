import { Camera, Color, Mesh, PlaneGeometry, Scene, ShaderMaterial, Vector2, WebGLRenderer } from 'three';

export interface HeroBeamsScene {
    setPaused: (paused: boolean) => void;
    dispose: () => void;
}

// `maxLuminance` keeps white text on the brightest dark beam above 4.5:1. The
// light beams are all pale enough for black text.
const palettes = {
    dark: { base: '#000000', blue: '#0b4f7d', amber: '#c47f2c', cream: '#b8954f', maxLuminance: 0.17 },
    light: { base: '#ffffff', blue: '#6db3df', amber: '#f0b45c', cream: '#f7d79e', maxLuminance: 1 },
} as const;

const vertexShader = /* glsl */ `
    void main() {
        gl_Position = vec4(position.xy, 0.0, 1.0);
    }
`;

const fragmentShader = /* glsl */ `
    uniform vec2 resolution;
    uniform float pixelRatio;
    uniform float time;
    uniform vec3 base;
    uniform vec3 blue;
    uniform vec3 amber;
    uniform vec3 cream;
    uniform float maxLuminance;

    const float CELL = 4.0;
    const float SCALE = 620.0;

    float hash(vec2 p) {
        p = fract(p * vec2(123.34, 456.21));
        p += dot(p, p + 45.32);
        return fract(p.x * p.y);
    }

    float noise(vec2 p) {
        vec2 i = floor(p);
        vec2 f = fract(p);
        vec2 u = f * f * (3.0 - 2.0 * f);
        return mix(
            mix(hash(i), hash(i + vec2(1.0, 0.0)), u.x),
            mix(hash(i + vec2(0.0, 1.0)), hash(i + vec2(1.0, 1.0)), u.x),
            u.y
        );
    }

    void main() {
        vec2 px = gl_FragCoord.xy / pixelRatio;
        vec2 p = ((floor(px / CELL) + 0.5) * CELL - 0.5 * resolution) / SCALE;
        float along = (p.x + p.y) * 0.7071;
        float across = (p.x - p.y) * 0.7071;

        // Each fold brightens slowly, then drops off at a hard crease.
        float bend = (noise(vec2(along * 0.8, time * 0.07)) - 0.5) * 0.35;
        float s = across * 2.3 + 0.3 * sin(across * 3.4 + time * 0.05) + bend - time * 0.03;
        float f = fract(s);
        float fold = smoothstep(0.0, 0.75, f) * (1.0 - smoothstep(0.92, 1.0, f));

        float cool = smoothstep(0.15, 0.8, noise(vec2(s * 0.9 + 11.0, along * 0.7 + time * 0.05)));
        float warm = smoothstep(0.52, 0.8, noise(vec2(s * 1.3 + 3.0, along * 1.1 - time * 0.06)));
        float streak = 0.75 + 0.25 * noise(vec2(across * 16.0 - time * 0.1, along * 0.6));

        vec3 beam = mix(mix(base, blue, 0.12 + 0.88 * cool), mix(amber, cream, cool), warm);

        float y = gl_FragCoord.y / (resolution.y * pixelRatio);
        float strength = fold * streak * smoothstep(1.0, 0.65, y) * smoothstep(-0.15, 0.3, y);

        vec2 grid = step(vec2(1.0), mod(px, CELL));
        strength *= mix(0.68, 1.0, grid.x * grid.y);

        vec3 color = mix(base, beam, strength);

        float luminance = dot(color, vec3(0.2126, 0.7152, 0.0722));
        color *= min(1.0, maxLuminance / max(luminance, 0.0001));

        gl_FragColor = vec4(color, 1.0);
        #include <colorspace_fragment>
    }
`;

/** Throws when WebGL is unavailable. */
export function createHeroBeams(container: HTMLElement): HeroBeamsScene {
    const renderer = new WebGLRenderer({ alpha: false, antialias: false, powerPreference: 'low-power' });
    const uniforms = {
        resolution: { value: new Vector2(1, 1) },
        pixelRatio: { value: 1 },
        time: { value: 40 },
        base: { value: new Color() },
        blue: { value: new Color() },
        amber: { value: new Color() },
        cream: { value: new Color() },
        maxLuminance: { value: 1 },
    };
    const geometry = new PlaneGeometry(2, 2);
    const material = new ShaderMaterial({ uniforms, vertexShader, fragmentShader, depthTest: false });
    const mesh = new Mesh(geometry, material);
    mesh.frustumCulled = false;
    const scene = new Scene();
    scene.add(mesh);
    const camera = new Camera();

    const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)');
    let paused = false;
    let visible = true;
    let lastFrame: number | null = null;

    function render() {
        renderer.render(scene, camera);
    }

    function animate(now: number) {
        // Capped so the beams do not jump after a background tab wakes up.
        uniforms.time.value += lastFrame === null ? 0 : Math.min((now - lastFrame) / 1000, 0.1);
        lastFrame = now;
        render();
    }

    function updateLoop() {
        lastFrame = null;
        renderer.setAnimationLoop(paused || !visible || reducedMotion.matches ? null : animate);
    }

    function resize() {
        const { clientWidth: width, clientHeight: height } = container;
        if (width === 0 || height === 0) {
            return;
        }
        const pixelRatio = Math.min(window.devicePixelRatio, 2);
        renderer.setPixelRatio(pixelRatio);
        renderer.setSize(width, height);
        uniforms.pixelRatio.value = pixelRatio;
        uniforms.resolution.value.set(width, height);
        render();
    }

    function applyTheme() {
        const palette = palettes[document.documentElement.classList.contains('dark') ? 'dark' : 'light'];
        uniforms.base.value.set(palette.base);
        uniforms.blue.value.set(palette.blue);
        uniforms.amber.value.set(palette.amber);
        uniforms.cream.value.set(palette.cream);
        uniforms.maxLuminance.value = palette.maxLuminance;
        // Drawn right away so a paused scene and the toggle's view transition pick it up.
        render();
    }

    const themeObserver = new MutationObserver(applyTheme);
    const resizeObserver = new ResizeObserver(resize);
    const visibilityObserver = new IntersectionObserver(([entry]) => {
        visible = entry.isIntersecting;
        updateLoop();
    });

    container.append(renderer.domElement);
    applyTheme();
    resize();
    updateLoop();
    themeObserver.observe(document.documentElement, { attributeFilter: ['class'] });
    resizeObserver.observe(container);
    visibilityObserver.observe(container);
    reducedMotion.addEventListener('change', updateLoop);

    return {
        setPaused(next) {
            paused = next;
            updateLoop();
        },
        dispose() {
            renderer.setAnimationLoop(null);
            themeObserver.disconnect();
            resizeObserver.disconnect();
            visibilityObserver.disconnect();
            reducedMotion.removeEventListener('change', updateLoop);
            geometry.dispose();
            material.dispose();
            renderer.dispose();
            renderer.forceContextLoss();
            renderer.domElement.remove();
        },
    };
}
