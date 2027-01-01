import{$r as e,Br as t,Dn as n,Fr as r,Ft as i,Mr as a,Nr as o,Qr as s,Vt as c,_t as l,fn as u,fr as d,gn as f,hr as p,in as m,jr as h,jt as g,li as _,ln as v,lr as y,mi as b,mr as x,mt as S,on as C,pr as w,rn as T,ui as E,ur as D,vt as O,wn as k,yn as A}from"./index-D6klViIM.js";var j={name:`Tag`,common:C,self:function(e){let{textColor2:t,primaryColorHover:n,primaryColorPressed:r,primaryColor:i,infoColor:a,successColor:o,warningColor:s,errorColor:c,baseColor:l,borderColor:u,opacityDisabled:d,tagColor:f,closeIconColor:p,closeIconColorHover:m,closeIconColorPressed:h,borderRadiusSmall:g,fontSizeMini:_,fontSizeTiny:y,fontSizeSmall:b,fontSizeMedium:x,heightMini:S,heightTiny:C,heightSmall:w,heightMedium:T,closeColorHover:E,closeColorPressed:D,buttonColor2Hover:k,buttonColor2Pressed:A,fontWeightStrong:j}=e;return{...O,closeBorderRadius:g,heightTiny:S,heightSmall:C,heightMedium:w,heightLarge:T,borderRadius:g,opacityDisabled:d,fontSizeTiny:_,fontSizeSmall:y,fontSizeMedium:b,fontSizeLarge:x,fontWeightStrong:j,textColorCheckable:t,textColorHoverCheckable:t,textColorPressedCheckable:t,textColorChecked:l,colorCheckable:`#0000`,colorHoverCheckable:k,colorPressedCheckable:A,colorChecked:i,colorCheckedHover:n,colorCheckedPressed:r,border:`1px solid ${u}`,textColor:t,color:f,colorBordered:`rgb(250, 250, 252)`,closeIconColor:p,closeIconColorHover:m,closeIconColorPressed:h,closeColorHover:E,closeColorPressed:D,borderPrimary:`1px solid ${v(i,{alpha:.3})}`,textColorPrimary:i,colorPrimary:v(i,{alpha:.12}),colorBorderedPrimary:v(i,{alpha:.1}),closeIconColorPrimary:i,closeIconColorHoverPrimary:i,closeIconColorPressedPrimary:i,closeColorHoverPrimary:v(i,{alpha:.12}),closeColorPressedPrimary:v(i,{alpha:.18}),borderInfo:`1px solid ${v(a,{alpha:.3})}`,textColorInfo:a,colorInfo:v(a,{alpha:.12}),colorBorderedInfo:v(a,{alpha:.1}),closeIconColorInfo:a,closeIconColorHoverInfo:a,closeIconColorPressedInfo:a,closeColorHoverInfo:v(a,{alpha:.12}),closeColorPressedInfo:v(a,{alpha:.18}),borderSuccess:`1px solid ${v(o,{alpha:.3})}`,textColorSuccess:o,colorSuccess:v(o,{alpha:.12}),colorBorderedSuccess:v(o,{alpha:.1}),closeIconColorSuccess:o,closeIconColorHoverSuccess:o,closeIconColorPressedSuccess:o,closeColorHoverSuccess:v(o,{alpha:.12}),closeColorPressedSuccess:v(o,{alpha:.18}),borderWarning:`1px solid ${v(s,{alpha:.35})}`,textColorWarning:s,colorWarning:v(s,{alpha:.15}),colorBorderedWarning:v(s,{alpha:.12}),closeIconColorWarning:s,closeIconColorHoverWarning:s,closeIconColorPressedWarning:s,closeColorHoverWarning:v(s,{alpha:.12}),closeColorPressedWarning:v(s,{alpha:.18}),borderError:`1px solid ${v(c,{alpha:.23})}`,textColorError:c,colorError:v(c,{alpha:.1}),colorBorderedError:v(c,{alpha:.08}),closeIconColorError:c,closeIconColorHoverError:c,closeIconColorPressedError:c,closeColorHoverError:v(c,{alpha:.12}),closeColorPressedError:v(c,{alpha:.18})}}},M={color:Object,type:{type:String,default:`default`},round:Boolean,size:String,closable:Boolean,disabled:{type:Boolean,default:void 0}},N=D(`tag`,`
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
`,[w(`strong`,`
 font-weight: var(--n-font-weight-strong);
 `),d(`border`,`
 pointer-events: none;
 position: absolute;
 left: 0;
 right: 0;
 top: 0;
 bottom: 0;
 border-radius: inherit;
 border: var(--n-border);
 transition: border-color .3s var(--n-bezier);
 `),d(`icon`,`
 display: flex;
 margin: 0 4px 0 0;
 color: var(--n-text-color);
 transition: color .3s var(--n-bezier);
 font-size: var(--n-avatar-size-override);
 `),d(`avatar`,`
 display: flex;
 margin: 0 6px 0 0;
 `),d(`close`,`
 margin: var(--n-close-margin);
 transition:
 background-color .3s var(--n-bezier),
 color .3s var(--n-bezier);
 `),w(`round`,`
 padding: 0 calc(var(--n-height) / 3);
 border-radius: calc(var(--n-height) / 2);
 `,[d(`icon`,`
 margin: 0 4px 0 calc((var(--n-height) - 8px) / -2);
 `),d(`avatar`,`
 margin: 0 6px 0 calc((var(--n-height) - 8px) / -2);
 `),w(`closable`,`
 padding: 0 calc(var(--n-height) / 4) 0 calc(var(--n-height) / 3);
 `)]),w(`icon, avatar`,[w(`round`,`
 padding: 0 calc(var(--n-height) / 3) 0 calc(var(--n-height) / 2);
 `)]),w(`disabled`,`
 cursor: not-allowed !important;
 opacity: var(--n-opacity-disabled);
 `),w(`checkable`,`
 cursor: pointer;
 box-shadow: none;
 color: var(--n-text-color-checkable);
 background-color: var(--n-color-checkable);
 `,[x(`disabled`,[y(`&:hover`,`background-color: var(--n-color-hover-checkable);`,[x(`checked`,`color: var(--n-text-color-hover-checkable);`)]),y(`&:active`,`background-color: var(--n-color-pressed-checkable);`,[x(`checked`,`color: var(--n-text-color-pressed-checkable);`)])]),w(`checked`,`
 color: var(--n-text-color-checked);
 background-color: var(--n-color-checked);
 `,[x(`disabled`,[y(`&:hover`,`background-color: var(--n-color-checked-hover);`),y(`&:active`,`background-color: var(--n-color-checked-pressed);`)])])])]),P=[`onClick`,`onMouseenter`,`onMouseleave`],F={...T.props,...M,bordered:{type:Boolean,default:void 0},checked:Boolean,checkable:Boolean,strong:Boolean,triggerClickOnClose:Boolean,onClose:[Array,Function],onMouseenter:Function,onMouseleave:Function,"onUpdate:checked":Function,onUpdateChecked:Function,internalCloseFocusable:{type:Boolean,default:!0},internalCloseIsButtonTag:{type:Boolean,default:!0},onCheckedChange:Function},I=n(`n-tag`),L=t({name:`Tag`,props:F,slots:Object,setup(t){let n=_(null),{mergedBorderedRef:r,mergedClsPrefixRef:i,inlineThemeDisabled:a,mergedRtlRef:o,mergedComponentPropsRef:s}=k(t),d=h(()=>t.size||s?.value?.Tag?.size||`medium`),f=T(`Tag`,`-tag`,N,j,t,i);e(I,{roundRef:E(t,`round`)});let v={setTextContent(e){let{value:t}=n;t&&(t.textContent=e)}},y=g(`Tag`,o,i),b=h(()=>{let{type:e,color:{color:n,textColor:i}={}}=t,a=d.value,{common:{cubicBezierEaseInOut:o},self:{padding:s,closeMargin:c,borderRadius:l,opacityDisabled:m,textColorCheckable:h,textColorHoverCheckable:g,textColorPressedCheckable:_,textColorChecked:v,colorCheckable:y,colorHoverCheckable:b,colorPressedCheckable:x,colorChecked:S,colorCheckedHover:C,colorCheckedPressed:w,closeBorderRadius:T,fontWeightStrong:E,[p(`colorBordered`,e)]:D,[p(`closeSize`,a)]:O,[p(`closeIconSize`,a)]:k,[p(`fontSize`,a)]:A,[p(`height`,a)]:j,[p(`color`,e)]:M,[p(`textColor`,e)]:N,[p(`border`,e)]:P,[p(`closeIconColor`,e)]:F,[p(`closeIconColorHover`,e)]:I,[p(`closeIconColorPressed`,e)]:L,[p(`closeColorHover`,e)]:R,[p(`closeColorPressed`,e)]:z}}=f.value,B=u(c);return{"--n-font-weight-strong":E,"--n-avatar-size-override":`calc(${j} - 8px)`,"--n-bezier":o,"--n-border-radius":l,"--n-border":P,"--n-close-icon-size":k,"--n-close-color-pressed":z,"--n-close-color-hover":R,"--n-close-border-radius":T,"--n-close-icon-color":F,"--n-close-icon-color-hover":I,"--n-close-icon-color-pressed":L,"--n-close-icon-color-disabled":F,"--n-close-margin-top":B.top,"--n-close-margin-right":B.right,"--n-close-margin-bottom":B.bottom,"--n-close-margin-left":B.left,"--n-close-size":O,"--n-color":n||(r.value?D:M),"--n-color-checkable":y,"--n-color-checked":S,"--n-color-checked-hover":C,"--n-color-checked-pressed":w,"--n-color-hover-checkable":b,"--n-color-pressed-checkable":x,"--n-font-size":A,"--n-height":j,"--n-opacity-disabled":m,"--n-padding":s,"--n-text-color":i||N,"--n-text-color-checkable":h,"--n-text-color-checked":v,"--n-text-color-hover-checkable":g,"--n-text-color-pressed-checkable":_}}),x=a?m(`tag`,h(()=>{let e=``,{type:n,color:{color:i,textColor:a}={}}=t;return e+=n[0],e+=d.value[0],i&&(e+=`a${l(i)}`),a&&(e+=`b${l(a)}`),r.value&&(e+=`c`),e}),b,t):void 0;return{...v,rtlEnabled:y,mergedClsPrefix:i,contentRef:n,mergedBordered:r,handleClick:function(){if(!t.disabled&&t.checkable){let{checked:e,onCheckedChange:n,onUpdateChecked:r,"onUpdate:checked":i}=t;r&&r(!e),i&&i(!e),n&&n(!e)}},handleCloseClick:function(e){if(t.triggerClickOnClose||e.stopPropagation(),!t.disabled){let{onClose:n}=t;n&&c(n,e)}},cssVars:a?void 0:b,themeClass:x?.themeClass,onRender:x?.onRender}},render(){let{mergedClsPrefix:e,rtlEnabled:t,closable:n,color:{borderColor:c}={},round:l,onRender:u,$slots:d}=this;u?.();let p=i(d.avatar,t=>t&&(s(),r(`div`,{class:f(`${e}-tag__avatar`)},[A(()=>t)],2))),m=i(d.icon,t=>t&&(s(),r(`div`,{class:f(`${e}-tag__icon`)},[A(()=>t)],2)));return s(),r(`div`,{class:f([`${e}-tag`,this.themeClass,{[`${e}-tag--rtl`]:t,[`${e}-tag--strong`]:this.strong,[`${e}-tag--disabled`]:this.disabled,[`${e}-tag--checkable`]:this.checkable,[`${e}-tag--checked`]:this.checkable&&this.checked,[`${e}-tag--round`]:l,[`${e}-tag--avatar`]:p,[`${e}-tag--icon`]:m,[`${e}-tag--closable`]:n}]),style:b(this.cssVars),onClick:this.handleClick,onMouseenter:this.onMouseenter,onMouseleave:this.onMouseleave},[A(()=>m||p),a(`span`,{class:f(`${e}-tag__content`),ref:`contentRef`},[A(()=>this.$slots.default?.())],2),!this.checkable&&n?(s(),o(S,{key:0,clsPrefix:e,class:f(`${e}-tag__close`),disabled:this.disabled,onClick:this.handleCloseClick,focusable:this.internalCloseFocusable,round:l,isButtonTag:this.internalCloseIsButtonTag,absolute:!0},null,8,[`clsPrefix`,`class`,`disabled`,`onClick`,`focusable`,`round`,`isButtonTag`])):A(()=>null),!this.checkable&&this.mergedBordered?(s(),r(`div`,{key:2,class:f(`${e}-tag__border`),style:b({borderColor:c})},null,6)):A(()=>null)],46,P)}});export{L as t};