import{$r as e,An as t,Br as n,Dn as r,Fr as i,Qr as a,Ur as o,_r as s,fr as c,gn as l,gr as u,in as d,jr as f,jt as p,lr as m,mi as h,pr as g,rn as _,ui as v,ur as y,w,wn as x,yn as S}from"./index-vxRW1XUY.js";var C=m([y(`list`,`
 --n-merged-border-color: var(--n-border-color);
 --n-merged-color: var(--n-color);
 --n-merged-color-hover: var(--n-color-hover);
 margin: 0;
 font-size: var(--n-font-size);
 transition:
 background-color .3s var(--n-bezier),
 color .3s var(--n-bezier),
 border-color .3s var(--n-bezier);
 padding: 0;
 list-style-type: none;
 color: var(--n-text-color);
 background-color: var(--n-merged-color);
 `,[g(`show-divider`,[y(`list-item`,[m(`&:not(:last-child)`,[c(`divider`,`
 background-color: var(--n-merged-border-color);
 `)])])]),g(`clickable`,[y(`list-item`,`
 cursor: pointer;
 `)]),g(`bordered`,`
 border: 1px solid var(--n-merged-border-color);
 border-radius: var(--n-border-radius);
 `),g(`hoverable`,[y(`list-item`,`
 border-radius: var(--n-border-radius);
 `,[m(`&:hover`,`
 background-color: var(--n-merged-color-hover);
 `,[c(`divider`,`
 background-color: transparent;
 `)])])]),g(`bordered, hoverable`,[y(`list-item`,`
 padding: 12px 20px;
 `),c(`header, footer`,`
 padding: 12px 20px;
 `)]),c(`header, footer`,`
 padding: 12px 0;
 box-sizing: border-box;
 transition: border-color .3s var(--n-bezier);
 `,[m(`&:not(:last-child)`,`
 border-bottom: 1px solid var(--n-merged-border-color);
 `)]),y(`list-item`,`
 position: relative;
 padding: 12px 0; 
 box-sizing: border-box;
 display: flex;
 flex-wrap: nowrap;
 align-items: center;
 transition:
 background-color .3s var(--n-bezier),
 border-color .3s var(--n-bezier);
 `,[c(`prefix`,`
 margin-right: 20px;
 flex: 0;
 `),c(`suffix`,`
 margin-left: 20px;
 flex: 0;
 `),c(`main`,`
 flex: 1;
 `),c(`divider`,`
 height: 1px;
 position: absolute;
 bottom: 0;
 left: 0;
 right: 0;
 background-color: transparent;
 transition: background-color .3s var(--n-bezier);
 pointer-events: none;
 `)])]),u(y(`list`,`
 --n-merged-color-hover: var(--n-color-hover-modal);
 --n-merged-color: var(--n-color-modal);
 --n-merged-border-color: var(--n-border-color-modal);
 `)),s(y(`list`,`
 --n-merged-color-hover: var(--n-color-hover-popover);
 --n-merged-color: var(--n-color-popover);
 --n-merged-border-color: var(--n-border-color-popover);
 `))]),b={..._.props,size:{type:String,default:`medium`},bordered:Boolean,clickable:Boolean,hoverable:Boolean,showDivider:{type:Boolean,default:!0}},T=r(`n-list`),E=n({name:`List`,props:b,slots:Object,setup(t){let{mergedClsPrefixRef:n,inlineThemeDisabled:r,mergedRtlRef:i}=x(t),a=p(`List`,i,n),o=_(`List`,`-list`,C,w,t,n);e(T,{showDividerRef:v(t,`showDivider`),mergedClsPrefixRef:n});let s=f(()=>{let{common:{cubicBezierEaseInOut:e},self:{fontSize:t,textColor:n,color:r,colorModal:i,colorPopover:a,borderColor:s,borderColorModal:c,borderColorPopover:l,borderRadius:u,colorHover:d,colorHoverModal:f,colorHoverPopover:p}}=o.value;return{"--n-font-size":t,"--n-bezier":e,"--n-text-color":n,"--n-color":r,"--n-border-radius":u,"--n-border-color":s,"--n-border-color-modal":c,"--n-border-color-popover":l,"--n-color-modal":i,"--n-color-popover":a,"--n-color-hover":d,"--n-color-hover-modal":f,"--n-color-hover-popover":p}}),c=r?d(`list`,void 0,s,t):void 0;return{mergedClsPrefix:n,rtlEnabled:a,cssVars:r?void 0:s,themeClass:c?.themeClass,onRender:c?.onRender}},render(){let{$slots:e,mergedClsPrefix:t,onRender:n}=this;return n?.(),a(),i(`ul`,{class:l([`${t}-list`,this.rtlEnabled&&`${t}-list--rtl`,this.bordered&&`${t}-list--bordered`,this.showDivider&&`${t}-list--show-divider`,this.hoverable&&`${t}-list--hoverable`,this.clickable&&`${t}-list--clickable`,this.themeClass]),style:h(this.cssVars)},[e.header?(a(),i(`div`,{key:0,class:l(`${t}-list__header`)},[S(()=>e.header())],2)):S(()=>null),S(()=>e.default?.()),e.footer?(a(),i(`div`,{key:2,class:l(`${t}-list__footer`)},[S(()=>e.footer())],2)):S(()=>null)],6)}}),D=n({name:`ListItem`,slots:Object,setup(){let e=o(T,null);return e||t(`list-item`,"`n-list-item` must be placed in `n-list`."),{showDivider:e.showDividerRef,mergedClsPrefix:e.mergedClsPrefixRef}},render(){let{$slots:e,mergedClsPrefix:t}=this;return a(),i(`li`,{class:l(`${t}-list-item`)},[e.prefix?(a(),i(`div`,{key:0,class:l(`${t}-list-item__prefix`)},[S(()=>e.prefix())],2)):S(()=>null),e.default?(a(),i(`div`,{key:2,class:l(`${t}-list-item__main`)},[S(()=>e.default())],2)):S(()=>null),e.suffix?(a(),i(`div`,{key:4,class:l(`${t}-list-item__suffix`)},[S(()=>e.suffix())],2)):S(()=>null),S(()=>this.showDivider&&(a(),i(`div`,{class:l(`${t}-list-item__divider`)},null,2)))],2)}});export{E as n,D as t};