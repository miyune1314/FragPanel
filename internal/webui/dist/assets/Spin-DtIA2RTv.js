import{Br as e,Fr as t,Ht as n,Mr as r,Nr as i,Qr as a,Rr as o,S,Sr as c,gn as l,hr as u,ii as d,in as f,jr as p,kt as m,li as h,lr as g,mi as _,nt as v,pn as y,pr as b,rn as x,tt as s,ur as C,wn as w,yn as T}from"./index-P2TH1F0-.js";var E=g([g(`@keyframes spin-rotate`,`
 from {
 transform: rotate(0);
 }
 to {
 transform: rotate(360deg);
 }
 `),C(`spin-container`,`
 position: relative;
 `,[C(`spin-body`,`
 position: absolute;
 top: 50%;
 left: 50%;
 transform: translateX(-50%) translateY(-50%);
 `,[m()])]),C(`spin-body`,`
 display: inline-flex;
 align-items: center;
 justify-content: center;
 flex-direction: column;
 `),C(`spin`,`
 display: inline-flex;
 height: var(--n-size);
 width: var(--n-size);
 font-size: var(--n-size);
 color: var(--n-color);
 `,[b(`rotate`,`
 animation: spin-rotate 2s linear infinite;
 `)]),C(`spin-description`,`
 display: inline-block;
 font-size: var(--n-font-size);
 color: var(--n-text-color);
 transition: color .3s var(--n-bezier);
 margin-top: 8px;
 `),C(`spin-content`,`
 opacity: 1;
 transition: opacity .3s var(--n-bezier);
 pointer-events: all;
 `,[b(`spinning`,`
 user-select: none;
 -webkit-user-select: none;
 pointer-events: none;
 opacity: var(--n-opacity-spinning);
 `)])]),D={small:20,medium:18,large:16},O={...x.props,contentClass:String,contentStyle:[Object,String],description:String,size:{type:[String,Number],default:`medium`},show:{type:Boolean,default:!0},rotate:{type:Boolean,default:!0},spinning:{type:Boolean,validator:()=>!0,default:void 0},delay:Number,...v,strokeWidth:Number},k=e({name:`Spin`,props:O,slots:Object,setup(e){let{mergedClsPrefixRef:t,inlineThemeDisabled:r}=w(e),i=x(`Spin`,`-spin`,E,S,e,t),a=p(()=>{let{size:t}=e,{common:{cubicBezierEaseInOut:n},self:r}=i.value,{opacitySpinning:a,color:o,textColor:S}=r;return{"--n-bezier":n,"--n-opacity-spinning":a,"--n-size":typeof t==`number`?y(t):r[u(`size`,t)],"--n-color":o,"--n-text-color":S}}),o=r?f(`spin`,p(()=>{let{size:t}=e;return typeof t==`number`?String(t):t[0]}),a,e):void 0,c=n(e,[`spinning`,`show`]),l=h(!1);return d(t=>{let n;if(c.value){let{delay:r}=e;if(r){n=window.setTimeout(()=>{l.value=!0},r),t(()=>{clearTimeout(n)});return}}l.value=c.value}),{mergedClsPrefix:t,active:l,mergedStrokeWidth:p(()=>{let{strokeWidth:t}=e;if(t!==void 0)return t;let{size:n}=e;return D[typeof n==`number`?`medium`:n]}),cssVars:r?void 0:a,themeClass:o?.themeClass,onRender:o?.onRender}},render(){let{$slots:e,mergedClsPrefix:n,description:S}=this,u=e.icon&&this.rotate,d=(S||e.description)&&(a(),t(`div`,{class:l(`${n}-spin-description`)},[T(()=>S||e.description?.())],2)),f=e.icon?(a(),t(`div`,{key:1,class:l([`${n}-spin-body`,this.themeClass])},[r(`div`,{class:l([`${n}-spin`,u&&`${n}-spin--rotate`]),style:_(e.default?``:this.cssVars)},[T(()=>e.icon())],6),T(()=>d)],2)):(a(),t(`div`,{key:2,class:l([`${n}-spin-body`,this.themeClass])},[(a(),i(s,{clsPrefix:n,style:_(e.default?``:this.cssVars),stroke:this.stroke,"stroke-width":this.mergedStrokeWidth,radius:this.radius,scale:this.scale,class:l(`${n}-spin`)},null,8,[`clsPrefix`,`style`,`stroke`,`stroke-width`,`radius`,`scale`,`class`])),T(()=>d)],2));return this.onRender?.(),e.default?(a(),t(`div`,{key:3,class:l([`${n}-spin-container`,this.themeClass]),style:_(this.cssVars)},[r(`div`,{class:l([`${n}-spin-content`,this.active&&`${n}-spin-content--spinning`,this.contentClass]),style:_(this.contentStyle)},[T(()=>e.default?.())],6),o(c,{name:`fade-in-transition`},{default:()=>this.active?f:null},1024)],6)):f}});export{k as t};