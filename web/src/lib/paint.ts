import { arrange, CLEAR, hash, INKS, SKIN, WATER, type Drop, type Place } from "./drops.ts";
import { isDark } from "./theme.ts";

export type Spot = Place & { ink: number };
/** The pattern of the ink belongs to the body: it is the same at any size and place. */
type Look = { skin: number; time: number; scale: number; shadow: number; x: number; y: number; seed: number };
type Painter = (spots: Spot[], look: Look) => void;

const MAX = 16;
const linear = (c: number) => (c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4);
/** Colors are mixed in OKLab, where halfway between two of them looks halfway. */
function oklab(hex: string) {
  const [r, g, b] = [1, 3, 5].map((i) => linear(parseInt(hex.slice(i, i + 2), 16) / 255));
  const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b);
  const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b);
  const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);
  return [0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s, 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s, 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s];
}
const LAB = [0, 1, 2].map((depth) => [...INKS, ...CLEAR].map((ink) => oklab(ink[depth])));
const tone = (ink: number) => (ink === WATER && isDark() ? ink + 1 : ink);
export const seedOf = (text: string) => (hash(text) % 997) / 31;

const VERTEX = "attribute vec2 a;void main(){gl_Position=vec4(a,0.,1.);}";
const FRAGMENT = `precision highp float;
uniform vec2 size,origin;uniform vec3 drop[${MAX}],high[${MAX}],mid[${MAX}],deep[${MAX}];uniform float skin,time,seed,dark,shadow,wide;uniform int count;
vec3 rgb(vec3 c){float l=c.x+.3963377774*c.y+.2158037573*c.z,m=c.x-.1055613458*c.y-.0638541728*c.z,s=c.x-.0894841775*c.y-1.291485548*c.z;l*=l*l;m*=m*m;s*=s*s;
 vec3 v=vec3(4.0767416621*l-3.3077115913*m+.2309699292*s,-1.2684380046*l+2.6097574011*m-.3413193965*s,-.0041960863*l-.7034186147*m+1.707614701*s);
 v=mix(v,vec3(.8225*v.r+.1774*v.g,.0332*v.r+.9669*v.g,.0171*v.r+.0724*v.g+.9108*v.b),wide);v=clamp(v,0.,1.);
 return mix(12.92*v,1.055*pow(v,vec3(1./2.4))-.055,step(.0031308,v));}
float dust(vec2 p){p=fract(p*vec2(123.34,456.21));p+=dot(p,p+45.32);return fract(p.x*p.y);}
float soft(vec2 p){vec2 i=floor(p),f=fract(p);f=f*f*f*(f*(f*6.-15.)+10.);return mix(mix(dust(i),dust(i+vec2(1,0)),f.x),mix(dust(i+vec2(0,1)),dust(i+vec2(1,1)),f.x),f.y);}
// One skin around all drops: its distance, which way it faces, how large the drops here are, and where in them this is.
float body(vec2 p,out vec2 g,out float r,out vec2 lean){float e=0.;g=lean=vec2(0.);r=0.;for(int i=0;i<${MAX};i++){if(i>=count)break;vec2 q=p-drop[i].xy;float l=length(q),w=exp(clamp((drop[i].z-l)/skin,-60.,60.));e+=w;g+=q/max(l,.01)*w;r+=drop[i].z*w;lean+=q/max(drop[i].z,.5)*w;}
 e=max(e,1e-30);g/=e;r/=e;lean/=e;return -skin*log(e);}
// Inks run into each other only where their drops touch.
void inks(vec2 q,vec2 p,out vec3 h,out vec3 m,out vec3 d){h=m=d=vec3(0.);float n=1e-14;for(int i=0;i<${MAX};i++){if(i>=count)break;float r=max(drop[i].z,.5),a=length(q-drop[i].xy)/r,w=(exp(-a*a*2.2)+1e-5)*(1e-5+smoothstep(2.1,.3,(length(p-drop[i].xy)-r)/skin));h+=high[i]*w;m+=mid[i]*w;d+=deep[i]*w;n+=w;}h/=n;m/=n;d/=n;}
void main(){vec2 p=vec2(gl_FragCoord.x,size.y-gl_FragCoord.y);float unit=skin*11.;vec2 u=(p-origin)/unit+seed;
 vec2 w1=vec2(soft(u*1.1+vec2(0.,time*.07)),soft(u*1.1+vec2(5.2,1.3-time*.06)))-.5;
 vec2 b=p+w1*skin*.85,g,lean;float r;float d=body(b,g,r,lean);                       // no drop is a perfect circle
 vec4 o=vec4(0.);float a=smoothstep(.9,-.9,d);
 if(a>0.){
  vec2 w2=vec2(soft(u*1.2+w1*2.2+vec2(1.7,9.2)),soft(u*1.2+w1*2.2+vec2(8.3,2.8)))-.5;
  vec3 h,m,k;inks(b+w2*unit*.42,b,h,m,k);
  float t=clamp(-d/(r*.92),0.,1.),thick=sqrt(1.-(1.-t)*(1.-t));
  vec2 light=vec2(-.5,-.866);float side=dot(g,light)*(1.-thick),across=dot(lean+w2*.5,light);
  float fold=1.-abs(2.*soft(u*1.45+w2*2.8+vec2(time*.025,0.))-1.);
  float tone=.50-.40*across-.30*side+.09*(fold*fold-.35);                  // light enters above and gathers on the far side, as in water
  vec3 c=tone>.5?mix(m,h,smoothstep(.5,1.12,tone)):mix(k,m,smoothstep(-.16,.5,tone));
  c.yz*=1.+.10*wide;float lip=exp(d/(skin*.14));c.x+=.07*lip*max(-side,0.)-.04*lip*max(side,0.);
  o=vec4(rgb(c)+(dust(gl_FragCoord.xy*.37)-.5)*.016,1.)*a;}
 if(a<1.&&shadow>0.){vec2 s=b-vec2(skin*.3,skin*1.),g2,l2;float r2,f=1.-smoothstep(-skin*1.5,skin*2.1,body(s,g2,r2,l2));vec3 h,m,k;inks(s,s,h,m,k);
  float sa=f*f*mix(.23,.15,dark)*shadow*(1.-a);vec3 c=mix(m,k,.35);c.x*=mix(.9,.6,dark);
  sa+=(dust(gl_FragCoord.xy*.71)-.5)/220.*step(.004,sa);o+=vec4(rgb(c)*sa,sa);}
 gl_FragColor=o;}`;

const wideGamut = () => typeof matchMedia === "function" && matchMedia("(color-gamut: p3)").matches;
function withGL(canvas: HTMLCanvasElement): Painter | null {
  const gl = canvas.getContext("webgl", { alpha: true, premultipliedAlpha: true, antialias: false });
  if (!gl) return null;
  // Screens that can show deeper colors get them.
  const wide = "drawingBufferColorSpace" in gl && wideGamut();
  if (wide) gl.drawingBufferColorSpace = "display-p3";
  let draw: Painter | null = null;
  const start = () => {
    const program = gl.createProgram()!;
    for (const [kind, text] of [[gl.VERTEX_SHADER, VERTEX], [gl.FRAGMENT_SHADER, FRAGMENT]] as const) {
      const shader = gl.createShader(kind)!;
      gl.shaderSource(shader, text);
      gl.compileShader(shader);
      gl.attachShader(program, shader);
    }
    gl.linkProgram(program);
    if (!gl.getProgramParameter(program, gl.LINK_STATUS)) return null;
    gl.useProgram(program);
    gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer());
    gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 3, -1, -1, 3]), gl.STATIC_DRAW);
    const corner = gl.getAttribLocation(program, "a");
    gl.enableVertexAttribArray(corner);
    gl.vertexAttribPointer(corner, 2, gl.FLOAT, false, 0, 0);
    const at = (name: string) => gl.getUniformLocation(program, name);
    const u = { size: at("size"), origin: at("origin"), drop: at("drop"), high: at("high"), mid: at("mid"), deep: at("deep"), skin: at("skin"), time: at("time"), seed: at("seed"), dark: at("dark"), shadow: at("shadow"), wide: at("wide"), count: at("count") };
    const drop = new Float32Array(MAX * 3), depths = LAB.map(() => new Float32Array(MAX * 3));
    const paint: Painter = (spots, { skin, time, scale, shadow, x, y, seed }) => {
      const { width, height } = canvas;
      gl.viewport(0, 0, width, height);
      gl.disable(gl.SCISSOR_TEST);
      gl.clearColor(0, 0, 0, 0);
      gl.clear(gl.COLOR_BUFFER_BIT);
      const shown = spots.filter((s) => s.r * scale > 0.25).slice(0, MAX);
      if (!shown.length) return;
      drop.fill(0);
      shown.forEach((s, i) => {
        drop.set([s.x * scale, s.y * scale, s.r * scale], i * 3);
        depths.forEach((list, depth) => list.set(LAB[depth][tone(s.ink)], i * 3));
      });
      // Only the part of the page that has drops costs anything.
      const room = skin * 3 + 4;
      const left = Math.floor((Math.min(...shown.map((s) => s.x - s.r)) - room) * scale), right = Math.ceil((Math.max(...shown.map((s) => s.x + s.r)) + room) * scale);
      const top = Math.floor((Math.min(...shown.map((s) => s.y - s.r)) - room) * scale), bottom = Math.ceil((Math.max(...shown.map((s) => s.y + s.r)) + room) * scale);
      gl.enable(gl.SCISSOR_TEST);
      gl.scissor(left, height - bottom, Math.max(0, right - left), Math.max(0, bottom - top));
      gl.uniform2f(u.size, width, height);
      gl.uniform3fv(u.drop, drop);
      gl.uniform3fv(u.high, depths[0]);
      gl.uniform3fv(u.mid, depths[1]);
      gl.uniform3fv(u.deep, depths[2]);
      gl.uniform2f(u.origin, x * scale, y * scale);
      gl.uniform1i(u.count, shown.length);
      gl.uniform1f(u.skin, Math.max(0.5, skin * scale));
      gl.uniform1f(u.time, time);
      gl.uniform1f(u.seed, seed);
      gl.uniform1f(u.wide, wide ? 1 : 0);
      gl.uniform1f(u.dark, isDark() ? 1 : 0);
      gl.uniform1f(u.shadow, shadow);
      gl.drawArrays(gl.TRIANGLES, 0, 3);
    };
    return paint;
  };
  draw = start();
  if (!draw) return null;
  canvas.addEventListener("webglcontextlost", (e) => (e.preventDefault(), (draw = null)));
  canvas.addEventListener("webglcontextrestored", () => ((draw = start()), dispatchEvent(new Event("soseek:repaint"))));
  return (spots, look) => draw?.(spots, look);
}

/** Without WebGL the drops are plain circles; everything they say is still there. */
function withoutGL(canvas: HTMLCanvasElement): Painter {
  const c = canvas.getContext("2d");
  return (spots, { scale }) => {
    if (!c) return;
    c.setTransform(1, 0, 0, 1, 0, 0);
    c.clearRect(0, 0, canvas.width, canvas.height);
    c.scale(scale, scale);
    for (const s of spots) {
      if (s.r <= 0) continue;
      c.fillStyle = [...INKS, ...CLEAR][tone(s.ink)][1];
      c.beginPath();
      c.arc(s.x, s.y, s.r, 0, 7);
      c.fill();
    }
  };
}
export const painter = (canvas: HTMLCanvasElement): Painter => withGL(canvas) ?? withoutGL(canvas);

let shared: { canvas: HTMLCanvasElement; paint: Painter } | undefined;
export const zoomToFit = (drops: Drop[], seed: string, width: number, height: number) => {
  const a = arrange(drops, seed);
  return Math.min(width / a.width, height / a.height);
};

/** A small, still picture of drops. One hidden surface paints them all. */
export function emblem(canvas: HTMLCanvasElement, drops: Drop[], seed: string, size: number) {
  const c = canvas.getContext("2d", { colorSpace: wideGamut() ? "display-p3" : "srgb" });
  if (!c || !drops.length) return;
  shared ??= (() => {
    const canvas = document.createElement("canvas");
    return { canvas, paint: painter(canvas) };
  })();
  const scale = Math.max(2, devicePixelRatio || 1) * 1.5;
  const { places } = arrange(drops, seed);
  const zoom = zoomToFit(drops, seed, size * 0.94, size * 0.94);
  const pixels = Math.round(size * scale);
  canvas.width = canvas.height = pixels;
  if (shared.canvas.width !== pixels) shared.canvas.width = shared.canvas.height = pixels; // costly, and most pictures have one of two sizes
  shared.paint(places.map((p, i) => ({ x: size / 2 + p.x * zoom, y: size / 2 + p.y * zoom, r: p.r * zoom, ink: drops[i].ink })), { skin: SKIN * zoom, time: 0, scale, shadow: 0, x: size / 2, y: size / 2, seed: seedOf(seed) });
  c.drawImage(shared.canvas, 0, 0);
}
