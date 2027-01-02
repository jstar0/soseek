// Generate the type studies with Node 24+, librsvg, ffmpeg and cwebp.
// The page texture comes from an actual SQLite extract (public domain).
import { readFileSync, writeFileSync, mkdirSync } from 'node:fs'
import { execFileSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
process.chdir(fileURLToPath(new URL('.',import.meta.url)))
const read = f => readFileSync(f, 'utf8')
const five = JSON.parse(read('../../evals/sessions-2027-01-01.json')).summary
const num = n => Math.round(n).toLocaleString('en-US')
const run = (program,args,input) => execFileSync(program,args,{input,maxBuffer:100e6})
const encode = (data, size, out) => {
  const f=run('ffmpeg',['-v','error','-f','rawvideo','-pix_fmt','rgb24','-s',size,'-i','-','-frames:v','1','-c:v','png','-f','image2pipe','-'],data)
  if(out.endsWith('.png'))writeFileSync(out,f)
  else run('cwebp',['-quiet','-q','91','-sharp_yuv','-m','6','-o',out,'--','-'],f)
}
const svg = (w,h,body) => `<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}">${body}</svg>`
const mask = (w,h,body) => run('ffmpeg',['-v','error','-i','-','-f','rawvideo','-pix_fmt','gray','-'],run('rsvg-convert',[],svg(w,h,'<rect width="100%" height="100%" fill="black"/>'+body)))
const clamp = x=>Math.max(0,Math.min(1,x)), ease=x=>clamp(x)**2*(3-2*clamp(x))
const times=(n,f)=>Array.from({length:n},(_,i)=>f(i)).join('')
const text = (x,y,word,px,font,weight=500,track=0,anchor='start')=>`<text x="${x}" y="${y}" font-size="${px}" fill="white" font-family="${font}" font-weight="${weight}" letter-spacing="${track}" text-anchor="${anchor}">${word}</text>`
const sans='Helvetica Neue,Arial,sans-serif', serif='Source Han Serif SC,Georgia,serif'
const sentence = read('agents/sqlite-read.txt').split('## 2.2. Concurrency')[1].split('## 6.')[0].trim()
const TW=3584,TH=1980
const texture=mask(TW,TH,times(33,i=>text(-60,49+i*60,(sentence+' ').repeat(2).slice(17*i%sentence.length,17*i%sentence.length+180),52,serif,600,-1)))
function sample(u,v) {
  const x=Math.floor(u),y=Math.floor(v)
  if(x<0||y<0||x>=TW-1||y>=TH-1)return 0
  const a=u-x,b=v-y,j=x+TW*y
  return ((texture[j]*(1-a)+texture[j+1]*a)*(1-b)+(texture[j+TW]*(1-a)+texture[j+TW+1]*a)*b)/255
}
const themes = {
  dark:{paper:[10,10,11],type:[246,244,237],inks:[[35,49,128],[66,102,244],[147,178,255],[230,211,215],[255,129,104],[229,76,44]]},
  light:{paper:[250,249,245],type:[17,17,18],inks:[[120,161,255],[45,86,223],[23,26,92],[75,35,78],[216,60,37],[255,144,95]]}
}
function pigment(colors,t) {
  const a=clamp(t)*(colors.length-1),i=Math.min(colors.length-2,Math.floor(a)), k=a-i
  return colors[i].map((v,c)=>v+(colors[i+1][c]-v)*k)
}
const blend = (x,y,a)=>x+(y-x)*a
function title(theme,file,width=1920,height=676,share=false) {
  const {paper,type,inks}=themes[theme]
  const A=width/1920, B=height/676
  const label=mask(width,height,groupTitle(A,B,share))
  const pixels=Buffer.alloc(width*height*3)
  const {exp,cos,sin,atan2,hypot}=Math
  for(let j=0;j<height;j++)for(let i=0;i<width;i++) {
    const x=i/width, y=j/height, idx=j*width+i
    const dx=(x-.73)*2.65, dy=(y-.51)*1.02
    const a=atan2(dy,dx),r=hypot(dx,dy),ll=exp(-2.45*r*r)
    // Bend a continuous page of type around an offset reading point.
    const angle=1.84*ll-.37, wave=.07*sin(3.9*dy-1.5*dx)
    const u=dx*cos(angle)+dy*sin(angle),v=-dx*sin(angle)+dy*cos(angle)
    const s=1+.86*exp(-6*(u*u+v*v))
    const U=1700+u*1580/s, V=950+(v+wave)*1580/s
    const color=pigment(inks,.54+.6*sin(a+angle*1.5)*clamp(2.4*r))
    const power=(.12+.86*exp(-1.75*r*r)) * ease((x-.32)*4)
    const f=sample(U,V)*power,grain=(sin(i*12.9898+j*78.233)*43758.5453%1)*2.5
    for(let q=0;q<3;q++) pixels[3*idx+q]=Math.max(0,Math.min(255,blend(blend(paper[q],color[q],f)+grain,type[q],label[idx]/255)))
  }
  encode(pixels,width+'x'+height,file)
}
function groupTitle(A,B,share){
  const cap=share ? text(3,132,'Web search for AI agents',47,serif,500,-1) : ''
  return `<g transform="translate(${112*A} ${338*B-(share?45*A:0)}) scale(${A})">${text(0,63,'soseek',196,sans,600,-5)}${cap}</g>`
}

// A recorded search on 2026-12-26. Topic labels follow the results in order.
// B and C both found “How often should you change your password? What NIST says” in slot 7.
const pages=[
  ['Four services','Password policy','Identity guidelines','Forced expiry','Password rotation','FTC technologist','Online services','Too often'],
  ['Every 90 days','Requirements','NIST guidance','Outdated advice','Changes in 2026','How often?','What NIST says','Weak passwords'],
  ['NIST SP 800-63B','NIST frequency','Key updates','Best practices','Updated guidance','For businesses','What NIST says','Guidelines in 2020']
]
const inkText=(x,y,value,px,color,style=serif,weight=500,space=-1,align='start')=>
  text(x,y,value,px,style,weight,space,align).replace('fill="white"','fill="'+color+'"')
const move=(x,y,body,tf='')=>`<g transform="translate(${x} ${y}) ${tf}">${body}</g>`
const field=(w,h,v)=>`<rect width="${w}" height="${h}" fill="${v}"/>`
function picture(id,mode,H,body) {
  const W=1920
  const surface=svg(W,H,field(W,H,mode==='dark'?'#0a0a0b':'#faf9f5')+body)
  const data=run('rsvg-convert',[],surface)
  run('cwebp',['-quiet','-q','94','-m','6','-sharp_yuv','-o',id+'-'+mode+'.webp','--','-'],data)
}
function plates(mode) {
  const dark=mode==='dark', paper=dark?'#0a0a0b':'#faf9f5', fg=dark?'#f6f3eb':'#111114',
    subtle=dark?'#acadb7':'#575862', trace=dark?'#424249':'#cac9c6',
    blue=dark?'#9abfff':'#204cd8', red=dark?'#ff956e':'#bc341a'
  const paint=`<defs>
    <linearGradient id="mist" x1="0" y1="0" x2="0" y2="1"><stop stop-color="${paper}"/><stop offset=".44" stop-color="${paper}" stop-opacity="0"/><stop offset=".6" stop-color="${paper}" stop-opacity="0"/><stop offset="1" stop-color="${paper}"/></linearGradient>
    <linearGradient id="side"><stop stop-color="${paper}" stop-opacity="0"/><stop offset=".88" stop-color="${paper}" stop-opacity="0"/><stop offset="1" stop-color="${paper}"/></linearGradient>
  </defs>`
  const label=(x,y,s,c=subtle)=>inkText(x,y,s,32,c,sans,500,0)
  // Two columns carry the same highlighted line. Put the 24 hits on a single sheet.
  const cols=pages.map((p,i)=>move(72+396*i,118,
    inkText(0,-11,'ABC'[i],38,fg,sans,500)+inkText(321,-11,'08',31,subtle,sans,400,-1,'end')+
    `<path d="M0 16H329" stroke="${trace}" stroke-width="2"/>`+
    p.map((v,j)=>{
      const dup=i>0&&j===6
      return inkText(0,69+47*j,v,dup?34:31,dup?blue:subtle,serif,dup?700:500,-.4)
    }).join('')+field(375,455,'url(#side)'))).join('')
  const count=inkText(1290,388,23,334,fg,serif,600,-19)+inkText(1319,476,'8 + 8 + 8 − 1',56,blue,sans,500,-2)
  picture('search',mode,584,paint+cols+count)
  // Two clauses from the captured page. Grey type is still readable at source size.
  const lead=sentence.split('However')[0].trim()
  const quote=lead.substring(lead.indexOf('writers and readers'))
  const pull=sentence.slice(sentence.indexOf('there can only'))
  const background=times(10,i=>inkText(-160-(i*219)%440,5+i*73,(sentence+' ').repeat(2).slice(17*i,17*i+125),61,trace,serif,500,-1.4))
  const extracted=label(96,111,'sqlite.org    /    WAL    /    § 2.2')+
    inkText(88,262,'“… '+quote,70,fg,serif,600,-2.3)+
    inkText(88,393,'… '+pull.slice(0,-1)+'.”',85,blue,serif,600,-2.6)
  picture('passage',mode,554,paint+background+field(1920,554,'url(#mist)')+`<rect width="1920" height="554" fill="${paper}" opacity=".72"/>`+extracted)
  // Length is proportional to median new context per session. One comparison per row.
  const measures=[['built-in',five.builtin,fg],['search + read',five.soseek,blue],['answer',five.answer,red]]
  const baseline=five.builtin.median_context
  const bands=measures.map(([name,item,tone],i)=>{
    const w=996*item.median_context/baseline
    const stripes=times(175,k=>{
      const x=k/175
      return `<rect x="${(x*w).toFixed(2)}" y="0" width="${(w/175*.78).toFixed(2)}" height="64" fill="${tone}" opacity="${(.36+.64*x).toFixed(2)}"/>`
    })
    return move(84,90+i*142,
        inkText(0,49,name,46,fg,sans,500,-1.3)+move(363,0,stripes)+
        inkText(1750,61,num(item.median_context),87,tone,serif,600,-3.4,'end'))
  }).join('')
  picture('context',mode,526,bands)
}
for(const mode of ['dark','light']) {
  if(!process.argv.includes('--figures')) title(mode,'sources-'+mode+'.webp')
  plates(mode)
}
if (process.argv.includes('--share')) {
  mkdirSync('../../output/launch', { recursive: true })
  title('dark','../../output/launch/share.png',1280,640,true)
}
