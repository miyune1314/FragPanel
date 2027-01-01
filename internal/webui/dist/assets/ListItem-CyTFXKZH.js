import{E,En as t,Gr as n,Hr as r,Lr as i,Mn as a,Nr as o,Nt as s,an as c,dr as l,ei as u,fi as d,fr as f,gi as p,hr as m,kn as h,mr as g,on as _,ti as v,vn as y,vr as b,xn as x,yr as S}from"./index-CjQMLBkz.js";var C=l([f(`list`,`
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
 `,[m(`show-divider`,[f(`list-item`,[l(`&:not(:last-child)`,[g(`divider`,`
 background-color: var(--n-merged-border-color);
 `)])])]),m(`clickable`,[f(`list-item`,`
 cursor: pointer;
 `)]),m(`bordered`,`
 border: 1px solid var(--n-merged-border-color);
 border-radius: var(--n-border-radius);
 `),m(`hoverable`,[f(`list-item`,`
 border-radius: var(--n-border-radius);
 `,[l(`&:hover`,`
 background-color: var(--n-merged-color-hover);
 `,[g(`divider`,`
 background-color: transparent;
 `)])])]),m(`bordered, hoverable`,[f(`list-item`,`
 padding: 12px 20px;
 `),g(`header, footer`,`
 padding: 12px 20px;
 `)]),g(`header, footer`,`
 padding: 12px 0;
 box-sizing: border-box;
 transition: border-color .3s var(--n-bezier);
 `,[l(`&:not(:last-child)`,`
 border-bottom: 1px solid var(--n-merged-border-color);
 `)]),f(`list-item`,`
 position: relative;
 padding: 12px 0; 
 box-sizing: border-box;
 display: flex;
 flex-wrap: nowrap;
 align-items: center;
 transition:
 background-color .3s var(--n-bezier),
 border-color .3s var(--n-bezier);
 `,[g(`prefix`,`
 margin-right: 20px;
 flex: 0;
 `),g(`suffix`,`
 margin-left: 20px;
 flex: 0;
 `),g(`main`,`
 flex: 1;
 `),g(`divider`,`
 height: 1px;
 position: absolute;
 bottom: 0;
 left: 0;
 right: 0;
 background-color: transparent;
 transition: background-color .3s var(--n-bezier);
 pointer-events: none;
 `)])]),b(f(`list`,`
 --n-merged-color-hover: var(--n-color-hover-modal);
 --n-merged-color: var(--n-color-modal);
 --n-merged-border-color: var(--n-border-color-modal);
 `)),S(f(`list`,`
 --n-merged-color-hover: var(--n-color-hover-popover);
 --n-merged-color: var(--n-color-popover);
 --n-merged-border-color: var(--n-border-color-popover);
 `))]),w={...c.props,size:{type:String,default:`medium`},bordered:Boolean,clickable:Boolean,hoverable:Boolean,showDivider:{type:Boolean,default:!0}},T=h(`n-list`),e=r({name:`List`,props:w,slots:Object,setup(n){let{mergedClsPrefixRef:r,inlineThemeDisabled:i,mergedRtlRef:a}=t(n),l=s(`List`,a,r),u=c(`List`,`-list`,C,E,n,r);v(T,{showDividerRef:d(n,`showDivider`),mergedClsPrefixRef:r});let f=o(()=>{let{common:{cubicBezierEaseInOut:E},self:{fontSize:t,textColor:n,color:r,colorModal:i,colorPopover:a,borderColor:o,borderColorModal:s,borderColorPopover:c,borderRadius:l,colorHover:d,colorHoverModal:f,colorHoverPopover:p}}=u.value;return{"--n-font-size":t,"--n-bezier":E,"--n-text-color":n,"--n-color":r,"--n-border-radius":l,"--n-border-color":o,"--n-border-color-modal":s,"--n-border-color-popover":c,"--n-color-modal":i,"--n-color-popover":a,"--n-color-hover":d,"--n-color-hover-modal":f,"--n-color-hover-popover":p}}),p=i?_(`list`,void 0,f,n):void 0;return{mergedClsPrefix:r,rtlEnabled:l,cssVars:i?void 0:f,themeClass:p?.themeClass,onRender:p?.onRender}},render(){let{$slots:E,mergedClsPrefix:t,onRender:n}=this;return n?.(),u(),i(`ul`,{class:y([`${t}-list`,this.rtlEnabled&&`${t}-list--rtl`,this.bordered&&`${t}-list--bordered`,this.showDivider&&`${t}-list--show-divider`,this.hoverable&&`${t}-list--hoverable`,this.clickable&&`${t}-list--clickable`,this.themeClass]),style:p(this.cssVars)},[E.header?(u(),i(`div`,{key:0,class:y(`${t}-list__header`)},[x(()=>E.header())],2)):x(()=>null),x(()=>E.default?.()),E.footer?(u(),i(`div`,{key:2,class:y(`${t}-list__footer`)},[x(()=>E.footer())],2)):x(()=>null)],6)}}),D=r({name:`ListItem`,slots:Object,setup(){let E=n(T,null);return E||a(`list-item`,"`n-list-item` must be placed in `n-list`."),{showDivider:E.showDividerRef,mergedClsPrefix:E.mergedClsPrefixRef}},render(){let{$slots:E,mergedClsPrefix:t}=this;return u(),i(`li`,{class:y(`${t}-list-item`)},[E.prefix?(u(),i(`div`,{key:0,class:y(`${t}-list-item__prefix`)},[x(()=>E.prefix())],2)):x(()=>null),E.default?(u(),i(`div`,{key:2,class:y(`${t}-list-item__main`)},[x(()=>E.default())],2)):x(()=>null),E.suffix?(u(),i(`div`,{key:4,class:y(`${t}-list-item__suffix`)},[x(()=>E.suffix())],2)):x(()=>null),x(()=>this.showDivider&&(u(),i(`div`,{class:y(`${t}-list-item__divider`)},null,2)))],2)}});export{e as n,D as t};