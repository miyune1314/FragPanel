import{A as e,Br as t,Bt as n,Fr as r,Ht as i,M,Mr as o,Qr as s,_r as c,cn as l,fr as u,gn as d,gr as f,hr as p,in as m,jr as h,lr as g,mi as _,mr as v,pr as y,rn as b,ur as x,wn as S,yn as C}from"./index-vxRW1XUY.js";function w(e,t=`default`,n=[]){let{children:r}=e;if(typeof r==`object`&&r&&!Array.isArray(r)){let e=r[t];if(typeof e==`function`)return e()}return n}var T=g([x(`descriptions`,{fontSize:`var(--n-font-size)`},[x(`descriptions-separator`,`
 display: inline-block;
 margin: 0 8px 0 2px;
 `),x(`descriptions-table-wrapper`,[x(`descriptions-table`,[x(`descriptions-table-row`,[x(`descriptions-table-header`,{padding:`var(--n-th-padding)`}),x(`descriptions-table-content`,{padding:`var(--n-td-padding)`})])])]),v(`bordered`,[x(`descriptions-table-wrapper`,[x(`descriptions-table`,[x(`descriptions-table-row`,[g(`&:last-child`,[x(`descriptions-table-content`,{paddingBottom:0})])])])])]),y(`left-label-placement`,[x(`descriptions-table-content`,[g(`> *`,{verticalAlign:`top`})])]),y(`left-label-align`,[g(`th`,{textAlign:`left`})]),y(`center-label-align`,[g(`th`,{textAlign:`center`})]),y(`right-label-align`,[g(`th`,{textAlign:`right`})]),y(`bordered`,[x(`descriptions-table-wrapper`,`
 border-radius: var(--n-border-radius);
 overflow: hidden;
 background: var(--n-merged-td-color);
 border: 1px solid var(--n-merged-border-color);
 `,[x(`descriptions-table`,[x(`descriptions-table-row`,[g(`&:not(:last-child)`,[x(`descriptions-table-content`,{borderBottom:`1px solid var(--n-merged-border-color)`}),x(`descriptions-table-header`,{borderBottom:`1px solid var(--n-merged-border-color)`})]),x(`descriptions-table-header`,`
 font-weight: 400;
 background-clip: padding-box;
 background-color: var(--n-merged-th-color);
 `,[g(`&:not(:last-child)`,{borderRight:`1px solid var(--n-merged-border-color)`})]),x(`descriptions-table-content`,[g(`&:not(:last-child)`,{borderRight:`1px solid var(--n-merged-border-color)`})])])])])]),x(`descriptions-header`,`
 font-weight: var(--n-th-font-weight);
 font-size: 18px;
 transition: color .3s var(--n-bezier);
 line-height: var(--n-line-height);
 margin-bottom: 16px;
 color: var(--n-title-text-color);
 `),x(`descriptions-table-wrapper`,`
 transition:
 background-color .3s var(--n-bezier),
 border-color .3s var(--n-bezier);
 `,[x(`descriptions-table`,`
 width: 100%;
 border-collapse: separate;
 border-spacing: 0;
 box-sizing: border-box;
 `,[x(`descriptions-table-row`,`
 box-sizing: border-box;
 transition: border-color .3s var(--n-bezier);
 `,[x(`descriptions-table-header`,`
 font-weight: var(--n-th-font-weight);
 line-height: var(--n-line-height);
 display: table-cell;
 box-sizing: border-box;
 color: var(--n-th-text-color);
 transition:
 color .3s var(--n-bezier),
 background-color .3s var(--n-bezier),
 border-color .3s var(--n-bezier);
 `),x(`descriptions-table-content`,`
 vertical-align: top;
 line-height: var(--n-line-height);
 display: table-cell;
 box-sizing: border-box;
 color: var(--n-td-text-color);
 transition:
 color .3s var(--n-bezier),
 background-color .3s var(--n-bezier),
 border-color .3s var(--n-bezier);
 `,[u(`content`,`
 transition: color .3s var(--n-bezier);
 display: inline-block;
 color: var(--n-td-text-color);
 `)]),u(`label`,`
 font-weight: var(--n-th-font-weight);
 transition: color .3s var(--n-bezier);
 display: inline-block;
 margin-right: 14px;
 color: var(--n-th-text-color);
 `)])])])]),x(`descriptions-table-wrapper`,`
 --n-merged-th-color: var(--n-th-color);
 --n-merged-td-color: var(--n-td-color);
 --n-merged-border-color: var(--n-border-color);
 `),f(x(`descriptions-table-wrapper`,`
 --n-merged-th-color: var(--n-th-color-modal);
 --n-merged-td-color: var(--n-td-color-modal);
 --n-merged-border-color: var(--n-border-color-modal);
 `)),c(x(`descriptions-table-wrapper`,`
 --n-merged-th-color: var(--n-th-color-popover);
 --n-merged-td-color: var(--n-td-color-popover);
 --n-merged-border-color: var(--n-border-color-popover);
 `))]),E=[`colspan`],D=[`colspan`],O=[`colspan`],k=[`colspan`],A={...b.props,title:String,column:{type:Number,default:3},columns:Number,labelPlacement:{type:String,default:`top`},labelAlign:{type:String,default:`left`},separator:{type:String,default:`:`},size:String,bordered:Boolean,labelClass:String,labelStyle:[Object,String],contentClass:String,contentStyle:[Object,String]},j=t({name:`Descriptions`,props:A,slots:Object,setup(t){let{mergedClsPrefixRef:n,inlineThemeDisabled:r,mergedComponentPropsRef:M}=S(t),o=h(()=>t.size||M?.value?.Descriptions?.size||`medium`),s=b(`Descriptions`,`-descriptions`,T,e,t,n),c=h(()=>{let{bordered:e}=t,n=o.value,{common:{cubicBezierEaseInOut:r},self:{titleTextColor:i,thColor:M,thColorModal:c,thColorPopover:l,thTextColor:u,thFontWeight:d,tdTextColor:f,tdColor:m,tdColorModal:h,tdColorPopover:g,borderColor:_,borderColorModal:v,borderColorPopover:y,borderRadius:b,lineHeight:x,[p(`fontSize`,n)]:S,[p(e?`thPaddingBordered`:`thPadding`,n)]:C,[p(e?`tdPaddingBordered`:`tdPadding`,n)]:w}}=s.value;return{"--n-title-text-color":i,"--n-th-padding":C,"--n-td-padding":w,"--n-font-size":S,"--n-bezier":r,"--n-th-font-weight":d,"--n-line-height":x,"--n-th-text-color":u,"--n-td-text-color":f,"--n-th-color":M,"--n-th-color-modal":c,"--n-th-color-popover":l,"--n-td-color":m,"--n-td-color-modal":h,"--n-td-color-popover":g,"--n-border-radius":b,"--n-border-color":_,"--n-border-color-modal":v,"--n-border-color-popover":y}}),l=r?m(`descriptions`,h(()=>{let e=``,{bordered:n}=t;return n&&(e+=`a`),e+=o.value[0]}),c,t):void 0;return{mergedClsPrefix:n,cssVars:r?void 0:c,themeClass:l?.themeClass,onRender:l?.onRender,compitableColumn:i(t,[`columns`,`column`]),inlineThemeDisabled:r,mergedSize:o}},render(){let e=this.$slots.default,t=e?n(e()):[];t.length;let{contentClass:i,labelClass:c,compitableColumn:u,labelPlacement:f,labelAlign:p,mergedSize:m,bordered:h,title:g,cssVars:v,mergedClsPrefix:y,separator:b,onRender:x}=this;x?.();let S=t.filter(e=>typeof e==`object`&&e&&!Array.isArray(e)?e.type&&e.type.DESCRIPTION_ITEM_FLAG:!1),T=S.reduce((e,t,n)=>{let M=t.props||{},l=S.length-1===n,p=[`label`in M?M.label:w(t,`label`)],m=[w(t)],g=M.span||1,v=e.span;e.span+=g;let x=M.labelStyle||M[`label-style`]||this.labelStyle,T=M.contentStyle||M[`content-style`]||this.contentStyle;if(f===`left`)h?e.row.push((s(),r(`th`,{key:1,class:d([`${y}-descriptions-table-header`,c]),colspan:1,style:_(x)},[C(()=>p)],6)),(s(),r(`td`,{key:2,class:d([`${y}-descriptions-table-content`,i]),colspan:l?(u-v)*2+1:g*2-1,style:_(T)},[C(()=>m)],14,E))):e.row.push((s(),r(`td`,{key:3,class:d(`${y}-descriptions-table-content`),colspan:l?(u-v)*2:g*2},[o(`span`,{class:d([`${y}-descriptions-table-content__label`,c]),style:_(x)},[C(()=>[...p,b&&(s(),r(`span`,{key:4,class:d(`${y}-descriptions-separator`)},[C(()=>b)],2))])],6),o(`span`,{class:d([`${y}-descriptions-table-content__content`,i]),style:_(T)},[C(()=>m)],6)],10,D)));else{let t=l?(u-v)*2:g*2;e.row.push((s(),r(`th`,{key:5,class:d([`${y}-descriptions-table-header`,c]),colspan:t,style:_(x)},[C(()=>p)],14,O))),e.secondRow.push((s(),r(`td`,{key:6,class:d([`${y}-descriptions-table-content`,i]),colspan:t,style:_(T)},[C(()=>m)],14,k)))}return(e.span>=u||l)&&(e.span=0,e.row.length&&(e.rows.push(e.row),e.row=[]),f!==`left`&&e.secondRow.length&&(e.rows.push(e.secondRow),e.secondRow=[])),e},{span:0,row:[],secondRow:[],rows:[]}).rows.map(e=>(s(),r(`tr`,{class:d(`${y}-descriptions-table-row`)},[C(()=>e)],2)));return s(),r(`div`,{style:_(v),class:d([`${y}-descriptions`,this.themeClass,`${y}-descriptions--${f}-label-placement`,`${y}-descriptions--${p}-label-align`,`${y}-descriptions--${m}-size`,h&&`${y}-descriptions--bordered`])},[g||this.$slots.header?(s(),r(`div`,{key:0,class:d(`${y}-descriptions-header`)},[C(()=>g||M(this,`header`))],2)):C(()=>null),o(`div`,{class:d(`${y}-descriptions-table-wrapper`)},[o(`table`,{class:d(`${y}-descriptions-table`)},[o(`tbody`,null,[C(()=>f===`top`&&(s(),r(`tr`,{class:d(`${y}-descriptions-table-row`),style:{visibility:`collapse`}},[C(()=>l(u*2,(s(),r(`td`))))],2))),C(()=>T)])],2)],2)],6)}}),a=t({name:`DescriptionsItem`,DESCRIPTION_ITEM_FLAG:!0,props:{label:String,span:{type:Number,default:1},labelClass:String,labelStyle:[Object,String],contentClass:String,contentStyle:[Object,String]},slots:Object,render(){return null}});export{j as n,a as t};