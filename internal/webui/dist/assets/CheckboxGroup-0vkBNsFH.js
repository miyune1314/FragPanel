import{Br as e,En as t,Fr as n,Gr as r,Hr as i,Jt as a,Lr as o,Lt as s,Nr as c,Nt as l,Pr as u,Ut as d,Zt as f,_n as p,_r as m,an as h,at as g,ct as _,di as v,dr as y,ei as b,fi as x,fr as S,gi as C,hr as w,kn as T,kr as E,ln as D,mr as O,on as k,ot as A,q as j,ti as M,vn as N,vr as P,xn as F,yr as I}from"./index-B7me23Ah.js";import{t as L}from"./use-merged-state-5qYJPoep.js";var R=y([S(`checkbox`,`
 font-size: var(--n-font-size);
 outline: none;
 cursor: pointer;
 display: inline-flex;
 flex-wrap: nowrap;
 align-items: flex-start;
 word-break: break-word;
 line-height: var(--n-size);
 --n-merged-color-table: var(--n-color-table);
 `,[w(`show-label`,`line-height: var(--n-label-line-height);`),y(`&:hover`,[S(`checkbox-box`,[O(`border`,`border: var(--n-border-checked);`)])]),y(`&:focus:not(:active)`,[S(`checkbox-box`,[O(`border`,`
 border: var(--n-border-focus);
 box-shadow: var(--n-box-shadow-focus);
 `)])]),w(`inside-table`,[S(`checkbox-box`,`
 background-color: var(--n-merged-color-table);
 `)]),w(`checked`,[S(`checkbox-box`,`
 background-color: var(--n-color-checked);
 `,[S(`checkbox-icon`,[y(`.check-icon`,`
 opacity: 1;
 transform: scale(1);
 `)])])]),w(`indeterminate`,[S(`checkbox-box`,[S(`checkbox-icon`,[y(`.check-icon`,`
 opacity: 0;
 transform: scale(.5);
 `),y(`.line-icon`,`
 opacity: 1;
 transform: scale(1);
 `)])])]),w(`checked, indeterminate`,[y(`&:focus:not(:active)`,[S(`checkbox-box`,[O(`border`,`
 border: var(--n-border-checked);
 box-shadow: var(--n-box-shadow-focus);
 `)])]),S(`checkbox-box`,`
 background-color: var(--n-color-checked);
 border-left: 0;
 border-top: 0;
 `,[O(`border`,{border:`var(--n-border-checked)`})])]),w(`disabled`,{cursor:`not-allowed`},[w(`checked`,[S(`checkbox-box`,`
 background-color: var(--n-color-disabled-checked);
 `,[O(`border`,{border:`var(--n-border-disabled-checked)`}),S(`checkbox-icon`,[y(`.check-icon, .line-icon`,{fill:`var(--n-check-mark-color-disabled-checked)`})])])]),S(`checkbox-box`,`
 background-color: var(--n-color-disabled);
 `,[O(`border`,`
 border: var(--n-border-disabled);
 `),S(`checkbox-icon`,[y(`.check-icon, .line-icon`,`
 fill: var(--n-check-mark-color-disabled);
 `)])]),O(`label`,`
 color: var(--n-text-color-disabled);
 `)]),S(`checkbox-box-wrapper`,`
 position: relative;
 width: var(--n-size);
 flex-shrink: 0;
 flex-grow: 0;
 user-select: none;
 -webkit-user-select: none;
 `),S(`checkbox-box`,`
 position: absolute;
 left: 0;
 top: 50%;
 transform: translateY(-50%);
 height: var(--n-size);
 width: var(--n-size);
 display: inline-block;
 box-sizing: border-box;
 border-radius: var(--n-border-radius);
 background-color: var(--n-color);
 transition: background-color 0.3s var(--n-bezier);
 `,[O(`border`,`
 transition:
 border-color .3s var(--n-bezier),
 box-shadow .3s var(--n-bezier);
 border-radius: inherit;
 position: absolute;
 left: 0;
 right: 0;
 top: 0;
 bottom: 0;
 border: var(--n-border);
 `),S(`checkbox-icon`,`
 display: flex;
 align-items: center;
 justify-content: center;
 position: absolute;
 left: 1px;
 right: 1px;
 top: 1px;
 bottom: 1px;
 `,[y(`.check-icon, .line-icon`,`
 width: 100%;
 fill: var(--n-check-mark-color);
 opacity: 0;
 transform: scale(0.5);
 transform-origin: center;
 transition:
 fill 0.3s var(--n-bezier),
 transform 0.3s var(--n-bezier),
 opacity 0.3s var(--n-bezier),
 border-color 0.3s var(--n-bezier);
 `),g({left:`1px`,top:`1px`})])]),O(`label`,`
 color: var(--n-text-color);
 transition: color .3s var(--n-bezier);
 user-select: none;
 -webkit-user-select: none;
 padding: var(--n-label-padding);
 font-weight: var(--n-label-font-weight);
 `,[y(`&:empty`,{display:`none`})])]),P(S(`checkbox`,`
 --n-merged-color-table: var(--n-color-table-modal);
 `)),I(S(`checkbox`,`
 --n-merged-color-table: var(--n-color-table-popover);
 `))]),z=[`id`],B=[`tabindex`,`aria-checked`,`aria-labelledby`,`onKeyup`,`onKeydown`,`onClick`],V={...h.props,size:String,checked:{type:[Boolean,String,Number],default:void 0},defaultChecked:{type:[Boolean,String,Number],default:!1},value:[String,Number],disabled:{type:Boolean,default:void 0},indeterminate:Boolean,label:String,focusable:{type:Boolean,default:!0},checkedValue:{type:[Boolean,String,Number],default:!0},uncheckedValue:{type:[Boolean,String,Number],default:!1},"onUpdate:checked":[Function,Array],onUpdateChecked:[Function,Array],privateInsideTable:Boolean,onChange:[Function,Array]},H=i({name:`Checkbox`,props:V,setup(e){let n=r(U,null),i=v(null),{mergedClsPrefixRef:o,inlineThemeDisabled:s,mergedRtlRef:u,mergedComponentPropsRef:f}=t(e),p=v(e.defaultChecked),g=x(e,`checked`),y=L(g,p),b=a(()=>{if(n){let t=n.valueSetRef.value;return t&&e.value!==void 0?t.has(e.value):!1}return y.value===e.checkedValue}),S=_(e,{mergedSize(t){let{size:r}=e;if(r!==void 0)return r;if(n){let{value:e}=n.mergedSizeRef;if(e!==void 0)return e}if(t){let{mergedSize:e}=t;if(e!==void 0)return e.value}return f?.value?.Checkbox?.size||`medium`},mergedDisabled(t){let{disabled:r}=e;if(r!==void 0)return r;if(n){if(n.disabledRef.value)return!0;let{maxRef:{value:e},checkedCountRef:t}=n;if(e!==void 0&&t.value>=e&&!b.value)return!0;let{minRef:{value:r}}=n;if(r!==void 0&&t.value<=r&&b.value)return!0}return t?t.disabled.value:!1}}),{mergedDisabledRef:C,mergedSizeRef:w}=S,T=h(`Checkbox`,`-checkbox`,R,j,e,o);function E(t){if(n&&e.value!==void 0)n.toggleCheckbox(!b.value,e.value);else{let{onChange:n,"onUpdate:checked":r,onUpdateChecked:i}=e,{nTriggerFormInput:a,nTriggerFormChange:o}=S,s=b.value?e.uncheckedValue:e.checkedValue;r&&d(r,s,t),i&&d(i,s,t),n&&d(n,s,t),a(),o(),p.value=s}}let O={focus:()=>{i.value?.focus()},blur:()=>{i.value?.blur()}},A=l(`Checkbox`,u,o),M=c(()=>{let{value:e}=w,{common:{cubicBezierEaseInOut:t},self:{borderRadius:n,color:r,colorChecked:i,colorDisabled:a,colorTableHeader:o,colorTableHeaderModal:s,colorTableHeaderPopover:c,checkMarkColor:l,checkMarkColorDisabled:u,border:d,borderFocus:f,borderDisabled:p,borderChecked:h,boxShadowFocus:g,textColor:_,textColorDisabled:v,checkMarkColorDisabledChecked:y,colorDisabledChecked:b,borderDisabledChecked:x,labelPadding:S,labelLineHeight:C,labelFontWeight:E,[m(`fontSize`,e)]:D,[m(`size`,e)]:O}}=T.value;return{"--n-label-line-height":C,"--n-label-font-weight":E,"--n-size":O,"--n-bezier":t,"--n-border-radius":n,"--n-border":d,"--n-border-checked":h,"--n-border-focus":f,"--n-border-disabled":p,"--n-border-disabled-checked":x,"--n-box-shadow-focus":g,"--n-color":r,"--n-color-checked":i,"--n-color-table":o,"--n-color-table-modal":s,"--n-color-table-popover":c,"--n-color-disabled":a,"--n-color-disabled-checked":b,"--n-text-color":_,"--n-text-color-disabled":v,"--n-check-mark-color":l,"--n-check-mark-color-disabled":u,"--n-check-mark-color-disabled-checked":y,"--n-font-size":D,"--n-label-padding":S}}),N=s?k(`checkbox`,c(()=>w.value[0]),M,e):void 0;return Object.assign(S,O,{rtlEnabled:A,selfRef:i,mergedClsPrefix:o,mergedDisabled:C,renderedChecked:b,mergedTheme:T,labelId:D(),handleClick:function(e){C.value||E(e)},handleKeyUp:function(e){if(!C.value)switch(e.key){case` `:case`Enter`:E(e)}},handleKeyDown:function(e){e.key===` `&&e.preventDefault()},cssVars:s?void 0:M,themeClass:N?.themeClass,onRender:N?.onRender})},render(){let{$slots:t,renderedChecked:n,mergedDisabled:r,indeterminate:i,privateInsideTable:a,cssVars:c,labelId:l,label:d,mergedClsPrefix:m,focusable:h,handleKeyUp:g,handleKeyDown:_,handleClick:v}=this;this.onRender?.();let y=s(t.default,e=>d||e?(b(),o(`span`,{key:1,class:N(`${m}-checkbox__label`),id:l},[F(()=>d||e)],10,z)):null);return(()=>{let t=p(`70be6e74cd27cb50`);return b(),o(`div`,{ref:`selfRef`,class:N([`${m}-checkbox`,this.themeClass,this.rtlEnabled&&`${m}-checkbox--rtl`,n&&`${m}-checkbox--checked`,r&&`${m}-checkbox--disabled`,i&&`${m}-checkbox--indeterminate`,a&&`${m}-checkbox--inside-table`,y&&`${m}-checkbox--show-label`]),tabindex:r||!h?void 0:0,role:`checkbox`,"aria-checked":i?`mixed`:n,"aria-labelledby":l,style:C(c),onKeyup:g,onKeydown:_,onClick:v,onMousedown:t[0]||=()=>{f(`selectstart`,window,e=>{e.preventDefault()},{once:!0})}},[u(`div`,{class:N(`${m}-checkbox-box-wrapper`)},[t[1]||=F(`\xA0`,-1),u(`div`,{class:N(`${m}-checkbox-box`)},[e(A,null,{default:()=>this.indeterminate?(b(),o(`div`,{key:`indeterminate`,class:N(`${m}-checkbox-icon`)},[F(()=>(()=>{let e=p(`c6eed899356c8404`);return e[0]||=u(`svg`,{viewBox:`0 0 100 100`,class:`line-icon`},[u(`path`,{d:`M80.2,55.5H21.4c-2.8,0-5.1-2.5-5.1-5.5l0,0c0-3,2.3-5.5,5.1-5.5h58.7c2.8,0,5.1,2.5,5.1,5.5l0,0C85.2,53.1,82.9,55.5,80.2,55.5z`})],-1)})())],2)):(b(),o(`div`,{key:`check`,class:N(`${m}-checkbox-icon`)},[F(()=>(()=>{let e=p(`75be776d8875fa17`);return e[0]||=u(`svg`,{viewBox:`0 0 64 64`,class:`check-icon`},[u(`path`,{d:`M50.42,16.76L22.34,39.45l-8.1-11.46c-1.12-1.58-3.3-1.96-4.88-0.84c-1.58,1.12-1.95,3.3-0.84,4.88l10.26,14.51  c0.56,0.79,1.42,1.31,2.38,1.45c0.16,0.02,0.32,0.03,0.48,0.03c0.8,0,1.57-0.27,2.2-0.78l30.99-25.03c1.5-1.21,1.74-3.42,0.52-4.92  C54.13,15.78,51.93,15.55,50.42,16.76z`})],-1)})())],2))},1024),u(`div`,{class:N(`${m}-checkbox-box__border`)},null,2)],2)],2),F(()=>y)],46,B)})()}}),U=T(`n-checkbox-group`),W=i({name:`CheckboxGroup`,props:{min:Number,max:Number,size:String,options:Array,labelField:{type:String,default:`label`},valueField:{type:String,default:`value`},value:Array,defaultValue:{type:Array,default:null},disabled:{type:Boolean,default:void 0},"onUpdate:value":[Function,Array],onUpdateValue:[Function,Array],onChange:[Function,Array]},setup(e){let{mergedClsPrefixRef:n}=t(e),r=_(e),{mergedSizeRef:i,mergedDisabledRef:a}=r,o=v(e.defaultValue),s=c(()=>e.value),l=L(s,o),u=c(()=>l.value?.length||0),f=c(()=>Array.isArray(l.value)?new Set(l.value):new Set);return M(U,{checkedCountRef:u,maxRef:x(e,`max`),minRef:x(e,`min`),valueSetRef:f,disabledRef:a,mergedSizeRef:i,toggleCheckbox:function(t,n){let{nTriggerFormInput:i,nTriggerFormChange:a}=r,{onChange:s,"onUpdate:value":c,onUpdateValue:u}=e;if(Array.isArray(l.value)){let e=Array.from(l.value),r=e.findIndex(e=>e===n);t?~r||(e.push(n),u&&d(u,e,{actionType:`check`,value:n}),c&&d(c,e,{actionType:`check`,value:n}),i(),a(),o.value=e,s&&d(s,e)):~r&&(e.splice(r,1),u&&d(u,e,{actionType:`uncheck`,value:n}),c&&d(c,e,{actionType:`uncheck`,value:n}),s&&d(s,e),o.value=e,i(),a())}else t?(u&&d(u,[n],{actionType:`check`,value:n}),c&&d(c,[n],{actionType:`check`,value:n}),s&&d(s,[n]),o.value=[n]):(u&&d(u,[],{actionType:`uncheck`,value:n}),c&&d(c,[],{actionType:`uncheck`,value:n}),s&&d(s,[]),o.value=[]),i(),a()}}),{mergedClsPrefix:n}},render(){let{options:e,labelField:t,valueField:r}=this.$props;return b(),o(`div`,{class:N(`${this.mergedClsPrefix}-checkbox-group`),role:`group`},[e?(b(),o(E,{key:0},[F(()=>e.map(e=>{let i=e[r];return b(),n(H,{key:i,value:i,disabled:e.disabled,label:e[t]},null,8,[`value`,`disabled`,`label`])}))],64)):(b(),o(E,{key:1},[F(()=>this.$slots.default?.())],64))],2)}});export{H as n,W as t};