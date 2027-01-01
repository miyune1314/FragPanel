import{En as e,Hr as t,Ht as n,Lr as r,M,Nr as a,P as o,Pr as s,Wt as c,_r as l,an as u,dr as d,ei as f,fr as p,gi as m,gr as h,hr as g,mr as _,on as v,un as y,vn as b,vr as x,xn as S,yr as C}from"./index-Cu33KwsB.js";function w(e,t=`default`,n=[]){let{children:r}=e;if(typeof r==`object`&&r&&!Array.isArray(r)){let e=r[t];if(typeof e==`function`)return e()}return n}var T=d([p(`descriptions`,{fontSize:`var(--n-font-size)`},[p(`descriptions-separator`,`
 display: inline-block;
 margin: 0 8px 0 2px;
 `),p(`descriptions-table-wrapper`,[p(`descriptions-table`,[p(`descriptions-table-row`,[p(`descriptions-table-header`,{padding:`var(--n-th-padding)`}),p(`descriptions-table-content`,{padding:`var(--n-td-padding)`})])])]),h(`bordered`,[p(`descriptions-table-wrapper`,[p(`descriptions-table`,[p(`descriptions-table-row`,[d(`&:last-child`,[p(`descriptions-table-content`,{paddingBottom:0})])])])])]),g(`left-label-placement`,[p(`descriptions-table-content`,[d(`> *`,{verticalAlign:`top`})])]),g(`left-label-align`,[d(`th`,{textAlign:`left`})]),g(`center-label-align`,[d(`th`,{textAlign:`center`})]),g(`right-label-align`,[d(`th`,{textAlign:`right`})]),g(`bordered`,[p(`descriptions-table-wrapper`,`
 border-radius: var(--n-border-radius);
 overflow: hidden;
 background: var(--n-merged-td-color);
 border: 1px solid var(--n-merged-border-color);
 `,[p(`descriptions-table`,[p(`descriptions-table-row`,[d(`&:not(:last-child)`,[p(`descriptions-table-content`,{borderBottom:`1px solid var(--n-merged-border-color)`}),p(`descriptions-table-header`,{borderBottom:`1px solid var(--n-merged-border-color)`})]),p(`descriptions-table-header`,`
 font-weight: 400;
 background-clip: padding-box;
 background-color: var(--n-merged-th-color);
 `,[d(`&:not(:last-child)`,{borderRight:`1px solid var(--n-merged-border-color)`})]),p(`descriptions-table-content`,[d(`&:not(:last-child)`,{borderRight:`1px solid var(--n-merged-border-color)`})])])])])]),p(`descriptions-header`,`
 font-weight: var(--n-th-font-weight);
 font-size: 18px;
 transition: color .3s var(--n-bezier);
 line-height: var(--n-line-height);
 margin-bottom: 16px;
 color: var(--n-title-text-color);
 `),p(`descriptions-table-wrapper`,`
 transition:
 background-color .3s var(--n-bezier),
 border-color .3s var(--n-bezier);
 `,[p(`descriptions-table`,`
 width: 100%;
 border-collapse: separate;
 border-spacing: 0;
 box-sizing: border-box;
 `,[p(`descriptions-table-row`,`
 box-sizing: border-box;
 transition: border-color .3s var(--n-bezier);
 `,[p(`descriptions-table-header`,`
 font-weight: var(--n-th-font-weight);
 line-height: var(--n-line-height);
 display: table-cell;
 box-sizing: border-box;
 color: var(--n-th-text-color);
 transition:
 color .3s var(--n-bezier),
 background-color .3s var(--n-bezier),
 border-color .3s var(--n-bezier);
 `),p(`descriptions-table-content`,`
 vertical-align: top;
 line-height: var(--n-line-height);
 display: table-cell;
 box-sizing: border-box;
 color: var(--n-td-text-color);
 transition:
 color .3s var(--n-bezier),
 background-color .3s var(--n-bezier),
 border-color .3s var(--n-bezier);
 `,[_(`content`,`
 transition: color .3s var(--n-bezier);
 display: inline-block;
 color: var(--n-td-text-color);
 `)]),_(`label`,`
 font-weight: var(--n-th-font-weight);
 transition: color .3s var(--n-bezier);
 display: inline-block;
 margin-right: 14px;
 color: var(--n-th-text-color);
 `)])])])]),p(`descriptions-table-wrapper`,`
 --n-merged-th-color: var(--n-th-color);
 --n-merged-td-color: var(--n-td-color);
 --n-merged-border-color: var(--n-border-color);
 `),x(p(`descriptions-table-wrapper`,`
 --n-merged-th-color: var(--n-th-color-modal);
 --n-merged-td-color: var(--n-td-color-modal);
 --n-merged-border-color: var(--n-border-color-modal);
 `)),C(p(`descriptions-table-wrapper`,`
 --n-merged-th-color: var(--n-th-color-popover);
 --n-merged-td-color: var(--n-td-color-popover);
 --n-merged-border-color: var(--n-border-color-popover);
 `))]),E=[`colspan`],D=[`colspan`],O=[`colspan`],k=[`colspan`],A={...u.props,title:String,column:{type:Number,default:3},columns:Number,labelPlacement:{type:String,default:`top`},labelAlign:{type:String,default:`left`},separator:{type:String,default:`:`},size:String,bordered:Boolean,labelClass:String,labelStyle:[Object,String],contentClass:String,contentStyle:[Object,String]},j=t({name:`Descriptions`,props:A,slots:Object,setup(t){let{mergedClsPrefixRef:n,inlineThemeDisabled:r,mergedComponentPropsRef:o}=e(t),s=a(()=>t.size||o?.value?.Descriptions?.size||`medium`),d=u(`Descriptions`,`-descriptions`,T,M,t,n),f=a(()=>{let{bordered:e}=t,n=s.value,{common:{cubicBezierEaseInOut:r},self:{titleTextColor:M,thColor:a,thColorModal:o,thColorPopover:c,thTextColor:u,thFontWeight:f,tdTextColor:p,tdColor:m,tdColorModal:h,tdColorPopover:g,borderColor:_,borderColorModal:v,borderColorPopover:y,borderRadius:b,lineHeight:x,[l(`fontSize`,n)]:S,[l(e?`thPaddingBordered`:`thPadding`,n)]:C,[l(e?`tdPaddingBordered`:`tdPadding`,n)]:w}}=d.value;return{"--n-title-text-color":M,"--n-th-padding":C,"--n-td-padding":w,"--n-font-size":S,"--n-bezier":r,"--n-th-font-weight":f,"--n-line-height":x,"--n-th-text-color":u,"--n-td-text-color":p,"--n-th-color":a,"--n-th-color-modal":o,"--n-th-color-popover":c,"--n-td-color":m,"--n-td-color-modal":h,"--n-td-color-popover":g,"--n-border-radius":b,"--n-border-color":_,"--n-border-color-modal":v,"--n-border-color-popover":y}}),p=r?v(`descriptions`,a(()=>{let e=``,{bordered:n}=t;return n&&(e+=`a`),e+=s.value[0]}),f,t):void 0;return{mergedClsPrefix:n,cssVars:r?void 0:f,themeClass:p?.themeClass,onRender:p?.onRender,compitableColumn:c(t,[`columns`,`column`]),inlineThemeDisabled:r,mergedSize:s}},render(){let e=this.$slots.default,t=e?n(e()):[];t.length;let{contentClass:M,labelClass:a,compitableColumn:c,labelPlacement:l,labelAlign:u,mergedSize:d,bordered:p,title:h,cssVars:g,mergedClsPrefix:_,separator:v,onRender:x}=this;x?.();let C=t.filter(e=>typeof e==`object`&&e&&!Array.isArray(e)?e.type&&e.type.DESCRIPTION_ITEM_FLAG:!1),T=C.reduce((e,t,n)=>{let o=t.props||{},u=C.length-1===n,d=[`label`in o?o.label:w(t,`label`)],h=[w(t)],g=o.span||1,y=e.span;e.span+=g;let x=o.labelStyle||o[`label-style`]||this.labelStyle,T=o.contentStyle||o[`content-style`]||this.contentStyle;if(l===`left`)p?e.row.push((f(),r(`th`,{key:1,class:b([`${_}-descriptions-table-header`,a]),colspan:1,style:m(x)},[S(()=>d)],6)),(f(),r(`td`,{key:2,class:b([`${_}-descriptions-table-content`,M]),colspan:u?(c-y)*2+1:g*2-1,style:m(T)},[S(()=>h)],14,E))):e.row.push((f(),r(`td`,{key:3,class:b(`${_}-descriptions-table-content`),colspan:u?(c-y)*2:g*2},[s(`span`,{class:b([`${_}-descriptions-table-content__label`,a]),style:m(x)},[S(()=>[...d,v&&(f(),r(`span`,{key:4,class:b(`${_}-descriptions-separator`)},[S(()=>v)],2))])],6),s(`span`,{class:b([`${_}-descriptions-table-content__content`,M]),style:m(T)},[S(()=>h)],6)],10,D)));else{let t=u?(c-y)*2:g*2;e.row.push((f(),r(`th`,{key:5,class:b([`${_}-descriptions-table-header`,a]),colspan:t,style:m(x)},[S(()=>d)],14,O))),e.secondRow.push((f(),r(`td`,{key:6,class:b([`${_}-descriptions-table-content`,M]),colspan:t,style:m(T)},[S(()=>h)],14,k)))}return(e.span>=c||u)&&(e.span=0,e.row.length&&(e.rows.push(e.row),e.row=[]),l!==`left`&&e.secondRow.length&&(e.rows.push(e.secondRow),e.secondRow=[])),e},{span:0,row:[],secondRow:[],rows:[]}).rows.map(e=>(f(),r(`tr`,{class:b(`${_}-descriptions-table-row`)},[S(()=>e)],2)));return f(),r(`div`,{style:m(g),class:b([`${_}-descriptions`,this.themeClass,`${_}-descriptions--${l}-label-placement`,`${_}-descriptions--${u}-label-align`,`${_}-descriptions--${d}-size`,p&&`${_}-descriptions--bordered`])},[h||this.$slots.header?(f(),r(`div`,{key:0,class:b(`${_}-descriptions-header`)},[S(()=>h||o(this,`header`))],2)):S(()=>null),s(`div`,{class:b(`${_}-descriptions-table-wrapper`)},[s(`table`,{class:b(`${_}-descriptions-table`)},[s(`tbody`,null,[S(()=>l===`top`&&(f(),r(`tr`,{class:b(`${_}-descriptions-table-row`),style:{visibility:`collapse`}},[S(()=>y(c*2,(f(),r(`td`))))],2))),S(()=>T)])],2)],2)],6)}}),i=t({name:`DescriptionsItem`,DESCRIPTION_ITEM_FLAG:!0,props:{label:String,span:{type:Number,default:1},labelClass:String,labelStyle:[Object,String],contentClass:String,contentStyle:[Object,String]},slots:Object,render(){return null}});export{j as n,i as t};