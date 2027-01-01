import{Br as e,En as t,Fr as n,Hr as r,Lr as i,Nr as a,Pr as o,Wt as s,_r as c,an as l,di as u,dr as d,ei as f,fr as p,gi as m,hn as h,hr as g,it as _,jt as v,oi as y,on as b,rt as x,vn as S,w,wr as C,xn as T}from"./index-Cu33KwsB.js";var E=d([d(`@keyframes spin-rotate`,`
 from {
 transform: rotate(0);
 }
 to {
 transform: rotate(360deg);
 }
 `),p(`spin-container`,`
 position: relative;
 `,[p(`spin-body`,`
 position: absolute;
 top: 50%;
 left: 50%;
 transform: translateX(-50%) translateY(-50%);
 `,[v()])]),p(`spin-body`,`
 display: inline-flex;
 align-items: center;
 justify-content: center;
 flex-direction: column;
 `),p(`spin`,`
 display: inline-flex;
 height: var(--n-size);
 width: var(--n-size);
 font-size: var(--n-size);
 color: var(--n-color);
 `,[g(`rotate`,`
 animation: spin-rotate 2s linear infinite;
 `)]),p(`spin-description`,`
 display: inline-block;
 font-size: var(--n-font-size);
 color: var(--n-text-color);
 transition: color .3s var(--n-bezier);
 margin-top: 8px;
 `),p(`spin-content`,`
 opacity: 1;
 transition: opacity .3s var(--n-bezier);
 pointer-events: all;
 `,[g(`spinning`,`
 user-select: none;
 -webkit-user-select: none;
 pointer-events: none;
 opacity: var(--n-opacity-spinning);
 `)])]),D={small:20,medium:18,large:16},O={...l.props,contentClass:String,contentStyle:[Object,String],description:String,size:{type:[String,Number],default:`medium`},show:{type:Boolean,default:!0},rotate:{type:Boolean,default:!0},spinning:{type:Boolean,validator:()=>!0,default:void 0},delay:Number,..._,strokeWidth:Number},k=r({name:`Spin`,props:O,slots:Object,setup(e){let{mergedClsPrefixRef:n,inlineThemeDisabled:r}=t(e),i=l(`Spin`,`-spin`,E,w,e,n),o=a(()=>{let{size:t}=e,{common:{cubicBezierEaseInOut:n},self:r}=i.value,{opacitySpinning:a,color:o,textColor:s}=r;return{"--n-bezier":n,"--n-opacity-spinning":a,"--n-size":typeof t==`number`?h(t):r[c(`size`,t)],"--n-color":o,"--n-text-color":s}}),d=r?b(`spin`,a(()=>{let{size:t}=e;return typeof t==`number`?String(t):t[0]}),o,e):void 0,f=s(e,[`spinning`,`show`]),p=u(!1);return y(t=>{let n;if(f.value){let{delay:r}=e;if(r){n=window.setTimeout(()=>{p.value=!0},r),t(()=>{clearTimeout(n)});return}}p.value=f.value}),{mergedClsPrefix:n,active:p,mergedStrokeWidth:a(()=>{let{strokeWidth:t}=e;if(t!==void 0)return t;let{size:n}=e;return D[typeof n==`number`?`medium`:n]}),cssVars:r?void 0:o,themeClass:d?.themeClass,onRender:d?.onRender}},render(){let{$slots:t,mergedClsPrefix:r,description:a}=this,s=t.icon&&this.rotate,c=(a||t.description)&&(f(),i(`div`,{class:S(`${r}-spin-description`)},[T(()=>a||t.description?.())],2)),l=t.icon?(f(),i(`div`,{key:1,class:S([`${r}-spin-body`,this.themeClass])},[o(`div`,{class:S([`${r}-spin`,s&&`${r}-spin--rotate`]),style:m(t.default?``:this.cssVars)},[T(()=>t.icon())],6),T(()=>c)],2)):(f(),i(`div`,{key:2,class:S([`${r}-spin-body`,this.themeClass])},[(f(),n(x,{clsPrefix:r,style:m(t.default?``:this.cssVars),stroke:this.stroke,"stroke-width":this.mergedStrokeWidth,radius:this.radius,scale:this.scale,class:S(`${r}-spin`)},null,8,[`clsPrefix`,`style`,`stroke`,`stroke-width`,`radius`,`scale`,`class`])),T(()=>c)],2));return this.onRender?.(),t.default?(f(),i(`div`,{key:3,class:S([`${r}-spin-container`,this.themeClass]),style:m(this.cssVars)},[o(`div`,{class:S([`${r}-spin-content`,this.active&&`${r}-spin-content--spinning`,this.contentClass]),style:m(this.contentStyle)},[T(()=>t.default?.())],6),e(C,{name:`fade-in-transition`},{default:()=>this.active?l:null},1024)],6)):l}});export{k as t};