import{$r as e,Br as t,Dn as n,Dr as r,Fr as i,Ft as a,G as o,Kt as s,Mr as c,Nr as l,Qr as u,Rr as d,Ur as f,Vt as p,Yt as m,_r as h,fr as g,gn as _,gr as v,hn as y,hr as b,in as x,it as S,jr as C,jt as w,li as T,lr as E,mi as D,ot as O,pr as k,rn as A,rt as j,sn as M,ui as N,ur as P,wn as F,yn as I}from"./index-P2TH1F0-.js";import{t as L}from"./use-merged-state-CKIcxyin.js";var R=E([P(`checkbox`,`
 font-size: var(--n-font-size);
 outline: none;
 cursor: pointer;
 display: inline-flex;
 flex-wrap: nowrap;
 align-items: flex-start;
 word-break: break-word;
 line-height: var(--n-size);
 --n-merged-color-table: var(--n-color-table);
 `,[k(`show-label`,`line-height: var(--n-label-line-height);`),E(`&:hover`,[P(`checkbox-box`,[g(`border`,`border: var(--n-border-checked);`)])]),E(`&:focus:not(:active)`,[P(`checkbox-box`,[g(`border`,`
 border: var(--n-border-focus);
 box-shadow: var(--n-box-shadow-focus);
 `)])]),k(`inside-table`,[P(`checkbox-box`,`
 background-color: var(--n-merged-color-table);
 `)]),k(`checked`,[P(`checkbox-box`,`
 background-color: var(--n-color-checked);
 `,[P(`checkbox-icon`,[E(`.check-icon`,`
 opacity: 1;
 transform: scale(1);
 `)])])]),k(`indeterminate`,[P(`checkbox-box`,[P(`checkbox-icon`,[E(`.check-icon`,`
 opacity: 0;
 transform: scale(.5);
 `),E(`.line-icon`,`
 opacity: 1;
 transform: scale(1);
 `)])])]),k(`checked, indeterminate`,[E(`&:focus:not(:active)`,[P(`checkbox-box`,[g(`border`,`
 border: var(--n-border-checked);
 box-shadow: var(--n-box-shadow-focus);
 `)])]),P(`checkbox-box`,`
 background-color: var(--n-color-checked);
 border-left: 0;
 border-top: 0;
 `,[g(`border`,{border:`var(--n-border-checked)`})])]),k(`disabled`,{cursor:`not-allowed`},[k(`checked`,[P(`checkbox-box`,`
 background-color: var(--n-color-disabled-checked);
 `,[g(`border`,{border:`var(--n-border-disabled-checked)`}),P(`checkbox-icon`,[E(`.check-icon, .line-icon`,{fill:`var(--n-check-mark-color-disabled-checked)`})])])]),P(`checkbox-box`,`
 background-color: var(--n-color-disabled);
 `,[g(`border`,`
 border: var(--n-border-disabled);
 `),P(`checkbox-icon`,[E(`.check-icon, .line-icon`,`
 fill: var(--n-check-mark-color-disabled);
 `)])]),g(`label`,`
 color: var(--n-text-color-disabled);
 `)]),P(`checkbox-box-wrapper`,`
 position: relative;
 width: var(--n-size);
 flex-shrink: 0;
 flex-grow: 0;
 user-select: none;
 -webkit-user-select: none;
 `),P(`checkbox-box`,`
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
 `,[g(`border`,`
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
 `),P(`checkbox-icon`,`
 display: flex;
 align-items: center;
 justify-content: center;
 position: absolute;
 left: 1px;
 right: 1px;
 top: 1px;
 bottom: 1px;
 `,[E(`.check-icon, .line-icon`,`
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
 `),j({left:`1px`,top:`1px`})])]),g(`label`,`
 color: var(--n-text-color);
 transition: color .3s var(--n-bezier);
 user-select: none;
 -webkit-user-select: none;
 padding: var(--n-label-padding);
 font-weight: var(--n-label-font-weight);
 `,[E(`&:empty`,{display:`none`})])]),v(P(`checkbox`,`
 --n-merged-color-table: var(--n-color-table-modal);
 `)),h(P(`checkbox`,`
 --n-merged-color-table: var(--n-color-table-popover);
 `))]),z=[`id`],B=[`tabindex`,`aria-checked`,`aria-labelledby`,`onKeyup`,`onKeydown`,`onClick`],V={...A.props,size:String,checked:{type:[Boolean,String,Number],default:void 0},defaultChecked:{type:[Boolean,String,Number],default:!1},value:[String,Number],disabled:{type:Boolean,default:void 0},indeterminate:Boolean,label:String,focusable:{type:Boolean,default:!0},checkedValue:{type:[Boolean,String,Number],default:!0},uncheckedValue:{type:[Boolean,String,Number],default:!1},"onUpdate:checked":[Function,Array],onUpdateChecked:[Function,Array],privateInsideTable:Boolean,onChange:[Function,Array]},H=t({name:`Checkbox`,props:V,setup(e){let t=f(U,null),n=T(null),{mergedClsPrefixRef:r,inlineThemeDisabled:i,mergedRtlRef:a,mergedComponentPropsRef:c}=F(e),l=T(e.defaultChecked),u=N(e,`checked`),d=L(u,l),m=s(()=>{if(t){let n=t.valueSetRef.value;return n&&e.value!==void 0?n.has(e.value):!1}return d.value===e.checkedValue}),h=O(e,{mergedSize(n){let{size:r}=e;if(r!==void 0)return r;if(t){let{value:e}=t.mergedSizeRef;if(e!==void 0)return e}if(n){let{mergedSize:e}=n;if(e!==void 0)return e.value}return c?.value?.Checkbox?.size||`medium`},mergedDisabled(n){let{disabled:r}=e;if(r!==void 0)return r;if(t){if(t.disabledRef.value)return!0;let{maxRef:{value:e},checkedCountRef:n}=t;if(e!==void 0&&n.value>=e&&!m.value)return!0;let{minRef:{value:r}}=t;if(r!==void 0&&n.value<=r&&m.value)return!0}return n?n.disabled.value:!1}}),{mergedDisabledRef:g,mergedSizeRef:_}=h,v=A(`Checkbox`,`-checkbox`,R,o,e,r);function y(n){if(t&&e.value!==void 0)t.toggleCheckbox(!m.value,e.value);else{let{onChange:t,"onUpdate:checked":r,onUpdateChecked:i}=e,{nTriggerFormInput:a,nTriggerFormChange:o}=h,s=m.value?e.uncheckedValue:e.checkedValue;r&&p(r,s,n),i&&p(i,s,n),t&&p(t,s,n),a(),o(),l.value=s}}let S={focus:()=>{n.value?.focus()},blur:()=>{n.value?.blur()}},E=w(`Checkbox`,a,r),D=C(()=>{let{value:e}=_,{common:{cubicBezierEaseInOut:t},self:{borderRadius:n,color:r,colorChecked:i,colorDisabled:a,colorTableHeader:o,colorTableHeaderModal:s,colorTableHeaderPopover:c,checkMarkColor:l,checkMarkColorDisabled:u,border:d,borderFocus:f,borderDisabled:p,borderChecked:m,boxShadowFocus:h,textColor:g,textColorDisabled:y,checkMarkColorDisabledChecked:x,colorDisabledChecked:S,borderDisabledChecked:C,labelPadding:w,labelLineHeight:T,labelFontWeight:E,[b(`fontSize`,e)]:D,[b(`size`,e)]:O}}=v.value;return{"--n-label-line-height":T,"--n-label-font-weight":E,"--n-size":O,"--n-bezier":t,"--n-border-radius":n,"--n-border":d,"--n-border-checked":m,"--n-border-focus":f,"--n-border-disabled":p,"--n-border-disabled-checked":C,"--n-box-shadow-focus":h,"--n-color":r,"--n-color-checked":i,"--n-color-table":o,"--n-color-table-modal":s,"--n-color-table-popover":c,"--n-color-disabled":a,"--n-color-disabled-checked":S,"--n-text-color":g,"--n-text-color-disabled":y,"--n-check-mark-color":l,"--n-check-mark-color-disabled":u,"--n-check-mark-color-disabled-checked":x,"--n-font-size":D,"--n-label-padding":w}}),k=i?x(`checkbox`,C(()=>_.value[0]),D,e):void 0;return Object.assign(h,S,{rtlEnabled:E,selfRef:n,mergedClsPrefix:r,mergedDisabled:g,renderedChecked:m,mergedTheme:v,labelId:M(),handleClick:function(e){g.value||y(e)},handleKeyUp:function(e){if(!g.value)switch(e.key){case` `:case`Enter`:y(e)}},handleKeyDown:function(e){e.key===` `&&e.preventDefault()},cssVars:i?void 0:D,themeClass:k?.themeClass,onRender:k?.onRender})},render(){let{$slots:e,renderedChecked:t,mergedDisabled:n,indeterminate:r,privateInsideTable:o,cssVars:s,labelId:l,label:f,mergedClsPrefix:p,focusable:h,handleKeyUp:g,handleKeyDown:v,handleClick:b}=this;this.onRender?.();let x=a(e.default,e=>f||e?(u(),i(`span`,{key:1,class:_(`${p}-checkbox__label`),id:l},[I(()=>f||e)],10,z)):null);return(()=>{let e=y(`70be6e74cd27cb50`);return u(),i(`div`,{ref:`selfRef`,class:_([`${p}-checkbox`,this.themeClass,this.rtlEnabled&&`${p}-checkbox--rtl`,t&&`${p}-checkbox--checked`,n&&`${p}-checkbox--disabled`,r&&`${p}-checkbox--indeterminate`,o&&`${p}-checkbox--inside-table`,x&&`${p}-checkbox--show-label`]),tabindex:n||!h?void 0:0,role:`checkbox`,"aria-checked":r?`mixed`:t,"aria-labelledby":l,style:D(s),onKeyup:g,onKeydown:v,onClick:b,onMousedown:e[0]||=()=>{m(`selectstart`,window,e=>{e.preventDefault()},{once:!0})}},[c(`div`,{class:_(`${p}-checkbox-box-wrapper`)},[e[1]||=I(`\xA0`,-1),c(`div`,{class:_(`${p}-checkbox-box`)},[d(S,null,{default:()=>this.indeterminate?(u(),i(`div`,{key:`indeterminate`,class:_(`${p}-checkbox-icon`)},[I(()=>(()=>{let e=y(`c6eed899356c8404`);return e[0]||=c(`svg`,{viewBox:`0 0 100 100`,class:`line-icon`},[c(`path`,{d:`M80.2,55.5H21.4c-2.8,0-5.1-2.5-5.1-5.5l0,0c0-3,2.3-5.5,5.1-5.5h58.7c2.8,0,5.1,2.5,5.1,5.5l0,0C85.2,53.1,82.9,55.5,80.2,55.5z`})],-1)})())],2)):(u(),i(`div`,{key:`check`,class:_(`${p}-checkbox-icon`)},[I(()=>(()=>{let e=y(`75be776d8875fa17`);return e[0]||=c(`svg`,{viewBox:`0 0 64 64`,class:`check-icon`},[c(`path`,{d:`M50.42,16.76L22.34,39.45l-8.1-11.46c-1.12-1.58-3.3-1.96-4.88-0.84c-1.58,1.12-1.95,3.3-0.84,4.88l10.26,14.51  c0.56,0.79,1.42,1.31,2.38,1.45c0.16,0.02,0.32,0.03,0.48,0.03c0.8,0,1.57-0.27,2.2-0.78l30.99-25.03c1.5-1.21,1.74-3.42,0.52-4.92  C54.13,15.78,51.93,15.55,50.42,16.76z`})],-1)})())],2))},1024),c(`div`,{class:_(`${p}-checkbox-box__border`)},null,2)],2)],2),I(()=>x)],46,B)})()}}),U=n(`n-checkbox-group`),W=t({name:`CheckboxGroup`,props:{min:Number,max:Number,size:String,options:Array,labelField:{type:String,default:`label`},valueField:{type:String,default:`value`},value:Array,defaultValue:{type:Array,default:null},disabled:{type:Boolean,default:void 0},"onUpdate:value":[Function,Array],onUpdateValue:[Function,Array],onChange:[Function,Array]},setup(t){let{mergedClsPrefixRef:n}=F(t),r=O(t),{mergedSizeRef:i,mergedDisabledRef:a}=r,o=T(t.defaultValue),s=C(()=>t.value),c=L(s,o),l=C(()=>c.value?.length||0),u=C(()=>Array.isArray(c.value)?new Set(c.value):new Set);return e(U,{checkedCountRef:l,maxRef:N(t,`max`),minRef:N(t,`min`),valueSetRef:u,disabledRef:a,mergedSizeRef:i,toggleCheckbox:function(e,n){let{nTriggerFormInput:i,nTriggerFormChange:a}=r,{onChange:s,"onUpdate:value":l,onUpdateValue:u}=t;if(Array.isArray(c.value)){let t=Array.from(c.value),r=t.findIndex(e=>e===n);e?~r||(t.push(n),u&&p(u,t,{actionType:`check`,value:n}),l&&p(l,t,{actionType:`check`,value:n}),i(),a(),o.value=t,s&&p(s,t)):~r&&(t.splice(r,1),u&&p(u,t,{actionType:`uncheck`,value:n}),l&&p(l,t,{actionType:`uncheck`,value:n}),s&&p(s,t),o.value=t,i(),a())}else e?(u&&p(u,[n],{actionType:`check`,value:n}),l&&p(l,[n],{actionType:`check`,value:n}),s&&p(s,[n]),o.value=[n]):(u&&p(u,[],{actionType:`uncheck`,value:n}),l&&p(l,[],{actionType:`uncheck`,value:n}),s&&p(s,[]),o.value=[]),i(),a()}}),{mergedClsPrefix:n}},render(){let{options:e,labelField:t,valueField:n}=this.$props;return u(),i(`div`,{class:_(`${this.mergedClsPrefix}-checkbox-group`),role:`group`},[e?(u(),i(r,{key:0},[I(()=>e.map(e=>{let r=e[n];return u(),l(H,{key:r,value:r,disabled:e.disabled,label:e[t]},null,8,[`value`,`disabled`,`label`])}))],64)):(u(),i(r,{key:1},[I(()=>this.$slots.default?.())],64))],2)}});export{H as n,W as t};