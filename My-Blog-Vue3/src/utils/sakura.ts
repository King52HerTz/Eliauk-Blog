import sakuraPetalAtlasUrl from "@/assets/theme/mahiru/sakura/sakura-petals.webp";

/**
 * Natural cherry-blossom fall rendered on one HiDPI canvas.
 *
 * The public start/stop API is intentionally stable because the foreground
 * toolbar, Mahiru wheel and admin header all use it.
 */
interface SakuraPetal {
  x: number;
  y: number;
  size: number;
  depth: number;
  rotation: number;
  spin: number;
  fallSpeed: number;
  drift: number;
  sway: number;
  phase: number;
  phaseSpeed: number;
  flip: number;
  flipSpeed: number;
  opacity: number;
  spriteIndex: number;
}

interface NetworkInformation {
  saveData?: boolean;
}

const CANVAS_ID = "sakura-canvas";
const TWO_PI = Math.PI * 2;
const REDUCED_MOTION_QUERY = "(prefers-reduced-motion: reduce)";
const ATLAS_COLUMNS = 4;
const ATLAS_ROWS = 3;
const ATLAS_SPRITE_COUNT = ATLAS_COLUMNS * ATLAS_ROWS;
const FRAME_INTERVAL = 1000 / 45;
const petalAtlas = new Image();
petalAtlas.decoding = "async";
petalAtlas.src = sakuraPetalAtlasUrl;

let canvas: HTMLCanvasElement | null = null;
let context: CanvasRenderingContext2D | null = null;
let animationId = 0;
let petals: SakuraPetal[] = [];
let lastFrame = 0;
let scrollGust = 0;
let lastScrollY = window.scrollY;
let pixelRatio = 1;

const randomBetween = (min: number, max: number): number => min + Math.random() * (max - min);

const makePetal = (randomY = true): SakuraPetal => {
  const depth = randomBetween(0.35, 1);
  return {
    x: randomBetween(-20, window.innerWidth + 20),
    y: randomY ? randomBetween(-40, window.innerHeight) : randomBetween(-150, -24),
    size: randomBetween(4.2, 8.8) * (0.68 + depth * 0.42),
    depth,
    rotation: randomBetween(0, TWO_PI),
    spin: randomBetween(-0.019, 0.019) * (0.7 + depth),
    fallSpeed: randomBetween(0.72, 1.35) * (0.78 + depth * 0.52),
    drift: randomBetween(-0.08, 0.16),
    sway: randomBetween(0.12, 0.4) * (0.6 + depth),
    phase: randomBetween(0, TWO_PI),
    phaseSpeed: randomBetween(0.017, 0.034),
    flip: randomBetween(0, TWO_PI),
    flipSpeed: randomBetween(0.025, 0.058),
    opacity: randomBetween(0.68, 0.98) * (0.78 + depth * 0.22),
    spriteIndex: Math.floor(Math.random() * ATLAS_SPRITE_COUNT),
  };
};

const makeInitialPetal = (index: number, count: number): SakuraPetal => {
  const petal = makePetal(true);
  const columnWidth = window.innerWidth / count;
  // A stratified horizontal distribution avoids a random cluster on first paint.
  petal.x = columnWidth * index + randomBetween(0, columnWidth);
  return petal;
};

/**
 * The atlas uses twelve botanical petal photographs: face-on, curled, folded,
 * edge-on, irregular and paired variants. Keeping the empty padding in each
 * cell also prevents cropped edges while the petal is rotating.
 */
const drawPetal = (ctx: CanvasRenderingContext2D, petal: SakuraPetal): void => {
  if (!petalAtlas.complete || !petalAtlas.naturalWidth) return;

  ctx.save();
  ctx.translate(petal.x, petal.y);
  ctx.rotate(petal.rotation);

  const flipScale = Math.cos(petal.flip);
  ctx.scale(Math.sign(flipScale) || 1, 0.3 + Math.abs(flipScale) * 0.7);
  ctx.globalAlpha = petal.opacity;

  const column = petal.spriteIndex % ATLAS_COLUMNS;
  const row = Math.floor(petal.spriteIndex / ATLAS_COLUMNS);
  const sourceWidth = petalAtlas.naturalWidth / ATLAS_COLUMNS;
  const sourceHeight = petalAtlas.naturalHeight / ATLAS_ROWS;
  const drawSize = petal.size * 2.8;
  ctx.drawImage(
    petalAtlas,
    column * sourceWidth,
    row * sourceHeight,
    sourceWidth,
    sourceHeight,
    -drawSize / 2,
    -drawSize / 2,
    drawSize,
    drawSize,
  );

  ctx.restore();
};

const resize = (): void => {
  if (!canvas || !context) return;
  const ratioLimit = window.innerWidth < 700 ? 1.25 : 1.55;
  pixelRatio = Math.min(window.devicePixelRatio || 1, ratioLimit);
  canvas.width = Math.floor(window.innerWidth * pixelRatio);
  canvas.height = Math.floor(window.innerHeight * pixelRatio);
  canvas.style.width = `${window.innerWidth}px`;
  canvas.style.height = `${window.innerHeight}px`;
  context.setTransform(pixelRatio, 0, 0, pixelRatio, 0, 0);
};

const updateScrollGust = (): void => {
  const nextScrollY = window.scrollY;
  const delta = Math.max(-80, Math.min(80, nextScrollY - lastScrollY));
  scrollGust = Math.max(-1.4, Math.min(1.4, scrollGust + delta * 0.008));
  lastScrollY = nextScrollY;
};

const animate = (timestamp: number): void => {
  if (!canvas || !context) return;
  if (!lastFrame) lastFrame = timestamp - FRAME_INTERVAL;
  const elapsed = timestamp - lastFrame;
  if (elapsed < FRAME_INTERVAL) {
    animationId = window.requestAnimationFrame(animate);
    return;
  }
  const delta = Math.min(elapsed / 16.667, 3);
  lastFrame = timestamp;

  context.clearRect(0, 0, window.innerWidth, window.innerHeight);
  const seconds = timestamp / 1000;
  const breeze = 0.12 + Math.sin(seconds * 0.34) * 0.12 + Math.sin(seconds * 0.11 + 1.7) * 0.09;
  const gust = Math.max(0, Math.sin(seconds * 0.16 - 0.8)) ** 7 * 0.44;
  const wind = breeze + gust + scrollGust;
  scrollGust *= Math.pow(0.94, delta);

  for (const petal of petals) {
    petal.phase += petal.phaseSpeed * delta;
    petal.flip += petal.flipSpeed * delta;
    petal.rotation += (petal.spin + Math.sin(petal.phase * 0.7) * 0.0026) * delta;
    petal.y += (petal.fallSpeed + Math.sin(petal.phase * 0.8) * 0.07) * delta;
    petal.x += (wind * (0.52 + petal.depth) + petal.drift + Math.sin(petal.phase) * petal.sway) * delta;

    const outsideBottom = petal.y > window.innerHeight + petal.size * 3;
    const outsideRight = petal.x > window.innerWidth + 90;
    const outsideLeft = petal.x < -90;
    if (outsideBottom || outsideRight || outsideLeft) Object.assign(petal, makePetal(false));
    drawPetal(context, petal);
  }

  canvas.dataset.petalCount = String(petals.length);
  canvas.dataset.running = "true";
  animationId = window.requestAnimationFrame(animate);
};

const handleVisibilityChange = (): void => {
  window.cancelAnimationFrame(animationId);
  if (document.hidden || !canvas) {
    if (canvas) canvas.dataset.running = "false";
    return;
  }
  lastFrame = 0;
  animationId = window.requestAnimationFrame(animate);
};

const stop = (): void => {
  window.cancelAnimationFrame(animationId);
  window.removeEventListener("resize", resize);
  window.removeEventListener("scroll", updateScrollGust);
  document.removeEventListener("visibilitychange", handleVisibilityChange);
  document.getElementById(CANVAS_ID)?.remove();
  canvas = null;
  context = null;
  petals = [];
  lastFrame = 0;
  scrollGust = 0;
};

const getPetalCount = (): number => {
  const connection = (navigator as Navigator & { connection?: NetworkInformation }).connection;
  if (connection?.saveData) return 10;
  if (window.innerWidth < 520) return 18;
  if (window.innerWidth < 900) return 26;
  return Math.min(44, Math.max(36, Math.round(window.innerWidth / 38)));
};

const start = (): void => {
  stop();
  if (window.matchMedia(REDUCED_MOTION_QUERY).matches) return;

  canvas = document.createElement("canvas");
  canvas.id = CANVAS_ID;
  canvas.className = "sakura-canvas";
  canvas.setAttribute("aria-hidden", "true");
  canvas.style.cssText = "position:fixed;inset:0;pointer-events:none;z-index:90;";
  document.body.appendChild(canvas);
  context = canvas.getContext("2d", { alpha: true, desynchronized: true });
  if (!context) {
    stop();
    return;
  }

  resize();
  const petalCount = getPetalCount();
  petals = Array.from({ length: petalCount }, (_, index) => makeInitialPetal(index, petalCount))
    .sort((left, right) => left.depth - right.depth);
  canvas.dataset.petalCount = String(petals.length);
  canvas.dataset.running = "true";
  lastScrollY = window.scrollY;
  window.addEventListener("resize", resize, { passive: true });
  window.addEventListener("scroll", updateScrollGust, { passive: true });
  document.addEventListener("visibilitychange", handleVisibilityChange);
  animationId = window.requestAnimationFrame(animate);
};

window.startSakura = start;
window.stopSakura = stop;

if (document.readyState === "loading") {
  document.addEventListener("DOMContentLoaded", start, { once: true });
} else {
  start();
}

export { start, stop };
