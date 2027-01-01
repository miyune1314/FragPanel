import{Br as e,C as t,Dr as n,Fr as r,Lt as i,Mr as a,Nr as o,Qr as s,dt as c,ft as l,gn as u,hr as d,in as f,jr as p,lr as m,mi as h,pr as g,pt as _,rn as v,tn as y,ur as b,ut as x,vn as S,wn as C,yn as w,yr as T}from"./index-BYMt7uap.js";var E=[`id`],D=[`stop-color`],O=[`stop-color`],k=[`viewBox`],A=[`d`,`stroke-width`],j=[`d`,`stroke-width`],M={success:(s(),o(c)),error:(s(),o(_)),warning:(s(),o(x)),info:(s(),o(l))},N=e({name:`ProgressCircle`,props:{clsPrefix:{type:String,required:!0},status:{type:String,required:!0},strokeWidth:{type:Number,required:!0},fillColor:[String,Object],railColor:String,railStyle:[String,Object],percentage:{type:Number,default:0},offsetDegree:{type:Number,default:0},showIndicator:{type:Boolean,required:!0},indicatorTextColor:String,unit:String,viewBoxWidth:{type:Number,required:!0},gapDegree:{type:Number,required:!0},gapOffsetDegree:{type:Number,default:0}},setup(e,{slots:t}){let i=p(()=>{let t=`gradient`,{fillColor:n}=e;return typeof n==`object`?`${t}-${T(JSON.stringify(n))}`:t});function c(t,n,r,a){let{gapDegree:o,viewBoxWidth:s,strokeWidth:c}=e,l=50+c/2,u=`M ${l},${l} m 0,50
      a 50,50 0 1 1 0,-100
      a 50,50 0 1 1 0,100`,d=Math.PI*2*50;return{pathString:u,pathStyle:{stroke:a===`rail`?r:typeof e.fillColor==`object`?`url(#${i.value})`:r,strokeDasharray:`${Math.min(t,100)/100*(d-o)}px ${s*8}px`,strokeDashoffset:`-${o/2}px`,transformOrigin:n?`center`:void 0,transform:n?`rotate(${n}deg)`:void 0}}}let l=()=>{let t=typeof e.fillColor==`object`,n=t?e.fillColor.stops[0]:``,o=t?e.fillColor.stops[1]:``;return t&&(s(),r(`defs`,null,[a(`linearGradient`,{id:i.value,x1:`0%`,y1:`100%`,x2:`100%`,y2:`0%`},[a(`stop`,{offset:`0%`,"stop-color":n},null,8,D),a(`stop`,{offset:`100%`,"stop-color":o},null,8,O)],8,E)]))};return()=>{let{fillColor:i,railColor:d,strokeWidth:f,offsetDegree:p,status:m,percentage:g,showIndicator:_,indicatorTextColor:v,unit:b,gapOffsetDegree:x,clsPrefix:S}=e,{pathString:C,pathStyle:T}=c(100,0,d,`rail`),{pathString:E,pathStyle:D}=c(g,p,i,`fill`),O=100+f;return s(),r(`div`,{class:u(`${S}-progress-content`),role:`none`},[a(`div`,{class:u(`${S}-progress-graph`),"aria-hidden":!0},[a(`div`,{class:u(`${S}-progress-graph-circle`),style:h({transform:x?`rotate(${x}deg)`:void 0})},[(s(),r(`svg`,{viewBox:`0 0 ${O} ${O}`},[w(()=>l()),a(`g`,null,[a(`path`,{class:u(`${S}-progress-graph-circle-rail`),d:C,"stroke-width":f,"stroke-linecap":`round`,fill:`none`,style:h(T)},null,14,A)]),a(`g`,null,[a(`path`,{class:u([`${S}-progress-graph-circle-fill`,g===0&&`${S}-progress-graph-circle-fill--empty`]),d:E,"stroke-width":f,"stroke-linecap":`round`,fill:`none`,style:h(D)},null,14,j)])],8,k))],6)],2),_?(s(),r(`div`,{key:0},[t.default?(s(),r(`div`,{key:0,class:u(`${S}-progress-custom-content`),role:`none`},[w(()=>t.default())],2)):(s(),r(n,{key:1},[m==="default"?(s(),r(`div`,{key:1,class:u(`${S}-progress-text`),style:h({color:v}),role:`none`},[a(`span`,{class:u(`${S}-progress-text__percentage`)},[w(()=>g)],2),a(`span`,{class:u(`${S}-progress-text__unit`)},[w(()=>b)],2)],6)):(s(),r(`div`,{key:0,class:u(`${S}-progress-icon`),"aria-hidden":!0},[(s(),o(y,{clsPrefix:S},{default:()=>M[m]},1032,[`clsPrefix`]))],2))],64))])):w(()=>null)],2)}}}),P={success:(s(),o(c)),error:(s(),o(_)),warning:(s(),o(x)),info:(s(),o(l))},F=e({name:`ProgressLine`,props:{clsPrefix:{type:String,required:!0},percentage:{type:Number,default:0},railColor:String,railStyle:[String,Object],fillColor:[String,Object],status:{type:String,required:!0},indicatorPlacement:{type:String,required:!0},indicatorTextColor:String,unit:{type:String,default:`%`},processing:{type:Boolean,required:!0},showIndicator:{type:Boolean,required:!0},height:[String,Number],railBorderRadius:[String,Number],fillBorderRadius:[String,Number]},setup(e,{slots:t}){let c=p(()=>i(e.height)),l=p(()=>typeof e.fillColor==`object`?`linear-gradient(to right, ${e.fillColor?.stops[0]} , ${e.fillColor?.stops[1]})`:e.fillColor),d=p(()=>e.railBorderRadius===void 0?e.height===void 0?``:i(e.height,{c:.5}):i(e.railBorderRadius)),f=p(()=>e.fillBorderRadius===void 0?e.railBorderRadius===void 0?e.height===void 0?``:i(e.height,{c:.5}):i(e.railBorderRadius):i(e.fillBorderRadius));return()=>{let{indicatorPlacement:i,railColor:p,railStyle:m,percentage:g,unit:_,indicatorTextColor:v,status:b,showIndicator:x,processing:S,clsPrefix:C}=e;return s(),r(`div`,{class:u(`${C}-progress-content`),role:`none`},[a(`div`,{class:u(`${C}-progress-graph`),"aria-hidden":!0},[a(`div`,{class:u([`${C}-progress-graph-line`,{[`${C}-progress-graph-line--indicator-${i}`]:!0}])},[a(`div`,{class:u(`${C}-progress-graph-line-rail`),style:h([{backgroundColor:p,height:c.value,borderRadius:d.value},m])},[a(`div`,{class:u([`${C}-progress-graph-line-fill`,S&&`${C}-progress-graph-line-fill--processing`]),style:h({maxWidth:`${e.percentage}%`,background:l.value,height:c.value,lineHeight:c.value,borderRadius:f.value})},[i===`inside`?(s(),r(`div`,{key:0,class:u(`${C}-progress-graph-line-indicator`),style:h({color:v})},[t.default?(s(),r(n,{key:0},[w(()=>t.default())],64)):(s(),r(n,{key:1},[w(()=>`${g}${_}`)],64))],6)):w(()=>null)],6)],6)],2)],2),x&&i===`outside`?(s(),r(`div`,{key:0},[t.default?(s(),r(`div`,{key:0,class:u(`${C}-progress-custom-content`),style:h({color:v}),role:`none`},[w(()=>t.default())],6)):(s(),r(n,{key:1},[b==="default"?(s(),r(`div`,{key:0,role:`none`,class:u(`${C}-progress-icon ${C}-progress-icon--as-text`),style:h({color:v})},[w(()=>g),w(()=>_)],6)):(s(),r(`div`,{key:1,class:u(`${C}-progress-icon`),"aria-hidden":!0},[(s(),o(y,{clsPrefix:C},{default:()=>P[b]},1032,[`clsPrefix`]))],2))],64))])):w(()=>null)],2)}}}),I=[`id`],L=[`stop-color`],R=[`stop-color`],z=[`d`,`stroke-width`],B=[`d`,`stroke-width`],V=[`viewBox`];function H(e,t,n=100){return`m ${n/2} ${n/2-e} a ${e} ${e} 0 1 1 0 ${2*e} a ${e} ${e} 0 1 1 0 -${2*e}`}var U=e({name:`ProgressMultipleCircle`,props:{clsPrefix:{type:String,required:!0},viewBoxWidth:{type:Number,required:!0},percentage:{type:Array,default:[0]},strokeWidth:{type:Number,required:!0},circleGap:{type:Number,required:!0},showIndicator:{type:Boolean,required:!0},fillColor:{type:Array,default:()=>[]},railColor:{type:Array,default:()=>[]},railStyle:{type:Array,default:()=>[]}},setup(e,{slots:t}){let n=p(()=>e.percentage.map((t,n)=>`${Math.PI*t/100*(e.viewBoxWidth/2-e.strokeWidth/2*(1+2*n)-e.circleGap*n)*2}, ${e.viewBoxWidth*8}`)),i=(t,n)=>{let i=e.fillColor[n],o=typeof i==`object`?i.stops[0]:``,c=typeof i==`object`?i.stops[1]:``;return typeof e.fillColor[n]==`object`&&(s(),r(`linearGradient`,{id:`gradient-${n}`,x1:`100%`,y1:`0%`,x2:`0%`,y2:`100%`},[a(`stop`,{offset:`0%`,"stop-color":o},null,8,L),a(`stop`,{offset:`100%`,"stop-color":c},null,8,R)],8,I))};return()=>{let{viewBoxWidth:o,strokeWidth:c,circleGap:l,showIndicator:d,fillColor:f,railColor:p,railStyle:m,percentage:g,clsPrefix:_}=e;return s(),r(`div`,{class:u(`${_}-progress-content`),role:`none`},[a(`div`,{class:u(`${_}-progress-graph`),"aria-hidden":!0},[a(`div`,{class:u(`${_}-progress-graph-circle`)},[(s(),r(`svg`,{viewBox:`0 0 ${o} ${o}`},[a(`defs`,null,[w(()=>g.map((e,t)=>i(e,t)))]),w(()=>g.map((e,t)=>(s(),r(`g`,{key:t},[a(`path`,{class:u(`${_}-progress-graph-circle-rail`),d:H(o/2-c/2*(1+2*t)-l*t,c,o),"stroke-width":c,"stroke-linecap":`round`,fill:`none`,style:h([{strokeDashoffset:0,stroke:p[t]},m[t]])},null,14,z),a(`path`,{class:u([`${_}-progress-graph-circle-fill`,e===0&&`${_}-progress-graph-circle-fill--empty`]),d:H(o/2-c/2*(1+2*t)-l*t,c,o),"stroke-width":c,"stroke-linecap":`round`,fill:`none`,style:h({strokeDasharray:n.value[t],strokeDashoffset:0,stroke:typeof f[t]==`object`?`url(#gradient-${t})`:f[t]})},null,14,B)]))))],8,V))],2)],2),d&&t.default?(s(),r(`div`,{key:0},[a(`div`,{class:u(`${_}-progress-text`)},[w(()=>t.default())],2)])):w(()=>null)],2)}}}),W=m([b(`progress`,{display:`inline-block`},[b(`progress-icon`,`
 color: var(--n-icon-color);
 transition: color .3s var(--n-bezier);
 `),g(`line`,`
 width: 100%;
 display: block;
 `,[b(`progress-content`,`
 display: flex;
 align-items: center;
 `,[b(`progress-graph`,{flex:1})]),b(`progress-custom-content`,{marginLeft:`14px`}),b(`progress-icon`,`
 width: 30px;
 padding-left: 14px;
 height: var(--n-icon-size-line);
 line-height: var(--n-icon-size-line);
 font-size: var(--n-icon-size-line);
 `,[g(`as-text`,`
 color: var(--n-text-color-line-outer);
 text-align: center;
 width: 40px;
 font-size: var(--n-font-size);
 padding-left: 4px;
 transition: color .3s var(--n-bezier);
 `)])]),g(`circle, dashboard`,{width:`120px`},[b(`progress-custom-content`,`
 position: absolute;
 left: 50%;
 top: 50%;
 transform: translateX(-50%) translateY(-50%);
 display: flex;
 align-items: center;
 justify-content: center;
 `),b(`progress-text`,`
 position: absolute;
 left: 50%;
 top: 50%;
 transform: translateX(-50%) translateY(-50%);
 display: flex;
 align-items: center;
 color: inherit;
 font-size: var(--n-font-size-circle);
 color: var(--n-text-color-circle);
 font-weight: var(--n-font-weight-circle);
 transition: color .3s var(--n-bezier);
 white-space: nowrap;
 `),b(`progress-icon`,`
 position: absolute;
 left: 50%;
 top: 50%;
 transform: translateX(-50%) translateY(-50%);
 display: flex;
 align-items: center;
 color: var(--n-icon-color);
 font-size: var(--n-icon-size-circle);
 `)]),g(`multiple-circle`,`
 width: 200px;
 color: inherit;
 `,[b(`progress-text`,`
 font-weight: var(--n-font-weight-circle);
 color: var(--n-text-color-circle);
 position: absolute;
 left: 50%;
 top: 50%;
 transform: translateX(-50%) translateY(-50%);
 display: flex;
 align-items: center;
 justify-content: center;
 transition: color .3s var(--n-bezier);
 `)]),b(`progress-content`,{position:`relative`}),b(`progress-graph`,{position:`relative`},[b(`progress-graph-circle`,[m(`svg`,{verticalAlign:`bottom`}),b(`progress-graph-circle-fill`,`
 stroke: var(--n-fill-color);
 transition:
 opacity .3s var(--n-bezier),
 stroke .3s var(--n-bezier),
 stroke-dasharray .3s var(--n-bezier);
 `,[g(`empty`,{opacity:0})]),b(`progress-graph-circle-rail`,`
 transition: stroke .3s var(--n-bezier);
 overflow: hidden;
 stroke: var(--n-rail-color);
 `)]),b(`progress-graph-line`,[g(`indicator-inside`,[b(`progress-graph-line-rail`,`
 height: 16px;
 line-height: 16px;
 border-radius: 10px;
 `,[b(`progress-graph-line-fill`,`
 height: inherit;
 border-radius: 10px;
 `),b(`progress-graph-line-indicator`,`
 background: #0000;
 white-space: nowrap;
 text-align: right;
 margin-left: 14px;
 margin-right: 14px;
 height: inherit;
 font-size: 12px;
 color: var(--n-text-color-line-inner);
 transition: color .3s var(--n-bezier);
 `)])]),g(`indicator-inside-label`,`
 height: 16px;
 display: flex;
 align-items: center;
 `,[b(`progress-graph-line-rail`,`
 flex: 1;
 transition: background-color .3s var(--n-bezier);
 `),b(`progress-graph-line-indicator`,`
 background: var(--n-fill-color);
 font-size: 12px;
 transform: translateZ(0);
 display: flex;
 vertical-align: middle;
 height: 16px;
 line-height: 16px;
 padding: 0 10px;
 border-radius: 10px;
 position: absolute;
 white-space: nowrap;
 color: var(--n-text-color-line-inner);
 transition:
 right .2s var(--n-bezier),
 color .3s var(--n-bezier),
 background-color .3s var(--n-bezier);
 `)]),b(`progress-graph-line-rail`,`
 position: relative;
 overflow: hidden;
 height: var(--n-rail-height);
 border-radius: 5px;
 background-color: var(--n-rail-color);
 transition: background-color .3s var(--n-bezier);
 `,[b(`progress-graph-line-fill`,`
 background: var(--n-fill-color);
 position: relative;
 border-radius: 5px;
 height: inherit;
 width: 100%;
 max-width: 0%;
 transition:
 background-color .3s var(--n-bezier),
 max-width .2s var(--n-bezier);
 `,[g(`processing`,[m(`&::after`,`
 content: "";
 background-image: var(--n-line-bg-processing);
 animation: progress-processing-animation 2s var(--n-bezier) infinite;
 `)])])])])])]),m(`@keyframes progress-processing-animation`,`
 0% {
 position: absolute;
 left: 0;
 top: 0;
 bottom: 0;
 right: 100%;
 opacity: 1;
 }
 66% {
 position: absolute;
 left: 0;
 top: 0;
 bottom: 0;
 right: 0;
 opacity: 0;
 }
 100% {
 position: absolute;
 left: 0;
 top: 0;
 bottom: 0;
 right: 0;
 opacity: 0;
 }
 `)]),G=[`aria-valuenow`,`role`],K={...v.props,processing:Boolean,type:{type:String,default:`line`},gapDegree:Number,gapOffsetDegree:Number,status:{type:String,default:`default`},railColor:[String,Array],railStyle:[String,Array],color:[String,Array,Object],viewBoxWidth:{type:Number,default:100},strokeWidth:{type:Number,default:7},percentage:[Number,Array],unit:{type:String,default:`%`},showIndicator:{type:Boolean,default:!0},indicatorPosition:{type:String,default:`outside`},indicatorPlacement:{type:String,default:`outside`},indicatorTextColor:String,circleGap:{type:Number,default:1},height:Number,borderRadius:[String,Number],fillBorderRadius:[String,Number],offsetDegree:Number},q=e({name:`Progress`,props:K,setup(e){let n=p(()=>e.indicatorPlacement||e.indicatorPosition),r=p(()=>{if(e.gapDegree||e.gapDegree===0)return e.gapDegree;if(e.type===`dashboard`)return 75}),{mergedClsPrefixRef:i,inlineThemeDisabled:a}=C(e),o=v(`Progress`,`-progress`,W,t,e,i),s=p(()=>{let{status:t}=e,{common:{cubicBezierEaseInOut:n},self:{fontSize:r,fontSizeCircle:i,railColor:a,railHeight:s,iconSizeCircle:c,iconSizeLine:l,textColorCircle:u,textColorLineInner:f,textColorLineOuter:p,lineBgProcessing:m,fontWeightCircle:h,[d(`iconColor`,t)]:g,[d(`fillColor`,t)]:_}}=o.value;return{"--n-bezier":n,"--n-fill-color":_,"--n-font-size":r,"--n-font-size-circle":i,"--n-font-weight-circle":h,"--n-icon-color":g,"--n-icon-size-circle":c,"--n-icon-size-line":l,"--n-line-bg-processing":m,"--n-rail-color":a,"--n-rail-height":s,"--n-text-color-circle":u,"--n-text-color-line-inner":f,"--n-text-color-line-outer":p}}),c=a?f(`progress`,p(()=>e.status[0]),s,e):void 0;return{mergedClsPrefix:i,mergedIndicatorPlacement:n,gapDeg:r,cssVars:a?void 0:s,themeClass:c?.themeClass,onRender:c?.onRender}},render(){let{type:e,cssVars:t,indicatorTextColor:i,showIndicator:a,status:c,railColor:l,railStyle:d,color:f,percentage:p,viewBoxWidth:m,strokeWidth:g,mergedIndicatorPlacement:_,unit:v,borderRadius:y,fillBorderRadius:b,height:x,processing:C,circleGap:T,mergedClsPrefix:E,gapDeg:D,gapOffsetDegree:O,themeClass:k,$slots:A,onRender:j}=this;return j?.(),s(),r(`div`,{class:u([k,`${E}-progress`,`${E}-progress--${e}`,`${E}-progress--${c}`]),style:h(t),"aria-valuemax":100,"aria-valuemin":0,"aria-valuenow":p,role:e===`circle`||e===`line`||e===`dashboard`?`progressbar`:`none`},[e===`circle`||e===`dashboard`?(s(),o(N,{key:0,clsPrefix:E,status:c,showIndicator:a,indicatorTextColor:i,railColor:l,fillColor:f,railStyle:d,offsetDegree:this.offsetDegree,percentage:p,viewBoxWidth:m,strokeWidth:g,gapDegree:D===void 0?e===`dashboard`?75:0:D,gapOffsetDegree:O,unit:v},S(A),1032,[`clsPrefix`,`status`,`showIndicator`,`indicatorTextColor`,`railColor`,`fillColor`,`railStyle`,`offsetDegree`,`percentage`,`viewBoxWidth`,`strokeWidth`,`gapDegree`,`gapOffsetDegree`,`unit`])):(s(),r(n,{key:1},[e===`line`?(s(),o(F,{key:0,clsPrefix:E,status:c,showIndicator:a,indicatorTextColor:i,railColor:l,fillColor:f,railStyle:d,percentage:p,processing:C,indicatorPlacement:_,unit:v,fillBorderRadius:b,railBorderRadius:y,height:x},S(A),1032,[`clsPrefix`,`status`,`showIndicator`,`indicatorTextColor`,`railColor`,`fillColor`,`railStyle`,`percentage`,`processing`,`indicatorPlacement`,`unit`,`fillBorderRadius`,`railBorderRadius`,`height`])):(s(),r(n,{key:1},[e===`multiple-circle`?(s(),o(U,{key:0,clsPrefix:E,strokeWidth:g,railColor:l,fillColor:f,railStyle:d,viewBoxWidth:m,percentage:p,showIndicator:a,circleGap:T},S(A),1032,[`clsPrefix`,`strokeWidth`,`railColor`,`fillColor`,`railStyle`,`viewBoxWidth`,`percentage`,`showIndicator`,`circleGap`])):w(()=>null)],64))],64))],14,G)}});export{q as t};