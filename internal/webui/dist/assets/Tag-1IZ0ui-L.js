import{En as e,Fr as t,Hr as n,Lr as r,Lt as i,Nr as a,Nt as o,Pr as s,Ut as c,_r as l,an as u,bt as d,cn as f,di as p,dn as m,dr as h,ei as g,fi as _,fr as v,gi as y,gr as b,gt as x,hr as S,kn as C,mn as w,mr as T,on as E,ti as D,vn as O,xn as k,yt as A}from"./index-CjQMLBkz.js";var j={name:`Tag`,common:f,self:function(e){let{textColor2:t,primaryColorHover:n,primaryColorPressed:r,primaryColor:i,infoColor:a,successColor:o,warningColor:s,errorColor:c,baseColor:l,borderColor:u,opacityDisabled:f,tagColor:p,closeIconColor:h,closeIconColorHover:g,closeIconColorPressed:_,borderRadiusSmall:v,fontSizeMini:y,fontSizeTiny:b,fontSizeSmall:x,fontSizeMedium:S,heightMini:C,heightTiny:w,heightSmall:T,heightMedium:E,closeColorHover:D,closeColorPressed:O,buttonColor2Hover:k,buttonColor2Pressed:A,fontWeightStrong:j}=e;return{...d,closeBorderRadius:v,heightTiny:C,heightSmall:w,heightMedium:T,heightLarge:E,borderRadius:v,opacityDisabled:f,fontSizeTiny:y,fontSizeSmall:b,fontSizeMedium:x,fontSizeLarge:S,fontWeightStrong:j,textColorCheckable:t,textColorHoverCheckable:t,textColorPressedCheckable:t,textColorChecked:l,colorCheckable:`#0000`,colorHoverCheckable:k,colorPressedCheckable:A,colorChecked:i,colorCheckedHover:n,colorCheckedPressed:r,border:`1px solid ${u}`,textColor:t,color:p,colorBordered:`rgb(250, 250, 252)`,closeIconColor:h,closeIconColorHover:g,closeIconColorPressed:_,closeColorHover:D,closeColorPressed:O,borderPrimary:`1px solid ${m(i,{alpha:.3})}`,textColorPrimary:i,colorPrimary:m(i,{alpha:.12}),colorBorderedPrimary:m(i,{alpha:.1}),closeIconColorPrimary:i,closeIconColorHoverPrimary:i,closeIconColorPressedPrimary:i,closeColorHoverPrimary:m(i,{alpha:.12}),closeColorPressedPrimary:m(i,{alpha:.18}),borderInfo:`1px solid ${m(a,{alpha:.3})}`,textColorInfo:a,colorInfo:m(a,{alpha:.12}),colorBorderedInfo:m(a,{alpha:.1}),closeIconColorInfo:a,closeIconColorHoverInfo:a,closeIconColorPressedInfo:a,closeColorHoverInfo:m(a,{alpha:.12}),closeColorPressedInfo:m(a,{alpha:.18}),borderSuccess:`1px solid ${m(o,{alpha:.3})}`,textColorSuccess:o,colorSuccess:m(o,{alpha:.12}),colorBorderedSuccess:m(o,{alpha:.1}),closeIconColorSuccess:o,closeIconColorHoverSuccess:o,closeIconColorPressedSuccess:o,closeColorHoverSuccess:m(o,{alpha:.12}),closeColorPressedSuccess:m(o,{alpha:.18}),borderWarning:`1px solid ${m(s,{alpha:.35})}`,textColorWarning:s,colorWarning:m(s,{alpha:.15}),colorBorderedWarning:m(s,{alpha:.12}),closeIconColorWarning:s,closeIconColorHoverWarning:s,closeIconColorPressedWarning:s,closeColorHoverWarning:m(s,{alpha:.12}),closeColorPressedWarning:m(s,{alpha:.18}),borderError:`1px solid ${m(c,{alpha:.23})}`,textColorError:c,colorError:m(c,{alpha:.1}),colorBorderedError:m(c,{alpha:.08}),closeIconColorError:c,closeIconColorHoverError:c,closeIconColorPressedError:c,closeColorHoverError:m(c,{alpha:.12}),closeColorPressedError:m(c,{alpha:.18})}}},M={color:Object,type:{type:String,default:`default`},round:Boolean,size:String,closable:Boolean,disabled:{type:Boolean,default:void 0}},N=v(`tag`,`
 --n-close-margin: var(--n-close-margin-top) var(--n-close-margin-right) var(--n-close-margin-bottom) var(--n-close-margin-left);
 white-space: nowrap;
 position: relative;
 box-sizing: border-box;
 cursor: default;
 display: inline-flex;
 align-items: center;
 flex-wrap: nowrap;
 padding: var(--n-padding);
 border-radius: var(--n-border-radius);
 color: var(--n-text-color);
 background-color: var(--n-color);
 transition: 
 border-color .3s var(--n-bezier),
 background-color .3s var(--n-bezier),
 color .3s var(--n-bezier),
 box-shadow .3s var(--n-bezier),
 opacity .3s var(--n-bezier);
 line-height: 1;
 height: var(--n-height);
 font-size: var(--n-font-size);
`,[S(`strong`,`
 font-weight: var(--n-font-weight-strong);
 `),T(`border`,`
 pointer-events: none;
 position: absolute;
 left: 0;
 right: 0;
 top: 0;
 bottom: 0;
 border-radius: inherit;
 border: var(--n-border);
 transition: border-color .3s var(--n-bezier);
 `),T(`icon`,`
 display: flex;
 margin: 0 4px 0 0;
 color: var(--n-text-color);
 transition: color .3s var(--n-bezier);
 font-size: var(--n-avatar-size-override);
 `),T(`avatar`,`
 display: flex;
 margin: 0 6px 0 0;
 `),T(`close`,`
 margin: var(--n-close-margin);
 transition:
 background-color .3s var(--n-bezier),
 color .3s var(--n-bezier);
 `),S(`round`,`
 padding: 0 calc(var(--n-height) / 3);
 border-radius: calc(var(--n-height) / 2);
 `,[T(`icon`,`
 margin: 0 4px 0 calc((var(--n-height) - 8px) / -2);
 `),T(`avatar`,`
 margin: 0 6px 0 calc((var(--n-height) - 8px) / -2);
 `),S(`closable`,`
 padding: 0 calc(var(--n-height) / 4) 0 calc(var(--n-height) / 3);
 `)]),S(`icon, avatar`,[S(`round`,`
 padding: 0 calc(var(--n-height) / 3) 0 calc(var(--n-height) / 2);
 `)]),S(`disabled`,`
 cursor: not-allowed !important;
 opacity: var(--n-opacity-disabled);
 `),S(`checkable`,`
 cursor: pointer;
 box-shadow: none;
 color: var(--n-text-color-checkable);
 background-color: var(--n-color-checkable);
 `,[b(`disabled`,[h(`&:hover`,`background-color: var(--n-color-hover-checkable);`,[b(`checked`,`color: var(--n-text-color-hover-checkable);`)]),h(`&:active`,`background-color: var(--n-color-pressed-checkable);`,[b(`checked`,`color: var(--n-text-color-pressed-checkable);`)])]),S(`checked`,`
 color: var(--n-text-color-checked);
 background-color: var(--n-color-checked);
 `,[b(`disabled`,[h(`&:hover`,`background-color: var(--n-color-checked-hover);`),h(`&:active`,`background-color: var(--n-color-checked-pressed);`)])])])]),P=[`onClick`,`onMouseenter`,`onMouseleave`],F={...u.props,...M,bordered:{type:Boolean,default:void 0},checked:Boolean,checkable:Boolean,strong:Boolean,triggerClickOnClose:Boolean,onClose:[Array,Function],onMouseenter:Function,onMouseleave:Function,"onUpdate:checked":Function,onUpdateChecked:Function,internalCloseFocusable:{type:Boolean,default:!0},internalCloseIsButtonTag:{type:Boolean,default:!0},onCheckedChange:Function},I=C(`n-tag`),L=n({name:`Tag`,props:F,slots:Object,setup(t){let n=p(null),{mergedBorderedRef:r,mergedClsPrefixRef:i,inlineThemeDisabled:s,mergedRtlRef:d,mergedComponentPropsRef:f}=e(t),m=a(()=>t.size||f?.value?.Tag?.size||`medium`),h=u(`Tag`,`-tag`,N,j,t,i);D(I,{roundRef:_(t,`round`)});let g={setTextContent(e){let{value:t}=n;t&&(t.textContent=e)}},v=o(`Tag`,d,i),y=a(()=>{let{type:e,color:{color:n,textColor:i}={}}=t,a=m.value,{common:{cubicBezierEaseInOut:o},self:{padding:s,closeMargin:c,borderRadius:u,opacityDisabled:d,textColorCheckable:f,textColorHoverCheckable:p,textColorPressedCheckable:g,textColorChecked:_,colorCheckable:v,colorHoverCheckable:y,colorPressedCheckable:b,colorChecked:x,colorCheckedHover:S,colorCheckedPressed:C,closeBorderRadius:T,fontWeightStrong:E,[l(`colorBordered`,e)]:D,[l(`closeSize`,a)]:O,[l(`closeIconSize`,a)]:k,[l(`fontSize`,a)]:A,[l(`height`,a)]:j,[l(`color`,e)]:M,[l(`textColor`,e)]:N,[l(`border`,e)]:P,[l(`closeIconColor`,e)]:F,[l(`closeIconColorHover`,e)]:I,[l(`closeIconColorPressed`,e)]:L,[l(`closeColorHover`,e)]:R,[l(`closeColorPressed`,e)]:z}}=h.value,B=w(c);return{"--n-font-weight-strong":E,"--n-avatar-size-override":`calc(${j} - 8px)`,"--n-bezier":o,"--n-border-radius":u,"--n-border":P,"--n-close-icon-size":k,"--n-close-color-pressed":z,"--n-close-color-hover":R,"--n-close-border-radius":T,"--n-close-icon-color":F,"--n-close-icon-color-hover":I,"--n-close-icon-color-pressed":L,"--n-close-icon-color-disabled":F,"--n-close-margin-top":B.top,"--n-close-margin-right":B.right,"--n-close-margin-bottom":B.bottom,"--n-close-margin-left":B.left,"--n-close-size":O,"--n-color":n||(r.value?D:M),"--n-color-checkable":v,"--n-color-checked":x,"--n-color-checked-hover":S,"--n-color-checked-pressed":C,"--n-color-hover-checkable":y,"--n-color-pressed-checkable":b,"--n-font-size":A,"--n-height":j,"--n-opacity-disabled":d,"--n-padding":s,"--n-text-color":i||N,"--n-text-color-checkable":f,"--n-text-color-checked":_,"--n-text-color-hover-checkable":p,"--n-text-color-pressed-checkable":g}}),b=s?E(`tag`,a(()=>{let e=``,{type:n,color:{color:i,textColor:a}={}}=t;return e+=n[0],e+=m.value[0],i&&(e+=`a${A(i)}`),a&&(e+=`b${A(a)}`),r.value&&(e+=`c`),e}),y,t):void 0;return{...g,rtlEnabled:v,mergedClsPrefix:i,contentRef:n,mergedBordered:r,handleClick:function(){if(!t.disabled&&t.checkable){let{checked:e,onCheckedChange:n,onUpdateChecked:r,"onUpdate:checked":i}=t;r&&r(!e),i&&i(!e),n&&n(!e)}},handleCloseClick:function(e){if(t.triggerClickOnClose||e.stopPropagation(),!t.disabled){let{onClose:n}=t;n&&c(n,e)}},cssVars:s?void 0:y,themeClass:b?.themeClass,onRender:b?.onRender}},render(){let{mergedClsPrefix:e,rtlEnabled:n,closable:a,color:{borderColor:o}={},round:c,onRender:l,$slots:u}=this;l?.();let d=i(u.avatar,t=>t&&(g(),r(`div`,{class:O(`${e}-tag__avatar`)},[k(()=>t)],2))),f=i(u.icon,t=>t&&(g(),r(`div`,{class:O(`${e}-tag__icon`)},[k(()=>t)],2)));return g(),r(`div`,{class:O([`${e}-tag`,this.themeClass,{[`${e}-tag--rtl`]:n,[`${e}-tag--strong`]:this.strong,[`${e}-tag--disabled`]:this.disabled,[`${e}-tag--checkable`]:this.checkable,[`${e}-tag--checked`]:this.checkable&&this.checked,[`${e}-tag--round`]:c,[`${e}-tag--avatar`]:d,[`${e}-tag--icon`]:f,[`${e}-tag--closable`]:a}]),style:y(this.cssVars),onClick:this.handleClick,onMouseenter:this.onMouseenter,onMouseleave:this.onMouseleave},[k(()=>f||d),s(`span`,{class:O(`${e}-tag__content`),ref:`contentRef`},[k(()=>this.$slots.default?.())],2),!this.checkable&&a?(g(),t(x,{key:0,clsPrefix:e,class:O(`${e}-tag__close`),disabled:this.disabled,onClick:this.handleCloseClick,focusable:this.internalCloseFocusable,round:c,isButtonTag:this.internalCloseIsButtonTag,absolute:!0},null,8,[`clsPrefix`,`class`,`disabled`,`onClick`,`focusable`,`round`,`isButtonTag`])):k(()=>null),!this.checkable&&this.mergedBordered?(g(),r(`div`,{key:2,class:O(`${e}-tag__border`),style:y({borderColor:o})},null,6)):k(()=>null)],46,P)}});export{L as t};