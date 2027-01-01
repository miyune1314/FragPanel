import{$r as T,An as a,Br as e,Bt as F,D,Dn as t,Dr as o,E as s,Fr as c,Ft as l,Lr as u,M,Mr as f,Nr as R,Nt as m,O as h,Pr as g,Qr as x,Rr as v,Ur as y,Vt as b,_,ai as S,d,fi as w,fr as n,gn as E,h as ee,hi as i,hr as O,ht as k,in as A,it as j,j as te,jr as C,jt as N,li as P,lr as r,mi as I,mr as L,n as ne,p,pr as z,q,ri as re,rn as V,rt as H,si as U,st as W,tn as G,ui as K,ur as B,wn as J,x as ie,yn as Y}from"./index-Bf-IkfKl.js";import{n as ae}from"./CheckboxGroup-DRt14obr.js";import{n as oe,t as X}from"./DescriptionsItem-wWEfe4H_.js";import{n as se,t as Z}from"./FormItem-CInoxoDg.js";import{t as Q}from"./Input-ChdnNy9U.js";import{t as ce}from"./InputNumber-DaXZcVnP.js";import{a as le}from"./Select-CyWsiCcP.js";import{i as ue,n as de,r as et,t as tt}from"./SetupFields-7NMeYePe.js";import{t as nt}from"./SteamCmdCard-BYxrCFBO.js";var rt=B(`steps`,`
 width: 100%;
 display: flex;
`,[B(`step`,`
 position: relative;
 display: flex;
 flex: 1;
 `,[z(`disabled`,`cursor: not-allowed`),z(`clickable`,`
 cursor: pointer;
 `),r(`&:last-child`,[B(`step-splitor`,`display: none;`)])]),B(`step-splitor`,`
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
 `),B(`step-content`,`flex: 1;`,[B(`step-content-header`,`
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
 `,[n(`title`,`
 white-space: nowrap;
 flex: 0;
 `)]),n(`description`,`
 color: var(--n-description-text-color);
 margin-top: 12px;
 margin-left: 9px;
 transition:
 color .3s var(--n-bezier),
 background-color .3s var(--n-bezier);
 `)]),B(`step-indicator`,`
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
 `,[B(`step-indicator-slot`,`
 position: relative;
 width: var(--n-indicator-icon-size);
 height: var(--n-indicator-icon-size);
 font-size: var(--n-indicator-icon-size);
 line-height: var(--n-indicator-icon-size);
 `,[n(`index`,`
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
 `,[H()]),B(`icon`,`
 color: var(--n-indicator-text-color);
 transition: color .3s var(--n-bezier);
 `,[H()]),B(`base-icon`,`
 color: var(--n-indicator-text-color);
 transition: color .3s var(--n-bezier);
 `,[H()])])]),z(`vertical`,`flex-direction: column;`,[L(`show-description`,[r(`>`,[B(`step`,`padding-bottom: 8px;`)])]),r(`>`,[B(`step`,`margin-bottom: 16px;`,[r(`&:last-child`,`margin-bottom: 0;`),r(`>`,[B(`step-indicator`,[r(`>`,[B(`step-splitor`,`
 position: absolute;
 bottom: -8px;
 width: 1px;
 margin: 0 !important;
 left: calc(var(--n-indicator-size) / 2);
 height: calc(100% - var(--n-indicator-size));
 `)])]),B(`step-content`,[n(`description`,`margin-top: 8px;`)])])])])]),z(`content-bottom`,[L(`vertical`,[r(`>`,[B(`step`,`flex-direction: column`,[r(`>`,[B(`step-line`,`display: flex;`,[r(`>`,[B(`step-splitor`,`
 margin-top: 0;
 align-self: center;
 `)])])]),r(`>`,[B(`step-content`,`margin-top: calc(var(--n-indicator-size) / 2 - var(--n-step-header-font-size) / 2);`,[B(`step-content-header`,`
 margin-left: 0;
 `),B(`step-content__description`,`
 margin-left: 0;
 `)])])])])])])]),it={...V.props,current:Number,status:{type:String,default:`process`},size:{type:String,default:`medium`},vertical:Boolean,contentPlacement:{type:String,default:`right`},"onUpdate:current":[Function,Array],onUpdateCurrent:[Function,Array]},at=t(`n-steps`),ot=e({name:`Steps`,props:it,slots:Object,setup(e,{slots:t}){let{mergedClsPrefixRef:n,mergedRtlRef:r}=J(e),D=N(`Steps`,r,n),a=V(`Steps`,`-steps`,rt,ie,e,n);return T(at,{props:e,mergedThemeRef:a,mergedClsPrefixRef:n,stepsSlots:t}),{mergedClsPrefix:n,rtlEnabled:D}},render(){let{mergedClsPrefix:e}=this;return x(),c(`div`,{class:E([`${e}-steps`,this.rtlEnabled&&`${e}-steps--rtl`,this.vertical&&`${e}-steps--vertical`,this.contentPlacement===`bottom`&&`${e}-steps--content-bottom`])},[Y(()=>F(M(this)).map((e,t)=>function(e,t){return typeof e!=`object`||!e||Array.isArray(e)?null:(e.props||={},e.props.internalIndex=t+1,e)}(e,t)))],2)}}),st=[`onClick`],$=e({name:`Step`,props:{status:String,title:String,description:String,disabled:Boolean,internalIndex:{type:Number,default:0}},slots:Object,setup(e){let t=y(at,null);t||a(`step`,"`n-step` must be placed inside `n-steps`.");let{inlineThemeDisabled:n}=J(),{props:r,mergedThemeRef:D,mergedClsPrefixRef:o,stepsSlots:s}=t,c=K(r,`vertical`),l=K(r,`contentPlacement`),u=C(()=>{let{status:t}=e;if(t)return t;{let{internalIndex:t}=e,{current:n}=r;if(n===void 0)return`process`;if(t<n)return`finish`;if(t===n)return r.status||`process`;if(t>n)return`wait`}return`process`}),M=C(()=>{let{value:e}=u,{size:t}=r,{common:{cubicBezierEaseInOut:n},self:{stepHeaderFontWeight:a,[O(`stepHeaderFontSize`,t)]:o,[O(`indicatorIndexFontSize`,t)]:s,[O(`indicatorSize`,t)]:c,[O(`indicatorIconSize`,t)]:l,[O(`indicatorTextColor`,e)]:M,[O(`indicatorBorderColor`,e)]:f,[O(`headerTextColor`,e)]:R,[O(`splitorColor`,e)]:m,[O(`indicatorColor`,e)]:h,[O(`descriptionTextColor`,e)]:g}}=D.value;return{"--n-bezier":n,"--n-description-text-color":g,"--n-header-text-color":R,"--n-indicator-border-color":f,"--n-indicator-color":h,"--n-indicator-icon-size":l,"--n-indicator-index-font-size":s,"--n-indicator-size":c,"--n-indicator-text-color":M,"--n-splitor-color":m,"--n-step-header-font-size":o,"--n-step-header-font-weight":a}}),f=n?A(`step`,C(()=>{let{value:e}=u,{size:t}=r;return`${e[0]}${t[0]}`}),M,r):void 0;return{stepsSlots:s,mergedClsPrefix:o,vertical:c,mergedStatus:u,handleStepClick:C(()=>{if(e.disabled)return;let{onUpdateCurrent:t,"onUpdate:current":n}=r;return t||n?()=>{t&&b(t,e.internalIndex),n&&b(n,e.internalIndex)}:void 0}),cssVars:n?void 0:M,themeClass:f?.themeClass,onRender:f?.onRender,contentPlacement:l}},render(){let{mergedClsPrefix:e,onRender:t,handleStepClick:n,disabled:r,contentPlacement:D,vertical:a}=this,s=l(this.$slots.default,t=>{let n=t||this.description;return n?(x(),c(`div`,{key:1,class:E(`${e}-step-content__description`)},[Y(()=>n)],2)):null}),u=(x(),c(`div`,{class:E(`${e}-step-splitor`)},null,2)),M=(x(),c(`div`,{class:E(`${e}-step-indicator`),key:D},[f(`div`,{class:E(`${e}-step-indicator-slot`)},[v(j,null,{default:()=>l(this.$slots.icon,t=>{let{mergedStatus:n,stepsSlots:r}=this;return n!==`finish`&&n!==`error`?t||(x(),c(`div`,{key:this.internalIndex,class:E(`${e}-step-indicator-slot__index`)},[Y(()=>this.internalIndex)],2)):n===`finish`?(x(),R(G,{clsPrefix:e,key:`finish`},{default:()=>m(r[`finish-icon`],()=>[(x(),R(le))])},1032,[`clsPrefix`])):n===`error`?(x(),R(G,{clsPrefix:e,key:`error`},{default:()=>m(r[`error-icon`],()=>[(x(),R(k))])},1032,[`clsPrefix`])):null})},1024)],2),a?(x(),c(o,{key:0},[Y(()=>u)],64)):Y(()=>null)],2)),h=(x(),c(`div`,{class:E(`${e}-step-content`)},[f(`div`,{class:E(`${e}-step-content-header`)},[f(`div`,{class:E(`${e}-step-content-header__title`)},[Y(()=>m(this.$slots.title,()=>[this.title]))],2),!a&&D===`right`?(x(),c(o,{key:0},[Y(()=>u)],64)):Y(()=>null)],2),Y(()=>s)],2)),g;return g=!a&&D===`bottom`?(x(),c(o,{key:5},[f(`div`,{class:E(`${e}-step-line`)},[Y(()=>M),Y(()=>u)],2),Y(()=>h)],64)):(x(),c(o,{key:6},[Y(()=>M),Y(()=>h)],64)),t?.(),x(),c(`div`,{class:E([`${e}-step`,r&&`${e}-step--disabled`,!r&&n&&`${e}-step--clickable`,this.themeClass,s&&`${e}-step--show-description`,`${e}-step--${this.mergedStatus}-status`]),style:I(this.cssVars),onClick:n},[Y(()=>g)],14,st)}}),ct={class:`mono`},lt={class:`mono`},ut={class:`mono`},dt={class:`mono`},en={class:`wizard-foot`},tn=ne(e({__name:`QuickCreateModal`,props:{show:{type:Boolean}},emits:[`update:show`,`created`],setup(e,{emit:t}){let n=e,r=t,a=D(),l=P(1),M=P(!1),m=P(``),y=P(!0),b=P(null),T=P(!1),E=U({name:``,dir:``,port:27015}),O=U(de());re(()=>n.show,e=>{e&&(l.value=1,m.value=``,y.value=!0,E.name=``,E.dir=``,E.port=27015,Object.assign(O,de()),b.value=null,T.value=!1,k())});async function k(){try{b.value=await d.steamcmd(),T.value=!0}catch{T.value=!1}}function A(e){e&&(b.value=e,T.value=!0)}let j=C(()=>y.value&&T.value&&(!b.value?.installed||b.value.missing32BitLibs||p(b.value.state)));function N(e){if(e===1){if(!E.name.trim())return`请输入实例名称`;if(!E.dir.trim())return`请输入安装目录`;if(!E.port||E.port<1||E.port>65535)return`端口需在 1–65535 之间`}if(e===2){if(!O.hostname.trim())return`请输入服务器名称`;if(!O.maxPlayers||O.maxPlayers<1||O.maxPlayers>64)return`最大人数需在 1–64 之间`;if(!O.rconPassword)return`请设置 RCON 密码`}return``}function F(){let e=N(l.value);e?a.warning(e):(l.value===1&&!O.hostname&&(O.hostname=E.name.trim()),l.value===3&&k(),l.value+=1)}async function I(){for(let e of[1,2]){let t=N(e);if(t){l.value=e,a.warning(t);return}}M.value=!0,m.value=``;try{let e=ue(O),t=await d.quickCreate({name:E.name.trim(),dir:E.dir.trim(),port:E.port??27015,executable:``,args:[],steamcmdPath:`steamcmd`,...e,install:y.value});r(`created`,t),r(`update:show`,!1)}catch(e){m.value=e instanceof Error?e.message:`创建失败`}finally{M.value=!1}}return(t,n)=>(x(),R(w(h),{show:e.show,preset:`card`,title:`快速创建服务器`,style:{width:`640px`,"max-width":`calc(100vw - 32px)`},"mask-closable":!M.value,"onUpdate:show":n[7]||=e=>r(`update:show`,e)},{footer:S(()=>[f(`div`,en,[v(w(q),{disabled:M.value,onClick:n[5]||=e=>r(`update:show`,!1)},{default:S(()=>[...n[15]||=[u(` 取消 `,-1)]]),_:1},8,[`disabled`]),v(w(s),{size:8},{default:S(()=>[l.value>1?(x(),R(w(q),{key:0,disabled:M.value,onClick:n[6]||=e=>--l.value},{default:S(()=>[...n[16]||=[u(` 上一步 `,-1)]]),_:1},8,[`disabled`])):g(``,!0),l.value<4?(x(),R(w(q),{key:1,type:`primary`,onClick:F},{default:S(()=>[u(i(l.value===3&&!O.gslt.trim()?`跳过`:`下一步`),1)]),_:1})):(x(),R(w(q),{key:2,type:`primary`,loading:M.value,disabled:j.value,onClick:I},{default:S(()=>[u(i(y.value?`创建并安装`:`创建`),1)]),_:1},8,[`loading`,`disabled`]))]),_:1})])]),default:S(()=>[v(w(ot),{current:l.value,size:`small`,style:{"margin-bottom":`24px`}},{default:S(()=>[v(w($),{title:`基本信息`}),v(w($),{title:`服务器设置`}),v(w($),{title:`GSLT`}),v(w($),{title:`确认`})]),_:1},8,[`current`]),m.value?(x(),R(w(W),{key:0,type:`error`,bordered:!1,style:{"margin-bottom":`16px`}},{default:S(()=>[u(i(m.value),1)]),_:1})):g(``,!0),(x(),R(w(se),{key:l.value,class:`fp-fade-enter`,model:l.value===1?E:O,"label-placement":`left`,"label-width":`110`,"require-mark-placement":`right-hanging`},{default:S(()=>[l.value===1?(x(),c(o,{key:0},[v(w(Z),{label:`名称`,path:`name`},{default:S(()=>[v(w(Q),{value:E.name,"onUpdate:value":n[0]||=e=>E.name=e,placeholder:`例如 match-1`},null,8,[`value`])]),_:1}),v(w(Z),{label:`安装目录`,path:`dir`},{default:S(()=>[v(w(Q),{value:E.dir,"onUpdate:value":n[1]||=e=>E.dir=e,class:`mono`,placeholder:`/var/lib/fragpanel/match-1`},null,8,[`value`])]),_:1}),v(w(Z),{label:`端口`,path:`port`},{default:S(()=>[v(w(ce),{value:E.port,"onUpdate:value":n[2]||=e=>E.port=e,min:1,max:65535,style:{width:`180px`}},null,8,[`value`])]),_:1}),v(w(_),{depth:`3`,style:{"font-size":`13px`}},{default:S(()=>[...n[8]||=[u(` 目录不存在时会自动创建。CS2 服务端文件约需数十 GB 磁盘空间。 `,-1)]]),_:1})],64)):l.value===2?(x(),R(tt,{key:1,model:O,"show-gslt":!1},null,8,[`model`])):l.value===3?(x(),c(o,{key:2},[v(w(_),{depth:`2`,style:{display:`block`,"margin-bottom":`12px`,"line-height":`1.7`}},{default:S(()=>[...n[9]||=[u(` GSLT（游戏服务器登录令牌）让服务器能出现在公开列表中，并与你的 Steam 账号绑定。在 Steam 官方页面创建令牌时，App ID 填 `,-1),f(`span`,{class:`mono`},`730`,-1),u(`（CS2），备注随意，生成后把令牌粘贴到下面。 没有令牌也可以先跳过，之后在实例编辑或自动配置里补上。 `,-1)]]),_:1}),v(w(q),{tag:`a`,href:`https://steamcommunity.com/dev/managegameservers`,target:`_blank`,rel:`noopener noreferrer`,style:{"margin-bottom":`16px`}},{icon:S(()=>[v(w(te),null,{default:S(()=>[v(w(ee))]),_:1})]),default:S(()=>[n[10]||=u(` 打开 Steam 令牌管理页 `,-1)]),_:1}),v(w(Z),{label:`GSLT`,path:`gslt`},{default:S(()=>[v(w(Q),{value:O.gslt,"onUpdate:value":n[3]||=e=>O.gslt=e,class:`mono`,placeholder:`可留空跳过`},null,8,[`value`])]),_:1})],64)):(x(),c(o,{key:3},[v(w(oe),{column:2,"label-placement":`left`,responsive:`screen`},{default:S(()=>[v(w(X),{label:`实例名称`},{default:S(()=>[u(i(E.name),1)]),_:1}),v(w(X),{label:`端口`},{default:S(()=>[f(`span`,ct,i(E.port),1)]),_:1}),v(w(X),{label:`安装目录`,span:2},{default:S(()=>[f(`span`,lt,i(E.dir),1)]),_:1}),v(w(X),{label:`服务器名称`},{default:S(()=>[u(i(O.hostname),1)]),_:1}),v(w(X),{label:`地图 / 模式`},{default:S(()=>[f(`span`,ut,i(O.map),1),u(` · `+i(w(et)(O.mode))+` · `+i(O.maxPlayers)+` 人 `,1)]),_:1}),v(w(X),{label:`服务器密码`},{default:S(()=>[u(i(O.serverPassword?`已设置`:`无（公开）`),1)]),_:1}),v(w(X),{label:`GSLT`},{default:S(()=>[u(i(O.gslt.trim()?`已填写`:`未填写`),1)]),_:1})]),_:1}),v(w(ae),{checked:y.value,"onUpdate:checked":n[4]||=e=>y.value=e,style:{margin:`16px 0 12px`}},{default:S(()=>[...n[11]||=[u(` 创建后立即一键安装 CS2（通过 SteamCMD 下载服务端文件） `,-1)]]),_:1},8,[`checked`]),y.value?(x(),c(o,{key:0},[T.value&&b.value?.installed&&!b.value.missing32BitLibs&&!w(p)(b.value.state)?(x(),R(w(W),{key:0,type:`success`,bordered:!1},{default:S(()=>[n[12]||=u(` SteamCMD 已就绪（`,-1),f(`span`,dt,i(b.value.path),1),n[13]||=u(`）， 创建后将自动开始下载，进度见实例日志。 `,-1)]),_:1})):(x(),c(o,{key:1},[v(w(W),{type:`warning`,bordered:!1,style:{"margin-bottom":`12px`}},{default:S(()=>[u(i(T.value?b.value?.missing32BitLibs?`服务器缺少 32 位运行库，SteamCMD 跑不起来，按下方提示安装后刷新。`:`安装 CS2 需要先装好 SteamCMD，装好后即可继续创建。`:`未能确认 SteamCMD 状态；如尚未安装，请先在下方或设置页安装。`),1)]),_:1}),v(nt,{onStatus:A})],64))],64)):(x(),R(w(_),{key:1,depth:`3`,style:{display:`block`,"font-size":`13px`}},{default:S(()=>[...n[14]||=[u(` 只创建实例并生成配置文件，之后可在实例详情里点「更新」安装游戏文件。 `,-1)]]),_:1}))],64))]),_:1},8,[`model`]))]),_:1},8,[`show`,`mask-closable`]))}}),[[`__scopeId`,`data-v-07404434`]]);export{tn as default};