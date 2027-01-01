import{Br as e,Fr as t,Ft as n,Ir as r,Mr as h,Mt as a,Nr as o,Qr as s,Vt as c,Wr as l,b,dn as d,fr as f,gn as p,hr as m,i,in as g,it as _,jr as v,li as y,ln as u,lr as x,mi as S,mr as C,on as w,ot as T,pn as E,pr as D,rn as O,rt as k,tt as A,ui as j,ur as M,wn as N,yn as P}from"./index-Bf-IkfKl.js";import{t as F}from"./use-merged-state-nekgac9R.js";var I={name:`Switch`,common:w,self:function(e){let{primaryColor:t,opacityDisabled:n,borderRadius:r,textColor3:h}=e;return{...b,iconColor:h,textColor:`white`,loadingColor:t,opacityDisabled:n,railColor:`rgba(0, 0, 0, .14)`,railColorActive:t,buttonBoxShadow:`0 1px 4px 0 rgba(0, 0, 0, 0.3), inset 0 0 1px 0 rgba(0, 0, 0, 0.05)`,buttonColor:`#FFF`,railBorderRadiusSmall:r,railBorderRadiusMedium:r,railBorderRadiusLarge:r,buttonBorderRadiusSmall:r,buttonBorderRadiusMedium:r,buttonBorderRadiusLarge:r,boxShadowFocus:`0 0 0 2px ${u(t,{alpha:.2})}`}}},L=M(`switch`,`
 height: var(--n-height);
 min-width: var(--n-width);
 vertical-align: middle;
 user-select: none;
 -webkit-user-select: none;
 display: inline-flex;
 outline: none;
 justify-content: center;
 align-items: center;
`,[f(`children-placeholder`,`
 height: var(--n-rail-height);
 display: flex;
 flex-direction: column;
 overflow: hidden;
 pointer-events: none;
 visibility: hidden;
 `),f(`rail-placeholder`,`
 display: flex;
 flex-wrap: none;
 `),f(`button-placeholder`,`
 width: calc(1.75 * var(--n-rail-height));
 height: var(--n-rail-height);
 `),M(`base-loading`,`
 position: absolute;
 top: 50%;
 left: 50%;
 transform: translateX(-50%) translateY(-50%);
 font-size: calc(var(--n-button-width) - 4px);
 color: var(--n-loading-color);
 transition: color .3s var(--n-bezier);
 `,[k({left:`50%`,top:`50%`,originalTransform:`translateX(-50%) translateY(-50%)`})]),f(`checked, unchecked`,`
 transition: color .3s var(--n-bezier);
 color: var(--n-text-color);
 box-sizing: border-box;
 position: absolute;
 white-space: nowrap;
 top: 0;
 bottom: 0;
 display: flex;
 align-items: center;
 line-height: 1;
 `),f(`checked`,`
 right: 0;
 padding-right: calc(1.25 * var(--n-rail-height) - var(--n-offset));
 `),f(`unchecked`,`
 left: 0;
 justify-content: flex-end;
 padding-left: calc(1.25 * var(--n-rail-height) - var(--n-offset));
 `),x(`&:focus`,[f(`rail`,`
 box-shadow: var(--n-box-shadow-focus);
 `)]),D(`round`,[f(`rail`,`border-radius: calc(var(--n-rail-height) / 2);`,[f(`button`,`border-radius: calc(var(--n-button-height) / 2);`)])]),C(`disabled`,[C(`icon`,[D(`rubber-band`,[D(`pressed`,[f(`rail`,[f(`button`,`max-width: var(--n-button-width-pressed);`)])]),f(`rail`,[x(`&:active`,[f(`button`,`max-width: var(--n-button-width-pressed);`)])]),D(`active`,[D(`pressed`,[f(`rail`,[f(`button`,`left: calc(100% - var(--n-offset) - var(--n-button-width-pressed));`)])]),f(`rail`,[x(`&:active`,[f(`button`,`left: calc(100% - var(--n-offset) - var(--n-button-width-pressed));`)])])])])])]),D(`active`,[f(`rail`,[f(`button`,`left: calc(100% - var(--n-button-width) - var(--n-offset))`)])]),f(`rail`,`
 overflow: hidden;
 height: var(--n-rail-height);
 min-width: var(--n-rail-width);
 border-radius: var(--n-rail-border-radius);
 cursor: pointer;
 position: relative;
 transition:
 opacity .3s var(--n-bezier),
 background .3s var(--n-bezier),
 box-shadow .3s var(--n-bezier);
 background-color: var(--n-rail-color);
 `,[f(`button-icon`,`
 color: var(--n-icon-color);
 transition: color .3s var(--n-bezier);
 font-size: calc(var(--n-button-height) - 4px);
 position: absolute;
 left: 0;
 right: 0;
 top: 0;
 bottom: 0;
 display: flex;
 justify-content: center;
 align-items: center;
 line-height: 1;
 `,[k()]),f(`button`,`
 align-items: center; 
 top: var(--n-offset);
 left: var(--n-offset);
 height: var(--n-button-height);
 width: var(--n-button-width-pressed);
 max-width: var(--n-button-width);
 border-radius: var(--n-button-border-radius);
 background-color: var(--n-button-color);
 box-shadow: var(--n-button-box-shadow);
 box-sizing: border-box;
 cursor: inherit;
 content: "";
 position: absolute;
 transition:
 background-color .3s var(--n-bezier),
 left .3s var(--n-bezier),
 opacity .3s var(--n-bezier),
 max-width .3s var(--n-bezier),
 box-shadow .3s var(--n-bezier);
 `)]),D(`active`,[f(`rail`,`background-color: var(--n-rail-color-active);`)]),D(`loading`,[f(`rail`,`
 cursor: wait;
 `)]),D(`disabled`,[f(`rail`,`
 cursor: not-allowed;
 opacity: .5;
 `)])]),R=[`aria-checked`,`tabindex`,`onClick`,`onFocus`,`onBlur`,`onKeyup`,`onKeydown`],z={...O.props,size:String,value:{type:[String,Number,Boolean],default:void 0},loading:Boolean,defaultValue:{type:[String,Number,Boolean],default:!1},disabled:{type:Boolean,default:void 0},round:{type:Boolean,default:!0},"onUpdate:value":[Function,Array],onUpdateValue:[Function,Array],checkedValue:{type:[String,Number,Boolean],default:!0},uncheckedValue:{type:[String,Number,Boolean],default:!1},railStyle:Function,rubberBand:{type:Boolean,default:!0},spinProps:Object,onChange:[Function,Array]},B,V=e({name:`Switch`,props:z,slots:Object,setup(e){B===void 0&&(B=typeof CSS<`u`?CSS.supports!==void 0&&CSS.supports(`width`,`max(1px)`):!0);let{mergedClsPrefixRef:t,inlineThemeDisabled:n,mergedComponentPropsRef:r}=N(e),h=O(`Switch`,`-switch`,L,I,e,t),a=T(e,{mergedSize(t){return e.size===void 0?t?t.mergedSize.value:r?.value?.Switch?.size||`medium`:e.size}}),{mergedSizeRef:o,mergedDisabledRef:s}=a,l=y(e.defaultValue),b=j(e,`value`),f=F(b,l),p=v(()=>f.value===e.checkedValue),i=y(!1),_=y(!1),u=v(()=>{let{railStyle:t}=e;if(t)return t({focused:_.value,checked:p.value})});function x(t){let{"onUpdate:value":n,onChange:r,onUpdateValue:h}=e,{nTriggerFormInput:o,nTriggerFormChange:s}=a;n&&c(n,t),h&&c(h,t),r&&c(r,t),l.value=t,o(),s()}let S=v(()=>{let{value:e}=o,{self:{opacityDisabled:t,railColor:n,railColorActive:r,buttonBoxShadow:a,buttonColor:s,boxShadowFocus:c,loadingColor:l,textColor:b,iconColor:f,[m(`buttonHeight`,e)]:p,[m(`buttonWidth`,e)]:i,[m(`buttonWidthPressed`,e)]:g,[m(`railHeight`,e)]:_,[m(`railWidth`,e)]:v,[m(`railBorderRadius`,e)]:y,[m(`buttonBorderRadius`,e)]:u},common:{cubicBezierEaseInOut:x}}=h.value,S,C,w;return B?(S=`calc((${_} - ${p}) / 2)`,C=`max(${_}, ${p})`,w=`max(${v}, calc(${v} + ${p} - ${_}))`):(S=E((d(_)-d(p))/2),C=E(Math.max(d(_),d(p))),w=d(_)>d(p)?v:E(d(v)+d(p)-d(_))),{"--n-bezier":x,"--n-button-border-radius":u,"--n-button-box-shadow":a,"--n-button-color":s,"--n-button-width":i,"--n-button-width-pressed":g,"--n-button-height":p,"--n-height":C,"--n-offset":S,"--n-opacity-disabled":t,"--n-rail-border-radius":y,"--n-rail-color":n,"--n-rail-color-active":r,"--n-rail-height":_,"--n-rail-width":v,"--n-width":w,"--n-box-shadow-focus":c,"--n-loading-color":l,"--n-text-color":b,"--n-icon-color":f}}),C=n?g(`switch`,v(()=>o.value[0]),S,e):void 0;return{handleClick:function(){e.loading||s.value||(f.value===e.checkedValue?x(e.uncheckedValue):x(e.checkedValue))},handleBlur:function(){_.value=!1,function(){let{nTriggerFormBlur:e}=a;e()}(),i.value=!1},handleFocus:function(){_.value=!0,function(){let{nTriggerFormFocus:e}=a;e()}()},handleKeyup:function(t){e.loading||s.value||t.key===` `&&(f.value===e.checkedValue?x(e.uncheckedValue):x(e.checkedValue),i.value=!1)},handleKeydown:function(t){e.loading||s.value||t.key===` `&&(t.preventDefault(),i.value=!0)},mergedRailStyle:u,pressed:i,mergedClsPrefix:t,mergedValue:f,checked:p,mergedDisabled:s,cssVars:n?void 0:S,themeClass:C?.themeClass,onRender:C?.onRender}},render(){let{mergedClsPrefix:e,mergedDisabled:r,checked:c,mergedRailStyle:b,onRender:d,$slots:f}=this;d?.();let{checked:m,unchecked:i,icon:g,"checked-icon":v,"unchecked-icon":y}=f,u=!(a(g)&&a(v)&&a(y));return s(),t(`div`,{role:`switch`,"aria-checked":c,class:p([`${e}-switch`,this.themeClass,u&&`${e}-switch--icon`,c&&`${e}-switch--active`,r&&`${e}-switch--disabled`,this.round&&`${e}-switch--round`,this.loading&&`${e}-switch--loading`,this.pressed&&`${e}-switch--pressed`,this.rubberBand&&`${e}-switch--rubber-band`]),tabindex:this.mergedDisabled?void 0:0,style:S(this.cssVars),onClick:this.handleClick,onFocus:this.handleFocus,onBlur:this.handleBlur,onKeyup:this.handleKeyup,onKeydown:this.handleKeydown},[h(`div`,{class:p(`${e}-switch__rail`),"aria-hidden":`true`,style:S(b)},[P(()=>n(m,r=>n(i,n=>r||n?(s(),t(`div`,{key:4,"aria-hidden":!0,class:p(`${e}-switch__children-placeholder`)},[h(`div`,{class:p(`${e}-switch__rail-placeholder`)},[h(`div`,{class:p(`${e}-switch__button-placeholder`)},null,2),P(()=>r)],2),h(`div`,{class:p(`${e}-switch__rail-placeholder`)},[h(`div`,{class:p(`${e}-switch__button-placeholder`)},null,2),P(()=>n)],2)],2)):null))),h(`div`,{class:p(`${e}-switch__button`)},[P(()=>n(g,r=>n(v,h=>n(y,n=>(s(),o(_,null,{default:()=>this.loading?(s(),o(A,l({key:`loading`,clsPrefix:e,strokeWidth:20},this.spinProps),null,16,[`clsPrefix`])):this.checked&&(h||r)?(s(),t(`div`,{class:p(`${e}-switch__button-icon`),key:h?`checked-icon`:`icon`},[P(()=>h||r)],2)):!this.checked&&(n||r)?(s(),t(`div`,{class:p(`${e}-switch__button-icon`),key:n?`unchecked-icon`:`icon`},[P(()=>n||r)],2)):null},1024)))))),P(()=>n(m,n=>n&&(s(),t(`div`,{key:`checked`,class:p(`${e}-switch__checked`)},[P(()=>n)],2)))),P(()=>n(i,n=>n&&(s(),t(`div`,{key:`unchecked`,class:p(`${e}-switch__unchecked`)},[P(()=>n)],2))))],2)],6)],46,R)}}),H={xmlns:`http://www.w3.org/2000/svg`,"xmlns:xlink":`http://www.w3.org/1999/xlink`,viewBox:`0 0 512 512`},U=e({name:`CreateOutline`,render:function(e,n){return s(),t(`svg`,H,n[0]||=[h(`path`,{d:`M384 224v184a40 40 0 0 1-40 40H104a40 40 0 0 1-40-40V168a40 40 0 0 1 40-40h167.48`,fill:`none`,stroke:`currentColor`,"stroke-linecap":`round`,"stroke-linejoin":`round`,"stroke-width":`32`},null,-1),h(`path`,{d:`M459.94 53.25a16.06 16.06 0 0 0-23.22-.56L424.35 65a8 8 0 0 0 0 11.31l11.34 11.32a8 8 0 0 0 11.34 0l12.06-12c6.1-6.09 6.67-16.01.85-22.38z`,fill:`currentColor`},null,-1),h(`path`,{d:`M399.34 90L218.82 270.2a9 9 0 0 0-2.31 3.93L208.16 299a3.91 3.91 0 0 0 4.86 4.86l24.85-8.35a9 9 0 0 0 3.93-2.31L422 112.66a9 9 0 0 0 0-12.66l-9.95-10a9 9 0 0 0-12.71 0z`,fill:`currentColor`},null,-1)])}}),W={xmlns:`http://www.w3.org/2000/svg`,"xmlns:xlink":`http://www.w3.org/1999/xlink`,viewBox:`0 0 512 512`},G=e({name:`TrashOutline`,render:function(e,n){return s(),t(`svg`,W,n[0]||=[r(`<path d="M112 112l20 320c.95 18.49 14.4 32 32 32h184c17.67 0 30.87-13.51 32-32l20-320" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="32"></path><path stroke="currentColor" stroke-linecap="round" stroke-miterlimit="10" stroke-width="32" d="M80 112h352" fill="currentColor"></path><path d="M192 112V72h0a23.93 23.93 0 0 1 24-24h80a23.93 23.93 0 0 1 24 24h0v40" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="32"></path><path fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="32" d="M256 176v224"></path><path fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="32" d="M184 176l8 224"></path><path fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="32" d="M328 176l-8 224"></path>`,6)])}});async function K(e,t){let n;try{n=await fetch(e,{...t,headers:{...t?.body?{"Content-Type":`application/json`}:{},...t?.headers}})}catch{throw new i(0,`无法连接服务器，请确认 FragPanel 正在运行`)}if(!n.ok){let e=`请求失败（HTTP ${n.status}）`;try{let t=await n.json();t.error&&(e=t.error)}catch{}throw new i(n.status,e)}let r=await n.text();if(!r)return{};try{return JSON.parse(r)}catch{return{}}}function q(e,t){return K(e,{method:`POST`,body:t===void 0?void 0:JSON.stringify(t)})}function J(e,t){return K(e,{method:`PUT`,body:JSON.stringify(t)})}var Y=e=>`/api/instances/${encodeURIComponent(e)}`;function X(e,t){if(Array.isArray(e))return e;if(e&&typeof e==`object`)for(let n of t){let t=e[n];if(Array.isArray(t))return t}return[]}var Z=[{label:`通用 JSON`,value:`generic`},{label:`Discord`,value:`discord`},{label:`QQ 机器人桥`,value:`qq`},{label:`企业微信`,value:`wechat`}],Q=[{label:`实例启动`,value:`start`},{label:`实例停止`,value:`stop`},{label:`实例崩溃`,value:`crash`},{label:`实例自动重启`,value:`restart`}],$={async players(e){let t=await K(`${Y(e)}/players`),n=X(t,[`players`]);return{players:n,running:t&&typeof t==`object`&&!Array.isArray(t)?!!t.running:n.length>0}},kickPlayer(e,t,n=``){return q(`${Y(e)}/players/kick`,{name:t.name,steamId:t.steamId,address:t.address,reason:n})},banPlayer(e,t,n,r=``){return q(`${Y(e)}/players/ban`,{name:t.name,steamId:t.steamId,address:t.address,minutes:n,reason:r})},unban(e,t){return q(`${Y(e)}/players/unban`,{name:t.name??``,steamId:t.steamId??``,address:t.address??``})},async bans(e){return X(await K(`${Y(e)}/bans`),[`bans`,`items`])},referee(e,t,n={}){return q(`${Y(e)}/referee`,{action:t,params:n})},refereeStatus(e){return K(`${Y(e)}/referee/status`)},async presets(){return X(await K(`/api/presets`),[`presets`,`items`])},applyPreset(e,t){return q(`${Y(e)}/preset`,{preset:t})},async demos(e){let t=await K(`${Y(e)}/demos`);return{demos:X(t,[`demos`,`items`,`files`]),autoRecord:t&&typeof t==`object`&&!Array.isArray(t)?!!(t.autoRecord??t.auto):!1}},startDemo(e){return q(`${Y(e)}/demos/start`)},stopDemo(e){return q(`${Y(e)}/demos/stop`)},setDemoAutoRecord(e,t){return q(`${Y(e)}/demos/auto`,{enabled:t,autoRecord:t})},deleteDemo(e,t){return K(`${Y(e)}/demos/${encodeURIComponent(t)}`,{method:`DELETE`})},async downloadDemo(e,t){let n=await fetch(`${Y(e)}/demos/${encodeURIComponent(t)}/download`).catch(()=>{throw new i(0,`无法连接服务器，请确认 FragPanel 正在运行`)});if(!n.ok){let e=`请求失败（HTTP ${n.status}）`;try{let t=await n.json();t.error&&(e=t.error)}catch{}throw new i(n.status,e)}let r=await n.blob(),h=URL.createObjectURL(r),a=document.createElement(`a`);a.href=h,a.download=t,a.click(),URL.revokeObjectURL(h)},async instanceMetrics(e,t=`live`){let n=await K(`${Y(e)}/metrics?range=${encodeURIComponent(t)}`),r=X(n,[`samples`,`items`]);return{samples:r,running:n&&typeof n==`object`&&!Array.isArray(n)?!!n.running:r.length>0,retentionDays:n&&typeof n==`object`&&!Array.isArray(n)&&Number(n.retentionDays)||void 0}},systemMetrics(){return K(`/api/system/metrics`)},async nodes(){return X(await K(`/api/nodes`),[`nodes`,`items`]).map(e=>({...e,id:String(e.id??e.nodeId??``),name:String(e.name??``),url:String(e.url??e.address??e.baseUrl??``)}))},createNode(e){return q(`/api/nodes`,{...e,address:e.url,baseUrl:e.url})},updateNode(e,t){return J(`/api/nodes/${encodeURIComponent(e)}`,{...t,address:t.url,baseUrl:t.url})},deleteNode(e){return K(`/api/nodes/${encodeURIComponent(e)}`,{method:`DELETE`})},nodeHealth(e){return K(`/api/nodes/${encodeURIComponent(e)}/health`)},async nodeInstances(e){return X(await K(`/api/nodes/${encodeURIComponent(e)}/instances`),[`instances`,`items`])},async webhook(){let e=await K(`/api/settings/webhook`);return{enabled:!!e.enabled,url:e.url??``,type:e.type??`generic`,events:Array.isArray(e.events)?e.events:[]}},updateWebhook(e){return J(`/api/settings/webhook`,e)},testWebhook(){return q(`/api/settings/webhook/test`)},async autoRestart(e){let t=await K(`${Y(e)}/auto-restart`);return{enabled:!!t.enabled,maxRestarts:t.maxRestarts??3,windowMinutes:t.windowMinutes??10}},updateAutoRestart(e,t){return J(`${Y(e)}/auto-restart`,t)}};export{U as a,G as i,Z as n,V as o,$ as r,Q as t};