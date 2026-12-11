<script setup lang="ts">
import { ref, watch } from "vue";

// Ambient decorative background for DocyardHero's `background="network"`:
// several small clusters of nodes, each connected pairwise across the
// cluster's two halves (source-like and target-like) by pulsing edges. A
// seeded PRNG keeps the layout identical on every render and every
// viewport width, so it never introduces a hydration mismatch and never
// looks different across visits. Colour follows --ui-primary, so it
// tracks whatever theme or preset is active rather than a fixed hex value.

const canvas = ref<HTMLCanvasElement | null>(null);
const colorMode = useColorMode();

// Repaints the current frame from outside the rAF loop; set once the canvas
// is live. The animated path redraws on its own, but a resize or a theme
// change has to come through here, because under reduced motion there is no
// loop and nothing else would ever put the still frame back.
let repaint: (() => void) | null = null;

const reduceMotion =
  typeof matchMedia === "function" &&
  matchMedia("(prefers-reduced-motion: reduce)").matches;

// --ui-primary is defined per colour scheme, so what it resolves to changes
// with the class Nuxt's colour mode puts on <html>.
//
// Read as the canvas's own computed `color` rather than as the custom
// property: --ui-primary holds an oklch() with a calc() inside it, and
// canvas's colour parser rejects calc() outright -- assigning it to
// strokeStyle is a silent no-op that leaves every stroke the default black.
// getComputedStyle resolves it to a colour canvas does accept, and the
// scoped `color: var(--ui-primary)` below is what makes that work.
let primary = "#888";
const readPrimary = () => {
  const el = canvas.value;
  if (!el) return;
  const v = getComputedStyle(el).color;
  if (v) primary = v;
};

// Watching the colour mode -- the same thing Mermaid and BenchChart do --
// rather than polling getComputedStyle on a timer: the animated path would
// pay for a style recalculation nothing asked for, and the reduced-motion
// path would poll forever with nothing to repaint while still showing the
// previous theme's colour. The class swap happens outside Vue's own render
// pass, so read the new value on the next frame rather than in the watcher.
watch(
  () => colorMode.value,
  () =>
    requestAnimationFrame(() => {
      readPrimary();
      repaint?.();
    }),
);

// Sets up the effect on one canvas element; its teardown goes to onCleanup.
const start = (el: HTMLCanvasElement, onCleanup: (fn: () => void) => void) => {
  const ctx = el.getContext("2d");
  if (!ctx) return;

  let raf = 0;
  let ro: ResizeObserver | null = null;
  // Registered before anything below takes effect, so a throw part-way
  // through setup is still undone at the next run or at unmount.
  onCleanup(() => {
    cancelAnimationFrame(raf);
    ro?.disconnect();
    // Drops the closure over the dead canvas, and makes a colour-mode
    // watcher frame that lands after teardown a no-op.
    repaint = null;
  });

  // Seeded xorshift RNG.
  let s = 0xd3adb33f;
  const rand = () => {
    s ^= s << 13;
    s ^= s >> 17;
    s ^= s << 5;
    return (s >>> 0) / 0xffffffff;
  };

  // A cluster is a small bipartite-style graph placed at (cx, cy) in
  // normalised canvas space. `angle` rotates the axis that separates the
  // two halves; `spread` sets the inter-half distance; `depth` scales
  // opacity and node size to suggest visual depth.
  interface ClusterSpec {
    cx: number;
    cy: number;
    n: number;
    spread: number;
    angle: number;
    phase: number;
    depth: number;
  }
  const SPECS: ClusterSpec[] = [
    {
      cx: 0.08,
      cy: 0.18,
      n: 4,
      spread: 0.1,
      angle: 0.2,
      phase: 0.0,
      depth: 0.88,
    },
    {
      cx: 0.82,
      cy: 0.78,
      n: 4,
      spread: 0.09,
      angle: -0.12,
      phase: 2.5,
      depth: 0.82,
    },
    {
      cx: 0.38,
      cy: 0.14,
      n: 5,
      spread: 0.12,
      angle: 0.42,
      phase: 1.0,
      depth: 0.9,
    },
    {
      cx: 0.62,
      cy: 0.72,
      n: 5,
      spread: 0.11,
      angle: -0.38,
      phase: 3.8,
      depth: 0.86,
    },
    {
      cx: 0.16,
      cy: 0.55,
      n: 4,
      spread: 0.08,
      angle: 1.05,
      phase: 4.2,
      depth: 0.76,
    },
    {
      cx: 0.86,
      cy: 0.38,
      n: 3,
      spread: 0.07,
      angle: -0.95,
      phase: 0.8,
      depth: 0.7,
    },
    {
      cx: 0.5,
      cy: 0.45,
      n: 6,
      spread: 0.13,
      angle: 0.06,
      phase: 0.6,
      depth: 0.92,
    },
    {
      cx: 0.28,
      cy: 0.82,
      n: 4,
      spread: 0.07,
      angle: -0.22,
      phase: 2.9,
      depth: 0.73,
    },
    {
      cx: 0.68,
      cy: 0.22,
      n: 3,
      spread: 0.06,
      angle: 0.72,
      phase: 5.1,
      depth: 0.67,
    },
    {
      cx: 0.94,
      cy: 0.58,
      n: 3,
      spread: 0.06,
      angle: 0.85,
      phase: 1.6,
      depth: 0.63,
    },
    {
      cx: 0.04,
      cy: 0.72,
      n: 3,
      spread: 0.06,
      angle: -0.65,
      phase: 3.5,
      depth: 0.61,
    },
    {
      cx: 0.54,
      cy: 0.88,
      n: 4,
      spread: 0.08,
      angle: 1.25,
      phase: 4.8,
      depth: 0.7,
    },
  ];

  // Per-node state: base position plus a slow organic drift.
  interface Pt {
    bx: number;
    by: number;
    r: number;
    phase: number;
    dx: number;
    dy: number;
    ds: number;
  }

  interface Cluster {
    a: Pt[];
    b: Pt[];
    phase: number;
    depth: number;
  }

  // For each spec, generate the two node halves. `a` sits at the -perp
  // offset, `b` at +perp; `b` is index-reversed so a[i]-b[i] edges cross,
  // which reads as "connections," not just "two parallel rows."
  const clusters: Cluster[] = SPECS.map((spec) => {
    const { cx, cy, n, spread, angle, depth } = spec;
    const perpX = Math.cos(angle + Math.PI / 2);
    const perpY = Math.sin(angle + Math.PI / 2);
    const paraX = Math.cos(angle);
    const paraY = Math.sin(angle);

    const sep = spread * 0.9;
    const fan = spread * 1.7;
    const jit = spread * 0.12;

    const makeHalf = (sign: number, reverse: boolean): Pt[] =>
      Array.from({ length: n }, (_, i) => {
        const idx = reverse ? n - 1 - i : i;
        const t = (idx / Math.max(n - 1, 1) - 0.5) * fan;
        return {
          bx: cx + sign * perpX * sep + paraX * t + (rand() - 0.5) * jit,
          by: cy + sign * perpY * sep + paraY * t + (rand() - 0.5) * jit,
          r: rand() * 1.4 + 1.1,
          phase: rand() * Math.PI * 2,
          dx: (rand() - 0.5) * 0.012,
          dy: (rand() - 0.5) * 0.018,
          ds: rand() * 0.14 + 0.07,
        };
      });

    return {
      a: makeHalf(-1, false),
      b: makeHalf(1, true),
      phase: spec.phase,
      depth,
    };
  });

  // The bitmap is sized in device pixels and scaled back to CSS pixels, so
  // the sub-pixel strokes and the small nodes stay sharp on a HiDPI display
  // instead of being stretched by width/height: 100%. Capped at 2: past
  // that a decorative layer is paying for pixels nobody can see.
  let cssW = 0;
  let cssH = 0;
  const resize = () => {
    const dpr = Math.min(window.devicePixelRatio || 1, 2);
    cssW = el.offsetWidth;
    cssH = el.offsetHeight;
    el.width = Math.round(cssW * dpr);
    el.height = Math.round(cssH * dpr);
    // Assigning width/height clears the bitmap and drops the transform, so
    // both the scale and the frame itself have to be reapplied. The frame
    // especially: ResizeObserver fires on observe() and again on any
    // font-load reflow, window resize or orientation change, and under
    // reduced motion nothing would ever draw it back.
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    repaint?.();
  };

  readPrimary();

  const started = performance.now();
  const nodePos = (pt: Pt, t: number, W: number, H: number) => ({
    x: (pt.bx + Math.sin(t * pt.ds + pt.phase) * pt.dx) * W,
    y: (pt.by + Math.sin(t * pt.ds * 1.4 + pt.phase + 1.2) * pt.dy) * H,
  });

  // Kept so repaint() can reproduce the frame that is currently on screen.
  let lastT = 0;
  const drawFrame = (t: number) => {
    lastT = t;
    const W = cssW;
    const H = cssH;
    if (!W || !H) return;

    ctx.clearRect(0, 0, W, H);

    for (const cl of clusters) {
      const { a, b, phase, depth } = cl;
      const n = a.length;

      for (let i = 0; i < n; i++) {
        const pa = nodePos(a[i]!, t, W, H);
        const pb = nodePos(b[i]!, t, W, H);
        // Clamped at zero: the raw curve dips to -0.2, and canvas ignores an
        // out-of-range globalAlpha rather than clamping it, so the edge would
        // keep whatever alpha the previous operation set -- fully opaque for
        // the first edge of a frame, after the reset at the end of the last.
        const pulse = Math.max(
          0,
          0.4 + 0.6 * Math.sin(t * 0.28 + phase + i * ((Math.PI * 2) / n)),
        );
        ctx.beginPath();
        ctx.moveTo(pa.x, pa.y);
        ctx.lineTo(pb.x, pb.y);
        ctx.strokeStyle = primary;
        ctx.globalAlpha = pulse * 0.1 * depth;
        ctx.lineWidth = 0.75;
        ctx.stroke();
      }

      for (const pt of a) {
        const { x, y } = nodePos(pt, t, W, H);
        const pulse = 0.8 + 0.2 * Math.sin(t * 0.6 + pt.phase);
        ctx.beginPath();
        ctx.arc(x, y, pt.r * pulse, 0, Math.PI * 2);
        ctx.fillStyle = primary;
        ctx.globalAlpha = 0.28 * pulse * depth;
        ctx.fill();
      }

      for (const pt of b) {
        const { x, y } = nodePos(pt, t, W, H);
        const pulse = 0.8 + 0.2 * Math.sin(t * 0.55 + pt.phase);
        ctx.beginPath();
        ctx.arc(x, y, pt.r * pulse, 0, Math.PI * 2);
        ctx.fillStyle = primary;
        ctx.globalAlpha = 0.19 * pulse * depth;
        ctx.fill();
      }
    }
    ctx.globalAlpha = 1;
  };

  repaint = () => drawFrame(lastT);

  // Sizes the bitmap and paints the first frame; the observer keeps both in
  // step with the element from here on.
  resize();
  ro = new ResizeObserver(resize);
  ro.observe(el);

  if (reduceMotion) {
    // A single still frame: the shapes read fine motionless, and this is
    // the one variant of the effect that respects the user's preference.
    // resize() has already painted it, and repaint() puts it back after a
    // resize or a colour-mode change.
    return;
  }

  const draw = (now: number) => {
    drawFrame((now - started) / 1000);
    raf = requestAnimationFrame(draw);
  };
  raf = requestAnimationFrame(draw);
};

// From the template ref, not onMounted: Nuxt's .client shim renders this
// template on a re-render its own onMounted queues, so the ref is still null
// there (and, after a hot update, even a tick later). flush: "post" so the
// element is laid out when resize() reads it. The cleanup start() registers
// runs before the next callback and when the component unmounts.
watch(
  canvas,
  (el, _prev, onCleanup) => {
    if (el) start(el, onCleanup);
  },
  { immediate: true, flush: "post" },
);
</script>

<template>
  <canvas ref="canvas" class="hbn-canvas" aria-hidden="true" />
</template>

<style scoped>
.hbn-canvas {
  /* Not painted -- read back with getComputedStyle as the colour the
   * script strokes and fills with. See readPrimary(). */
  color: var(--ui-primary);
  position: absolute;
  inset: 0;
  z-index: -1;
  width: 100%;
  height: 100%;
  display: block;
  /* Purely decorative: never the hit target in the hero's empty regions. */
  pointer-events: none;
  /* Vignette: fade toward all four edges so the pattern blends into the
   * page background rather than cutting hard at the section border. */
  mask-image: radial-gradient(
    ellipse 90% 85% at 50% 45%,
    black 30%,
    transparent 78%
  );
  -webkit-mask-image: radial-gradient(
    ellipse 90% 85% at 50% 45%,
    black 30%,
    transparent 78%
  );
}
</style>
