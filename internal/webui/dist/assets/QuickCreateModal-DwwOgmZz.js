import{A,Br as T,C,En as j,Fr as i,Ft as a,Gr as o,Hr as e,Ht as c,Ir as l,Lr as u,Lt as E,Mn as f,N,Nr as m,Nt as h,O,P,Pr as v,Ut as y,Y,_ as ee,_i as x,_r as S,_t as g,ai as te,an as w,at as t,d,di as D,dr as n,ei as k,fi as s,fr as r,gi as M,gr as B,hr as _,k as ne,kn as re,kr as F,li as I,lt as L,mi as R,mr as z,n as ie,on as ae,ot,p,rn as V,si as H,ti as se,vn as U,xn as W,y as G,zr as K}from"./index-EN8x6HLn.js";import{n as ce}from"./CheckboxGroup-CaYvdUSW.js";import{n as le,t as q}from"./DescriptionsItem-B4SDOQb_.js";import{n as ue,t as J}from"./FormItem-D0c9cOp1.js";import{t as b}from"./Input-CEf8NHFx.js";import{n as de}from"./Switch-CvuFPIfO.js";import{a as et}from"./Select-C3ZYkKTr.js";import{i as tt,n as X,r as nt,t as rt}from"./SetupFields-BqWm2mM_.js";import{t as it}from"./SteamCmdCard-B5NRTWQ0.js";var at=r(`steps`,`
 width: 100%;
 display: flex;
`,[r(`step`,`
 position: relative;
 display: flex;
 flex: 1;
 `,[_(`disabled`,`cursor: not-allowed`),_(`clickable`,`
 cursor: pointer;
 `),n(`&:last-child`,[r(`step-splitor`,`display: none;`)])]),r(`step-splitor`,`
 background-color: var(--n-splitor-color);
 margin-top: calc(var(--n-step-header-font-size) / 2);
 height: 1px;
 flex: 1;
 align-self: flex-start;
 margin-left: 12px;
 margin-right: 12px;
 transition:
 color .3s var(--n-bezier),
 background-color .3s var(--n-bezier);
 `),r(`step-content`,`flex: 1;`,[r(`step-content-header`,`
 color: var(--n-header-text-color);
 margin-top: calc(var(--n-indicator-size) / 2 - var(--n-step-header-font-size) / 2);
 line-height: var(--n-step-header-font-size);
 font-size: var(--n-step-header-font-size);
 position: relative;
 display: flex;
 font-weight: var(--n-step-header-font-weight);
 margin-left: 9px;
 transition:
 color .3s var(--n-bezier),
 background-color .3s var(--n-bezier);
 `,[z(`title`,`
 white-space: nowrap;
 flex: 0;
 `)]),z(`description`,`
 color: var(--n-description-text-color);
 margin-top: 12px;
 margin-left: 9px;
 transition:
 color .3s var(--n-bezier),
 background-color .3s var(--n-bezier);
 `)]),r(`step-indicator`,`
 background-color: var(--n-indicator-color);
 box-shadow: 0 0 0 1px var(--n-indicator-border-color);
 height: var(--n-indicator-size);
 width: var(--n-indicator-size);
 border-radius: 50%;
 display: flex;
 align-items: center;
 justify-content: center;
 transition:
 background-color .3s var(--n-bezier),
 box-shadow .3s var(--n-bezier);
 `,[r(`step-indicator-slot`,`
 position: relative;
 width: var(--n-indicator-icon-size);
 height: var(--n-indicator-icon-size);
 font-size: var(--n-indicator-icon-size);
 line-height: var(--n-indicator-icon-size);
 `,[z(`index`,`
 display: inline-block;
 text-align: center;
 position: absolute;
 left: 0;
 top: 0;
 white-space: nowrap;
 font-size: var(--n-indicator-index-font-size);
 width: var(--n-indicator-icon-size);
 height: var(--n-indicator-icon-size);
 line-height: var(--n-indicator-icon-size);
 color: var(--n-indicator-text-color);
 transition: color .3s var(--n-bezier);
 `,[t()]),r(`icon`,`
 color: var(--n-indicator-text-color);
 transition: color .3s var(--n-bezier);
 `,[t()]),r(`base-icon`,`
 color: var(--n-indicator-text-color);
 transition: color .3s var(--n-bezier);
 `,[t()])])]),_(`vertical`,`flex-direction: column;`,[B(`show-description`,[n(`>`,[r(`step`,`padding-bottom: 8px;`)])]),n(`>`,[r(`step`,`margin-bottom: 16px;`,[n(`&:last-child`,`margin-bottom: 0;`),n(`>`,[r(`step-indicator`,[n(`>`,[r(`step-splitor`,`
 position: absolute;
 bottom: -8px;
 width: 1px;
 margin: 0 !important;
 left: calc(var(--n-indicator-size) / 2);
 height: calc(100% - var(--n-indicator-size));
 `)])]),r(`step-content`,[z(`description`,`margin-top: 8px;`)])])])])]),_(`content-bottom`,[B(`vertical`,[n(`>`,[r(`step`,`flex-direction: column`,[n(`>`,[r(`step-line`,`display: flex;`,[n(`>`,[r(`step-splitor`,`
 margin-top: 0;
 align-self: center;
 `)])])]),n(`>`,[r(`step-content`,`margin-top: calc(var(--n-indicator-size) / 2 - var(--n-step-header-font-size) / 2);`,[r(`step-content-header`,`
 margin-left: 0;
 `),r(`step-content__description`,`
 margin-left: 0;
 `)])])])])])])]),oe={...w.props,current:Number,status:{type:String,default:`process`},size:{type:String,default:`medium`},vertical:Boolean,contentPlacement:{type:String,default:`right`},"onUpdate:current":[Function,Array],onUpdateCurrent:[Function,Array]},Z=re(`n-steps`),st=e({name:`Steps`,props:oe,slots:Object,setup(e,{slots:t}){let{mergedClsPrefixRef:n,mergedRtlRef:r}=j(e),i=h(`Steps`,r,n),a=w(`Steps`,`-steps`,at,C,e,n);return se(Z,{props:e,mergedThemeRef:a,mergedClsPrefixRef:n,stepsSlots:t}),{mergedClsPrefix:n,rtlEnabled:i}},render(){let{mergedClsPrefix:e}=this;return k(),u(`div`,{class:U([`${e}-steps`,this.rtlEnabled&&`${e}-steps--rtl`,this.vertical&&`${e}-steps--vertical`,this.contentPlacement===`bottom`&&`${e}-steps--content-bottom`])},[W(()=>c(P(this)).map((e,t)=>function(e,t){return typeof e!=`object`||!e||Array.isArray(e)?null:(e.props||={},e.props.internalIndex=t+1,e)}(e,t)))],2)}}),Q=[`onClick`],$=e({name:`Step`,props:{status:String,title:String,description:String,disabled:Boolean,internalIndex:{type:Number,default:0}},slots:Object,setup(e){let t=o(Z,null);t||f(`step`,"`n-step` must be placed inside `n-steps`.");let{inlineThemeDisabled:n}=j(),{props:r,mergedThemeRef:i,mergedClsPrefixRef:a,stepsSlots:A}=t,c=s(r,`vertical`),l=s(r,`contentPlacement`),u=m(()=>{let{status:t}=e;if(t)return t;{let{internalIndex:t}=e,{current:n}=r;if(n===void 0)return`process`;if(t<n)return`finish`;if(t===n)return r.status||`process`;if(t>n)return`wait`}return`process`}),E=m(()=>{let{value:e}=u,{size:t}=r,{common:{cubicBezierEaseInOut:n},self:{stepHeaderFontWeight:a,[S(`stepHeaderFontSize`,t)]:o,[S(`indicatorIndexFontSize`,t)]:A,[S(`indicatorSize`,t)]:c,[S(`indicatorIconSize`,t)]:l,[S(`indicatorTextColor`,e)]:E,[S(`indicatorBorderColor`,e)]:f,[S(`headerTextColor`,e)]:N,[S(`splitorColor`,e)]:m,[S(`indicatorColor`,e)]:h,[S(`descriptionTextColor`,e)]:O}}=i.value;return{"--n-bezier":n,"--n-description-text-color":O,"--n-header-text-color":N,"--n-indicator-border-color":f,"--n-indicator-color":h,"--n-indicator-icon-size":l,"--n-indicator-index-font-size":A,"--n-indicator-size":c,"--n-indicator-text-color":E,"--n-splitor-color":m,"--n-step-header-font-size":o,"--n-step-header-font-weight":a}}),N=n?ae(`step`,m(()=>{let{value:e}=u,{size:t}=r;return`${e[0]}${t[0]}`}),E,r):void 0;return{stepsSlots:A,mergedClsPrefix:a,vertical:c,mergedStatus:u,handleStepClick:m(()=>{if(e.disabled)return;let{onUpdateCurrent:t,"onUpdate:current":n}=r;return t||n?()=>{t&&y(t,e.internalIndex),n&&y(n,e.internalIndex)}:void 0}),cssVars:n?void 0:E,themeClass:N?.themeClass,onRender:N?.onRender,contentPlacement:l}},render(){let{mergedClsPrefix:e,onRender:t,handleStepClick:n,disabled:r,contentPlacement:o,vertical:A}=this,c=E(this.$slots.default,t=>{let n=t||this.description;return n?(k(),u(`div`,{key:1,class:U(`${e}-step-content__description`)},[W(()=>n)],2)):null}),l=(k(),u(`div`,{class:U(`${e}-step-splitor`)},null,2)),f=(k(),u(`div`,{class:U(`${e}-step-indicator`),key:o},[v(`div`,{class:U(`${e}-step-indicator-slot`)},[T(ot,null,{default:()=>E(this.$slots.icon,t=>{let{mergedStatus:n,stepsSlots:r}=this;return n!==`finish`&&n!==`error`?t||(k(),u(`div`,{key:this.internalIndex,class:U(`${e}-step-indicator-slot__index`)},[W(()=>this.internalIndex)],2)):n===`finish`?(k(),i(V,{clsPrefix:e,key:`finish`},{default:()=>a(r[`finish-icon`],()=>[(k(),i(et))])},1032,[`clsPrefix`])):n===`error`?(k(),i(V,{clsPrefix:e,key:`error`},{default:()=>a(r[`error-icon`],()=>[(k(),i(g))])},1032,[`clsPrefix`])):null})},1024)],2),A?(k(),u(F,{key:0},[W(()=>l)],64)):W(()=>null)],2)),N=(k(),u(`div`,{class:U(`${e}-step-content`)},[v(`div`,{class:U(`${e}-step-content-header`)},[v(`div`,{class:U(`${e}-step-content-header__title`)},[W(()=>a(this.$slots.title,()=>[this.title]))],2),!A&&o===`right`?(k(),u(F,{key:0},[W(()=>l)],64)):W(()=>null)],2),W(()=>c)],2)),m;return m=!A&&o===`bottom`?(k(),u(F,{key:5},[v(`div`,{class:U(`${e}-step-line`)},[W(()=>f),W(()=>l)],2),W(()=>N)],64)):(k(),u(F,{key:6},[W(()=>f),W(()=>N)],64)),t?.(),k(),u(`div`,{class:U([`${e}-step`,r&&`${e}-step--disabled`,!r&&n&&`${e}-step--clickable`,this.themeClass,c&&`${e}-step--show-description`,`${e}-step--${this.mergedStatus}-status`]),style:M(this.cssVars),onClick:n},[W(()=>m)],14,Q)}}),ct={class:`mono`},lt={class:`mono`},ut={class:`mono`},dt={class:`mono`},en={class:`wizard-foot`},tn=ie(e({__name:`QuickCreateModal`,props:{show:{type:Boolean}},emits:[`update:show`,`created`],setup(e,{emit:t}){let n=e,r=t,a=ne(),o=D(1),c=D(!1),E=D(``),f=D(!0),h=D(null),P=D(!1),y=I({name:``,dir:``,port:27015}),S=I(X());te(()=>n.show,e=>{e&&(o.value=1,E.value=``,f.value=!0,y.name=``,y.dir=``,y.port=27015,Object.assign(S,X()),h.value=null,P.value=!1,g())});async function g(){try{h.value=await d.steamcmd(),P.value=!0}catch{P.value=!1}}function w(e){e&&(h.value=e,P.value=!0)}let C=m(()=>f.value&&P.value&&(!h.value?.installed||h.value.missing32BitLibs||p(h.value.state)));function s(e){if(e===1){if(!y.name.trim())return`请输入实例名称`;if(!y.dir.trim())return`请输入安装目录`;if(!y.port||y.port<1||y.port>65535)return`端口需在 1–65535 之间`}if(e===2){if(!S.hostname.trim())return`请输入服务器名称`;if(!S.maxPlayers||S.maxPlayers<1||S.maxPlayers>64)return`最大人数需在 1–64 之间`;if(!S.rconPassword)return`请设置 RCON 密码`}return``}function j(){let e=s(o.value);e?a.warning(e):(o.value===1&&!S.hostname&&(S.hostname=y.name.trim()),o.value===3&&g(),o.value+=1)}async function M(){for(let e of[1,2]){let t=s(e);if(t){o.value=e,a.warning(t);return}}c.value=!0,E.value=``;try{let e=tt(S),t=await d.quickCreate({name:y.name.trim(),dir:y.dir.trim(),port:y.port??27015,executable:``,args:[],steamcmdPath:`steamcmd`,...e,install:f.value});r(`created`,t),r(`update:show`,!1)}catch(e){E.value=e instanceof Error?e.message:`创建失败`}finally{c.value=!1}}return(t,n)=>(k(),i(R(A),{show:e.show,preset:`card`,title:`快速创建服务器`,style:{width:`640px`,"max-width":`calc(100vw - 32px)`},"mask-closable":!c.value,"onUpdate:show":n[7]||=e=>r(`update:show`,e)},{footer:H(()=>[v(`div`,en,[T(R(Y),{disabled:c.value,onClick:n[5]||=e=>r(`update:show`,!1)},{default:H(()=>[...n[15]||=[K(` 取消 `,-1)]]),_:1},8,[`disabled`]),T(R(O),{size:8},{default:H(()=>[o.value>1?(k(),i(R(Y),{key:0,disabled:c.value,onClick:n[6]||=e=>--o.value},{default:H(()=>[...n[16]||=[K(` 上一步 `,-1)]]),_:1},8,[`disabled`])):l(``,!0),o.value<4?(k(),i(R(Y),{key:1,type:`primary`,onClick:j},{default:H(()=>[K(x(o.value===3&&!S.gslt.trim()?`跳过`:`下一步`),1)]),_:1})):(k(),i(R(Y),{key:2,type:`primary`,loading:c.value,disabled:C.value,onClick:M},{default:H(()=>[K(x(f.value?`创建并安装`:`创建`),1)]),_:1},8,[`loading`,`disabled`]))]),_:1})])]),default:H(()=>[T(R(st),{current:o.value,size:`small`,style:{"margin-bottom":`24px`}},{default:H(()=>[T(R($),{title:`基本信息`}),T(R($),{title:`服务器设置`}),T(R($),{title:`GSLT`}),T(R($),{title:`确认`})]),_:1},8,[`current`]),E.value?(k(),i(R(L),{key:0,type:`error`,bordered:!1,style:{"margin-bottom":`16px`}},{default:H(()=>[K(x(E.value),1)]),_:1})):l(``,!0),(k(),i(R(ue),{key:o.value,class:`fp-fade-enter`,model:o.value===1?y:S,"label-placement":`left`,"label-width":`110`,"require-mark-placement":`right-hanging`},{default:H(()=>[o.value===1?(k(),u(F,{key:0},[T(R(J),{label:`名称`,path:`name`},{default:H(()=>[T(R(b),{value:y.name,"onUpdate:value":n[0]||=e=>y.name=e,placeholder:`例如 match-1`},null,8,[`value`])]),_:1}),T(R(J),{label:`安装目录`,path:`dir`},{default:H(()=>[T(R(b),{value:y.dir,"onUpdate:value":n[1]||=e=>y.dir=e,class:`mono`,placeholder:`/var/lib/fragpanel/match-1`},null,8,[`value`])]),_:1}),T(R(J),{label:`端口`,path:`port`},{default:H(()=>[T(R(de),{value:y.port,"onUpdate:value":n[2]||=e=>y.port=e,min:1,max:65535,style:{width:`180px`}},null,8,[`value`])]),_:1}),T(R(G),{depth:`3`,style:{"font-size":`13px`}},{default:H(()=>[...n[8]||=[K(` 目录不存在时会自动创建。CS2 服务端文件约需数十 GB 磁盘空间。 `,-1)]]),_:1})],64)):o.value===2?(k(),i(rt,{key:1,model:S,"show-gslt":!1},null,8,[`model`])):o.value===3?(k(),u(F,{key:2},[T(R(G),{depth:`2`,style:{display:`block`,"margin-bottom":`12px`,"line-height":`1.7`}},{default:H(()=>[...n[9]||=[K(` GSLT（游戏服务器登录令牌）让服务器能出现在公开列表中，并与你的 Steam 账号绑定。在 Steam 官方页面创建令牌时，App ID 填 `,-1),v(`span`,{class:`mono`},`730`,-1),K(`（CS2），备注随意，生成后把令牌粘贴到下面。 没有令牌也可以先跳过，之后在实例编辑或自动配置里补上。 `,-1)]]),_:1}),T(R(Y),{tag:`a`,href:`https://steamcommunity.com/dev/managegameservers`,target:`_blank`,rel:`noopener noreferrer`,style:{"margin-bottom":`16px`}},{icon:H(()=>[T(R(N),null,{default:H(()=>[T(R(ee))]),_:1})]),default:H(()=>[n[10]||=K(` 打开 Steam 令牌管理页 `,-1)]),_:1}),T(R(J),{label:`GSLT`,path:`gslt`},{default:H(()=>[T(R(b),{value:S.gslt,"onUpdate:value":n[3]||=e=>S.gslt=e,class:`mono`,placeholder:`可留空跳过`},null,8,[`value`])]),_:1})],64)):(k(),u(F,{key:3},[T(R(le),{column:2,"label-placement":`left`,responsive:`screen`},{default:H(()=>[T(R(q),{label:`实例名称`},{default:H(()=>[K(x(y.name),1)]),_:1}),T(R(q),{label:`端口`},{default:H(()=>[v(`span`,ct,x(y.port),1)]),_:1}),T(R(q),{label:`安装目录`,span:2},{default:H(()=>[v(`span`,lt,x(y.dir),1)]),_:1}),T(R(q),{label:`服务器名称`},{default:H(()=>[K(x(S.hostname),1)]),_:1}),T(R(q),{label:`地图 / 模式`},{default:H(()=>[v(`span`,ut,x(S.map),1),K(` · `+x(R(nt)(S.mode))+` · `+x(S.maxPlayers)+` 人 `,1)]),_:1}),T(R(q),{label:`服务器密码`},{default:H(()=>[K(x(S.serverPassword?`已设置`:`无（公开）`),1)]),_:1}),T(R(q),{label:`GSLT`},{default:H(()=>[K(x(S.gslt.trim()?`已填写`:`未填写`),1)]),_:1}),T(R(q),{label:`VAC`},{default:H(()=>[K(x(S.vac?`开启`:`关闭（-insecure）`),1)]),_:1})]),_:1}),T(R(ce),{checked:f.value,"onUpdate:checked":n[4]||=e=>f.value=e,style:{margin:`16px 0 12px`}},{default:H(()=>[...n[11]||=[K(` 创建后立即一键安装 CS2（通过 SteamCMD 下载服务端文件） `,-1)]]),_:1},8,[`checked`]),f.value?(k(),u(F,{key:0},[P.value&&h.value?.installed&&!h.value.missing32BitLibs&&!R(p)(h.value.state)?(k(),i(R(L),{key:0,type:`success`,bordered:!1},{default:H(()=>[n[12]||=K(` SteamCMD 已就绪（`,-1),v(`span`,dt,x(h.value.path),1),n[13]||=K(`）， 创建后将自动开始下载，进度见实例日志。 `,-1)]),_:1})):(k(),u(F,{key:1},[T(R(L),{type:`warning`,bordered:!1,style:{"margin-bottom":`12px`}},{default:H(()=>[K(x(P.value?h.value?.missing32BitLibs?`服务器缺少 32 位运行库，SteamCMD 跑不起来，按下方提示安装后刷新。`:`安装 CS2 需要先装好 SteamCMD，装好后即可继续创建。`:`未能确认 SteamCMD 状态；如尚未安装，请先在下方或设置页安装。`),1)]),_:1}),T(it,{onStatus:w})],64))],64)):(k(),i(R(G),{key:1,depth:`3`,style:{display:`block`,"font-size":`13px`}},{default:H(()=>[...n[14]||=[K(` 只创建实例并生成配置文件，之后可在实例详情里点「更新」安装游戏文件。 `,-1)]]),_:1}))],64))]),_:1},8,[`model`]))]),_:1},8,[`show`,`mask-closable`]))}}),[[`__scopeId`,`data-v-8d5cea4f`]]);export{tn as default};