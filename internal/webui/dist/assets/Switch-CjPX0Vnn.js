import{En as f,Fr as h,Ft as x,Hr as e,Jt as i,Kr as a,Lr as o,Lt as s,Nr as c,Nt as l,Pr as u,Pt as d,S,Ut as p,X,Z as t,Zt as g,_n as _,_r as v,ai as y,an as b,at as n,cn as r,ct as C,di as w,dn as T,dr as E,ei as D,et as O,fi as k,fn as ee,fr as A,gi as j,gr as M,hn as N,hr as P,in as F,mr as I,on as L,ot as te,pn as R,qr as ne,rn as z,rt as B,vn as V,xn as H}from"./index-CjQMLBkz.js";import{n as re,t as ie}from"./use-merged-state-C7tmTnfr.js";import{t as U}from"./Input-Co7E_MLP.js";var W=e({name:`Add`,render(){return(()=>{let e=_(`b30130fbba5c5b23`);return e[0]||=u(`svg`,{width:`512`,height:`512`,viewBox:`0 0 512 512`,fill:`none`,xmlns:`http://www.w3.org/2000/svg`},[u(`path`,{d:`M256 112V400M400 256H112`,stroke:`currentColor`,"stroke-width":`32`,"stroke-linecap":`round`,"stroke-linejoin":`round`})],-1)})()}}),G=e({name:`Remove`,render(){return(()=>{let e=_(`a77472467b8adb0a`);return e[0]||=u(`svg`,{xmlns:`http://www.w3.org/2000/svg`,viewBox:`0 0 512 512`},[u(`line`,{x1:`400`,y1:`256`,x2:`112`,y2:`256`,style:`
        fill: none;
        stroke: currentColor;
        stroke-linecap: round;
        stroke-linejoin: round;
        stroke-width: 32px;
      `})],-1)})()}}),ae=F({name:`InputNumber`,common:r,peers:{Button:t,Input:O},self:function(e){let{textColorDisabled:t}=e;return{iconColorDisabled:t}}}),oe=E([A(`input-number-suffix`,`
 display: inline-block;
 margin-right: 10px;
 `),A(`input-number-prefix`,`
 display: inline-block;
 margin-left: 10px;
 `)]);function se(e){return e==null||typeof e==`string`&&e.trim()===``?null:Number(e)}function K(e){return e==null||!Number.isNaN(e)}function q(e,t){return typeof e==`number`?t===void 0?String(e):e.toFixed(t):``}function J(e){if(e===null)return null;if(typeof e==`number`)return e;{let t=Number(e);return Number.isNaN(t)?null:t}}var Y=800,ce=100,m={...b.props,autofocus:Boolean,loading:{type:Boolean,default:void 0},placeholder:String,defaultValue:{type:Number,default:null},value:Number,step:{type:[Number,String],default:1},min:[Number,String],max:[Number,String],size:String,disabled:{type:Boolean,default:void 0},validator:Function,bordered:{type:Boolean,default:void 0},showButton:{type:Boolean,default:!0},buttonPlacement:{type:String,default:`right`},inputProps:Object,readonly:Boolean,clearable:Boolean,keyboard:{type:Object,default:{}},updateValueOnInput:{type:Boolean,default:!0},round:{type:Boolean,default:void 0},parse:Function,format:Function,precision:Number,status:String,"onUpdate:value":[Function,Array],onUpdateValue:[Function,Array],onFocus:[Function,Array],onBlur:[Function,Array],onClear:[Function,Array],onChange:[Function,Array]},Z=e({name:`InputNumber`,props:m,slots:Object,setup(e){let{mergedBorderedRef:t,mergedClsPrefixRef:n,mergedRtlRef:r,mergedComponentPropsRef:a}=f(e),o=b(`InputNumber`,`-input-number`,oe,ae,e,n),{localeRef:s}=re(`InputNumber`),u=C(e,{mergedSize:t=>{let{size:n}=e;if(n)return n;let{mergedSize:r}=t||{};return r?.value?r.value:a?.value?.InputNumber?.size||`medium`}}),{mergedSizeRef:d,mergedDisabledRef:S,mergedStatusRef:X}=u,h=w(null),_=w(null),v=w(null),x=w(e.defaultValue),T=k(e,`value`),E=ie(T,x),D=w(``),O=e=>{let t=String(e).split(`.`)[1];return t?t.length:0},A=t=>{let n=[e.min,e.max,e.step,t].map(e=>e===void 0?0:O(e));return Math.max(...n)},j=i(()=>{let{placeholder:t}=e;return t===void 0?s.value.placeholder:t}),M=i(()=>{let t=J(e.step);return t===null||t===0?1:Math.abs(t)}),N=i(()=>{let t=J(e.min);return t===null?null:t}),P=i(()=>{let t=J(e.max);return t===null?null:t}),F=()=>{let{value:t}=E;if(K(t)){let{format:n,precision:r}=e;n?D.value=n(t):t===null||r===void 0||O(t)>r?D.value=q(t,void 0):D.value=q(t,r)}else D.value=String(t)};F();let I=t=>{let{value:n}=E;if(t===n){F();return}let{"onUpdate:value":r,onUpdateValue:i,onChange:a}=e,{nTriggerFormInput:o,nTriggerFormChange:s}=u;a&&p(a,t),i&&p(i,t),r&&p(r,t),x.value=t,o(),s()},L=({offset:t,doUpdateIfValid:n,fixPrecision:r,isInputing:i})=>{var a;let{value:o}=D;if(i&&((a=o).includes(`.`)&&(/^(-)?\d+.*(\.|0)$/.test(a)||/^-?\d*$/.test(a))||a===`-`||a===`-0`))return!1;let s=(e.parse||se)(o);if(s===null)return n&&I(null),null;if(K(s)){let a=O(s),{precision:o}=e;if(o!==void 0&&o<a&&!r)return!1;let c=Number.parseFloat((s+t).toFixed(o??A(s)));if(K(c)){let{value:t}=P,{value:r}=N;if(t!==null&&c>t){if(!n||i)return!1;c=t}if(r!==null&&c<r){if(!n||i)return!1;c=r}return e.validator&&!e.validator(c)?!1:(n&&I(c),c)}}return!1},te=i(()=>L({offset:0,doUpdateIfValid:!1,isInputing:!1,fixPrecision:!1})===!1),R=i(()=>{let{value:t}=E;if(e.validator&&t===null)return!1;let{value:n}=M;return L({offset:-n,doUpdateIfValid:!1,isInputing:!1,fixPrecision:!1})!==!1}),z=i(()=>{let{value:t}=E;if(e.validator&&t===null)return!1;let{value:n}=M;return L({offset:+n,doUpdateIfValid:!1,isInputing:!1,fixPrecision:!1})!==!1});function B(){let{value:t}=z;if(!t){Q();return}let{value:n}=E;if(n===null)e.validator||I(H());else{let{value:e}=M;L({offset:e,doUpdateIfValid:!0,isInputing:!1,fixPrecision:!0})}}function V(){let{value:t}=R;if(!t){m();return}let{value:n}=E;if(n===null)e.validator||I(H());else{let{value:e}=M;L({offset:-e,doUpdateIfValid:!0,isInputing:!1,fixPrecision:!0})}}function H(){if(e.validator)return null;let{value:t}=N,{value:n}=P;return t===null?n===null?0:Math.min(0,n):Math.max(0,t)}let U=null,W=null,G=null;function m(){G&&=(window.clearTimeout(G),null),U&&=(window.clearInterval(U),null)}let Z=null;function Q(){Z&&=(window.clearTimeout(Z),null),W&&=(window.clearInterval(W),null)}let le=()=>{W||B()},ue=()=>{U||V()};y(E,()=>{F()});let de={focus:()=>h.value?.focus(),blur:()=>h.value?.blur(),select:()=>h.value?.select()},$=l(`InputNumber`,r,n);return{...de,rtlEnabled:$,inputInstRef:h,minusButtonInstRef:_,addButtonInstRef:v,mergedClsPrefix:n,mergedBordered:t,uncontrolledValue:x,mergedValue:E,mergedPlaceholder:j,displayedValueInvalid:te,mergedSize:d,mergedDisabled:S,displayedValue:D,addable:z,minusable:R,mergedStatus:X,handleFocus:function(t){let{onFocus:n}=e,{nTriggerFormFocus:r}=u;n&&p(n,t),r()},handleBlur:function(t){if(t.target===h.value?.wrapperElRef)return;let n=L({offset:0,doUpdateIfValid:!0,isInputing:!1,fixPrecision:!0});if(n!==!1){let e=h.value?.inputElRef;e&&(e.value=String(n||``)),E.value===n&&F()}else F();let{onBlur:r}=e,{nTriggerFormBlur:i}=u;r&&p(r,t),i(),ne(()=>{F()})},handleClear:function(t){(function(t){let{onClear:n}=e;n&&p(n,t)})(t),I(null)},handleMouseDown:function(e){v.value?.$el.contains(e.target)&&e.preventDefault(),_.value?.$el.contains(e.target)&&e.preventDefault(),h.value?.activate()},handleAddClick:le,handleMinusClick:ue,handleAddMousedown:function(){Q(),Z=window.setTimeout(()=>{W=window.setInterval(()=>{B()},ce)},Y),g(`mouseup`,document,Q,{once:!0})},handleMinusMousedown:function(){m(),G=window.setTimeout(()=>{U=window.setInterval(()=>{V()},ce)},Y),g(`mouseup`,document,m,{once:!0})},handleKeyDown:function(t){if(t.key===`Enter`){if(t.target===h.value?.wrapperElRef)return;L({offset:0,doUpdateIfValid:!0,isInputing:!1,fixPrecision:!0})!==!1&&h.value?.deactivate()}else if(t.key===`ArrowUp`){if(!z.value||e.keyboard.ArrowUp===!1)return;t.preventDefault(),L({offset:0,doUpdateIfValid:!0,isInputing:!1,fixPrecision:!0})!==!1&&B()}else if(t.key===`ArrowDown`){if(!R.value||e.keyboard.ArrowDown===!1)return;t.preventDefault(),L({offset:0,doUpdateIfValid:!0,isInputing:!1,fixPrecision:!0})!==!1&&V()}},handleUpdateDisplayedValue:function(t){D.value=t,e.updateValueOnInput&&!e.format&&!e.parse&&e.precision===void 0&&L({offset:0,doUpdateIfValid:!0,isInputing:!0,fixPrecision:!1})},mergedTheme:o,inputThemeOverrides:{paddingSmall:`0 8px 0 10px`,paddingMedium:`0 8px 0 12px`,paddingLarge:`0 8px 0 14px`},buttonThemeOverrides:c(()=>{let{self:{iconColorDisabled:e}}=o.value,[t,n,r,i]=ee(e);return{textColorTextDisabled:`rgb(${t}, ${n}, ${r})`,opacityDisabled:`${i}`}})}},render(){let{mergedClsPrefix:e,$slots:t}=this,n=()=>(D(),h(X,{text:!0,disabled:!this.minusable||this.mergedDisabled||this.readonly,focusable:!1,theme:this.mergedTheme.peers.Button,themeOverrides:this.mergedTheme.peerOverrides.Button,builtinThemeOverrides:this.buttonThemeOverrides,onClick:this.handleMinusClick,onMousedown:this.handleMinusMousedown,ref:`minusButtonInstRef`},{icon:()=>x(t[`minus-icon`],()=>[(D(),h(z,{clsPrefix:e},{default:()=>(D(),h(G))},1032,[`clsPrefix`]))])},1032,[`disabled`,`theme`,`themeOverrides`,`builtinThemeOverrides`,`onClick`,`onMousedown`])),r=()=>(D(),h(X,{text:!0,disabled:!this.addable||this.mergedDisabled||this.readonly,focusable:!1,theme:this.mergedTheme.peers.Button,themeOverrides:this.mergedTheme.peerOverrides.Button,builtinThemeOverrides:this.buttonThemeOverrides,onClick:this.handleAddClick,onMousedown:this.handleAddMousedown,ref:`addButtonInstRef`},{icon:()=>x(t[`add-icon`],()=>[(D(),h(z,{clsPrefix:e},{default:()=>(D(),h(W))},1032,[`clsPrefix`]))])},1032,[`disabled`,`theme`,`themeOverrides`,`builtinThemeOverrides`,`onClick`,`onMousedown`]));return D(),o(`div`,{class:V([`${e}-input-number`,this.rtlEnabled&&`${e}-input-number--rtl`])},[(D(),h(U,{ref:`inputInstRef`,autofocus:this.autofocus,status:this.mergedStatus,bordered:this.mergedBordered,loading:this.loading,value:this.displayedValue,onUpdateValue:this.handleUpdateDisplayedValue,theme:this.mergedTheme.peers.Input,themeOverrides:this.mergedTheme.peerOverrides.Input,builtinThemeOverrides:this.inputThemeOverrides,size:this.mergedSize,placeholder:this.mergedPlaceholder,disabled:this.mergedDisabled,readonly:this.readonly,round:this.round,textDecoration:this.displayedValueInvalid?`line-through`:void 0,onFocus:this.handleFocus,onBlur:this.handleBlur,onKeydown:this.handleKeyDown,onMousedown:this.handleMouseDown,onClear:this.handleClear,clearable:this.clearable,inputProps:this.inputProps,internalLoadingBeforeSuffix:!0},{prefix:()=>this.showButton&&this.buttonPlacement===`both`?[n(),s(t.prefix,t=>t?(D(),o(`span`,{key:1,class:V(`${e}-input-number-prefix`)},[H(()=>t)],2)):null)]:t.prefix?.(),suffix:()=>this.showButton?[s(t.suffix,t=>t?(D(),o(`span`,{key:2,class:V(`${e}-input-number-suffix`)},[H(()=>t)],2)):null),this.buttonPlacement===`right`?n():null,r()]:t.suffix?.()},1032,[`autofocus`,`status`,`bordered`,`loading`,`value`,`onUpdateValue`,`theme`,`themeOverrides`,`builtinThemeOverrides`,`size`,`placeholder`,`disabled`,`readonly`,`round`,`textDecoration`,`onFocus`,`onBlur`,`onKeydown`,`onMousedown`,`onClear`,`clearable`,`inputProps`]))],2)}}),Q={name:`Switch`,common:r,self:function(e){let{primaryColor:t,opacityDisabled:n,borderRadius:r,textColor3:i}=e;return{...S,iconColor:i,textColor:`white`,loadingColor:t,opacityDisabled:n,railColor:`rgba(0, 0, 0, .14)`,railColorActive:t,buttonBoxShadow:`0 1px 4px 0 rgba(0, 0, 0, 0.3), inset 0 0 1px 0 rgba(0, 0, 0, 0.05)`,buttonColor:`#FFF`,railBorderRadiusSmall:r,railBorderRadiusMedium:r,railBorderRadiusLarge:r,buttonBorderRadiusSmall:r,buttonBorderRadiusMedium:r,buttonBorderRadiusLarge:r,boxShadowFocus:`0 0 0 2px ${T(t,{alpha:.2})}`}}},le=A(`switch`,`
 height: var(--n-height);
 min-width: var(--n-width);
 vertical-align: middle;
 user-select: none;
 -webkit-user-select: none;
 display: inline-flex;
 outline: none;
 justify-content: center;
 align-items: center;
`,[I(`children-placeholder`,`
 height: var(--n-rail-height);
 display: flex;
 flex-direction: column;
 overflow: hidden;
 pointer-events: none;
 visibility: hidden;
 `),I(`rail-placeholder`,`
 display: flex;
 flex-wrap: none;
 `),I(`button-placeholder`,`
 width: calc(1.75 * var(--n-rail-height));
 height: var(--n-rail-height);
 `),A(`base-loading`,`
 position: absolute;
 top: 50%;
 left: 50%;
 transform: translateX(-50%) translateY(-50%);
 font-size: calc(var(--n-button-width) - 4px);
 color: var(--n-loading-color);
 transition: color .3s var(--n-bezier);
 `,[n({left:`50%`,top:`50%`,originalTransform:`translateX(-50%) translateY(-50%)`})]),I(`checked, unchecked`,`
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
 `),I(`checked`,`
 right: 0;
 padding-right: calc(1.25 * var(--n-rail-height) - var(--n-offset));
 `),I(`unchecked`,`
 left: 0;
 justify-content: flex-end;
 padding-left: calc(1.25 * var(--n-rail-height) - var(--n-offset));
 `),E(`&:focus`,[I(`rail`,`
 box-shadow: var(--n-box-shadow-focus);
 `)]),P(`round`,[I(`rail`,`border-radius: calc(var(--n-rail-height) / 2);`,[I(`button`,`border-radius: calc(var(--n-button-height) / 2);`)])]),M(`disabled`,[M(`icon`,[P(`rubber-band`,[P(`pressed`,[I(`rail`,[I(`button`,`max-width: var(--n-button-width-pressed);`)])]),I(`rail`,[E(`&:active`,[I(`button`,`max-width: var(--n-button-width-pressed);`)])]),P(`active`,[P(`pressed`,[I(`rail`,[I(`button`,`left: calc(100% - var(--n-offset) - var(--n-button-width-pressed));`)])]),I(`rail`,[E(`&:active`,[I(`button`,`left: calc(100% - var(--n-offset) - var(--n-button-width-pressed));`)])])])])])]),P(`active`,[I(`rail`,[I(`button`,`left: calc(100% - var(--n-button-width) - var(--n-offset))`)])]),I(`rail`,`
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
 `,[I(`button-icon`,`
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
 `,[n()]),I(`button`,`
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
 `)]),P(`active`,[I(`rail`,`background-color: var(--n-rail-color-active);`)]),P(`loading`,[I(`rail`,`
 cursor: wait;
 `)]),P(`disabled`,[I(`rail`,`
 cursor: not-allowed;
 opacity: .5;
 `)])]),ue=[`aria-checked`,`tabindex`,`onClick`,`onFocus`,`onBlur`,`onKeyup`,`onKeydown`],de={...b.props,size:String,value:{type:[String,Number,Boolean],default:void 0},loading:Boolean,defaultValue:{type:[String,Number,Boolean],default:!1},disabled:{type:Boolean,default:void 0},round:{type:Boolean,default:!0},"onUpdate:value":[Function,Array],onUpdateValue:[Function,Array],checkedValue:{type:[String,Number,Boolean],default:!0},uncheckedValue:{type:[String,Number,Boolean],default:!1},railStyle:Function,rubberBand:{type:Boolean,default:!0},spinProps:Object,onChange:[Function,Array]},$,et=e({name:`Switch`,props:de,slots:Object,setup(e){$===void 0&&($=typeof CSS<`u`?CSS.supports!==void 0&&CSS.supports(`width`,`max(1px)`):!0);let{mergedClsPrefixRef:t,inlineThemeDisabled:n,mergedComponentPropsRef:r}=f(e),i=b(`Switch`,`-switch`,le,Q,e,t),a=C(e,{mergedSize(t){return e.size===void 0?t?t.mergedSize.value:r?.value?.Switch?.size||`medium`:e.size}}),{mergedSizeRef:o,mergedDisabledRef:s}=a,l=w(e.defaultValue),u=k(e,`value`),d=ie(u,l),S=c(()=>d.value===e.checkedValue),X=w(!1),h=w(!1),g=c(()=>{let{railStyle:t}=e;if(t)return t({focused:h.value,checked:S.value})});function _(t){let{"onUpdate:value":n,onChange:r,onUpdateValue:i}=e,{nTriggerFormInput:o,nTriggerFormChange:s}=a;n&&p(n,t),i&&p(i,t),r&&p(r,t),l.value=t,o(),s()}let y=c(()=>{let{value:e}=o,{self:{opacityDisabled:t,railColor:n,railColorActive:r,buttonBoxShadow:a,buttonColor:s,boxShadowFocus:c,loadingColor:l,textColor:u,iconColor:d,[v(`buttonHeight`,e)]:S,[v(`buttonWidth`,e)]:p,[v(`buttonWidthPressed`,e)]:X,[v(`railHeight`,e)]:h,[v(`railWidth`,e)]:g,[v(`railBorderRadius`,e)]:_,[v(`buttonBorderRadius`,e)]:y},common:{cubicBezierEaseInOut:b}}=i.value,x,f,C;return $?(x=`calc((${h} - ${S}) / 2)`,f=`max(${h}, ${S})`,C=`max(${g}, calc(${g} + ${S} - ${h}))`):(x=N((R(h)-R(S))/2),f=N(Math.max(R(h),R(S))),C=R(h)>R(S)?g:N(R(g)+R(S)-R(h))),{"--n-bezier":b,"--n-button-border-radius":y,"--n-button-box-shadow":a,"--n-button-color":s,"--n-button-width":p,"--n-button-width-pressed":X,"--n-button-height":S,"--n-height":f,"--n-offset":x,"--n-opacity-disabled":t,"--n-rail-border-radius":_,"--n-rail-color":n,"--n-rail-color-active":r,"--n-rail-height":h,"--n-rail-width":g,"--n-width":C,"--n-box-shadow-focus":c,"--n-loading-color":l,"--n-text-color":u,"--n-icon-color":d}}),x=n?L(`switch`,c(()=>o.value[0]),y,e):void 0;return{handleClick:function(){e.loading||s.value||(d.value===e.checkedValue?_(e.uncheckedValue):_(e.checkedValue))},handleBlur:function(){h.value=!1,function(){let{nTriggerFormBlur:e}=a;e()}(),X.value=!1},handleFocus:function(){h.value=!0,function(){let{nTriggerFormFocus:e}=a;e()}()},handleKeyup:function(t){e.loading||s.value||t.key===` `&&(d.value===e.checkedValue?_(e.uncheckedValue):_(e.checkedValue),X.value=!1)},handleKeydown:function(t){e.loading||s.value||t.key===` `&&(t.preventDefault(),X.value=!0)},mergedRailStyle:g,pressed:X,mergedClsPrefix:t,mergedValue:d,checked:S,mergedDisabled:s,cssVars:n?void 0:y,themeClass:x?.themeClass,onRender:x?.onRender}},render(){let{mergedClsPrefix:e,mergedDisabled:t,checked:n,mergedRailStyle:r,onRender:i,$slots:c}=this;i?.();let{checked:l,unchecked:S,icon:p,"checked-icon":X,"unchecked-icon":g}=c,_=!(d(p)&&d(X)&&d(g));return D(),o(`div`,{role:`switch`,"aria-checked":n,class:V([`${e}-switch`,this.themeClass,_&&`${e}-switch--icon`,n&&`${e}-switch--active`,t&&`${e}-switch--disabled`,this.round&&`${e}-switch--round`,this.loading&&`${e}-switch--loading`,this.pressed&&`${e}-switch--pressed`,this.rubberBand&&`${e}-switch--rubber-band`]),tabindex:this.mergedDisabled?void 0:0,style:j(this.cssVars),onClick:this.handleClick,onFocus:this.handleFocus,onBlur:this.handleBlur,onKeyup:this.handleKeyup,onKeydown:this.handleKeydown},[u(`div`,{class:V(`${e}-switch__rail`),"aria-hidden":`true`,style:j(r)},[H(()=>s(l,t=>s(S,n=>t||n?(D(),o(`div`,{key:4,"aria-hidden":!0,class:V(`${e}-switch__children-placeholder`)},[u(`div`,{class:V(`${e}-switch__rail-placeholder`)},[u(`div`,{class:V(`${e}-switch__button-placeholder`)},null,2),H(()=>t)],2),u(`div`,{class:V(`${e}-switch__rail-placeholder`)},[u(`div`,{class:V(`${e}-switch__button-placeholder`)},null,2),H(()=>n)],2)],2)):null))),u(`div`,{class:V(`${e}-switch__button`)},[H(()=>s(p,t=>s(X,n=>s(g,r=>(D(),h(te,null,{default:()=>this.loading?(D(),h(B,a({key:`loading`,clsPrefix:e,strokeWidth:20},this.spinProps),null,16,[`clsPrefix`])):this.checked&&(n||t)?(D(),o(`div`,{class:V(`${e}-switch__button-icon`),key:n?`checked-icon`:`icon`},[H(()=>n||t)],2)):!this.checked&&(r||t)?(D(),o(`div`,{class:V(`${e}-switch__button-icon`),key:r?`unchecked-icon`:`icon`},[H(()=>r||t)],2)):null},1024)))))),H(()=>s(l,t=>t&&(D(),o(`div`,{key:`checked`,class:V(`${e}-switch__checked`)},[H(()=>t)],2)))),H(()=>s(S,t=>t&&(D(),o(`div`,{key:`unchecked`,class:V(`${e}-switch__unchecked`)},[H(()=>t)],2))))],2)],6)],46,ue)}});export{Z as n,W as r,et as t};