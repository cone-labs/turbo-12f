package ui

// proCSS is the pro dashboard's stylesheet. Numbers come from the owner's captures of Vercel (256px sidebar, 56px bar, 36px nav
// items, 6px radius, cards #0a0a0a on #000 with a #1f1f1f edge, 24/600 titles) and Neon (220px sidebar, 28px nav items, a 56px
// chrome bar, 3px radius, a 292px info rail, 36px table header, 40px rows).
const proCSS = `
.app.px{display:grid;grid-template-columns:minmax(0,1fr);grid-template-rows:auto auto auto minmax(0,1fr);grid-template-areas:"ban" "top" "side" "main";align-content:start;background:var(--px-page);font-size:var(--t-sm);line-height:1.43}
.px{--ok-t:var(--field);--warn-t:var(--field);--bad-t:var(--field);--inf-t:var(--field);--ok-x:var(--text);--warn-x:var(--text);--bad-x:var(--text);--inf-x:var(--text)}
@supports(color:color-mix(in oklab,red,red)){.px{--ok-t:color-mix(in oklab,var(--ok) 16%,var(--px-card));--warn-t:color-mix(in oklab,var(--warn) 16%,var(--px-card));--bad-t:color-mix(in oklab,var(--bad) 16%,var(--px-card));--inf-t:color-mix(in oklab,var(--info) 16%,var(--px-card));--ok-x:color-mix(in oklab,var(--ok) 72%,var(--text));--warn-x:color-mix(in oklab,var(--warn) 72%,var(--text));--bad-x:color-mix(in oklab,var(--bad) 72%,var(--text));--inf-x:color-mix(in oklab,var(--info) 72%,var(--text))}}
.px .ic{width:1rem;height:1rem;flex:none}
.px kbd{display:inline-grid;place-items:center;min-width:1.25rem;height:1.25rem;padding:0 var(--s1);border:1px solid var(--px-line2);border-radius:var(--r-sm);color:var(--muted);font-family:var(--font);font-size:var(--t-xs)}
.px-av{display:inline-grid;place-items:center;flex:none;width:2rem;height:2rem;border-radius:50%;background:var(--px-sel);color:var(--text);font-style:normal;font-size:var(--t-sm);font-weight:500}
.px-av.sm{width:1.25rem;height:1.25rem;background:linear-gradient(135deg,var(--primary),var(--secondary))}
.px-top{grid-area:top;position:sticky;top:0;z-index:6;display:flex;align-items:center;gap:var(--s3);min-height:3.5rem;padding:var(--s2) var(--s4);background:var(--px-page);border-bottom:1px solid var(--px-line)}
.px-crumb{display:inline-flex;align-items:center;gap:var(--s2);min-width:0;font-weight:500;line-height:1.25}
.px-crumb .ic{color:var(--muted)}
.px-ttl{display:none;font-weight:500}
.px-top .px-cta{margin-left:auto}
.px .btn{height:2rem;padding:0 var(--s3);border-radius:var(--r-sm);background:var(--text);color:var(--bg);font-size:var(--t-sm);font-weight:500}
.px .btn:hover{filter:none;background:color-mix(in oklab,var(--text) 86%,var(--bg))}
.px .btn .ic{width:1rem;height:1rem}
.px .btn.lg{height:2.5rem;font-size:var(--t-sm)}
.px-side.tb{display:none}
.px-side .ct{margin-left:var(--s2);color:var(--muted);font-size:var(--t-xs);font-weight:400}
.px-main{grid-area:main;min-width:0;padding:var(--s4) var(--s4) calc(var(--s8) + var(--s5))}
.px .px-page{max-width:none;margin:0;gap:var(--s5)}
.px-ph{display:flex;flex-wrap:wrap;align-items:flex-start;justify-content:space-between;gap:var(--s3) var(--s5)}
.px-ph>div:first-child{flex:1 1 16rem;min-width:0}
.px-tt{display:flex;flex-wrap:wrap;align-items:center;gap:var(--s2) var(--s3)}
.px-ph h1{font-size:var(--t-xl);font-weight:600;line-height:1.33;letter-spacing:-.02em}
.px-chip{display:inline-flex;align-items:center;height:1.5rem;padding:0 var(--s2);border:1px solid var(--px-line2);border-radius:999px;color:var(--muted);font-size:var(--t-xs);font-weight:500}
.px-ph .sub{max-width:var(--measure);margin:var(--s1) 0 0;color:var(--muted);font-size:var(--t-sm);line-height:1.5}
.px-ph .sub b{color:var(--text);font-weight:500}
.px-ph-a{display:flex;flex:none;align-items:center;gap:var(--s2)}
.px-ib{display:inline-grid;place-items:center;flex:none;width:2.25rem;height:2.25rem;border:1px solid var(--px-line);border-radius:var(--r-sm);background:var(--px-card);color:var(--text)}
.px-ib:hover{background:var(--px-hov)}
.px-btn{display:inline-flex;align-items:center;justify-content:center;height:2rem;padding:0 var(--s3);border:1px solid var(--px-line2);border-radius:var(--r-sm);background:var(--px-card);color:var(--text);font-size:var(--t-sm);font-weight:500}
.px-btn:hover{background:var(--px-hov)}
.px-card{min-width:0;border:1px solid var(--px-line);border-radius:var(--r-sm);background:var(--px-card)}
.px-pad{padding:var(--s4)}
.px-sec{display:flex;flex-direction:column;gap:var(--s3);min-width:0}
.px-sec>h2{padding:0 var(--s1);font-size:var(--t-sm);font-weight:500;line-height:1.43}
.px-tool{display:flex;align-items:center;gap:var(--s2)}
.px-search{display:flex;flex:1;align-items:center;gap:var(--s2);min-width:0;height:2.25rem;padding:0 var(--s2) 0 var(--s3);border:1px solid var(--px-line);border-radius:var(--r-sm);background:var(--px-card);color:var(--muted)}
.px-search span{flex:1;min-width:0}
.px-seg{display:inline-flex;flex:none;padding:var(--s1);border:1px solid var(--px-line);border-radius:var(--r-sm);background:var(--px-card)}
.px-seg button{display:grid;place-items:center;width:2rem;height:1.75rem;border-radius:var(--r-sm);color:var(--muted)}
.px-seg button.on{background:var(--px-sel);color:var(--text)}
.px-home{display:grid;grid-template-columns:minmax(0,1fr);gap:var(--s5);align-items:start}
.px-lc{display:flex;flex-direction:column;gap:var(--s5);min-width:0}
@container (min-width:58rem){.px-home{grid-template-columns:minmax(0,22rem) minmax(0,1fr)}}
.px-uh{display:flex;align-items:center;justify-content:space-between;gap:var(--s3);padding:var(--s2) var(--s3) var(--s2) var(--s4);border-bottom:1px solid var(--px-line);color:var(--muted)}
.px-uh>span:first-child{display:inline-flex;align-items:center;gap:var(--s2)}
.px-ur{list-style:none;padding:var(--s3) 0}
.px-ur li{position:relative;display:flex;align-items:center;gap:var(--s3);min-height:2rem;padding:0 var(--s4)}
.px-ur b{flex:1;min-width:0;font-weight:400}
.px-ur .v{flex:none;font-family:var(--font);white-space:nowrap}
.px-ur .v{color:var(--muted)}
.px-ur .v em{color:var(--text);font-style:normal}
.px-ur .rk{min-height:2rem;margin:0 var(--s2);padding:0 var(--s2);overflow:hidden}
.px-ur .rk .rkb{position:absolute;inset:var(--s1) auto var(--s1) 0;border-radius:var(--r-sm);background:var(--p-t,var(--px-sel))}
.px-ur .rk b,.px-ur .rk .v{position:relative}
.pxr{flex:none;width:1rem;height:1rem}
.pxr.lg{width:2rem;height:2rem}
.pxr circle{fill:none;stroke-width:3}
.pxr .t{stroke:var(--px-line2)}
.pxr .v{stroke:var(--primary);stroke-linecap:round}
.pxr.warn .v{stroke:var(--warn)}
.pxr.full .v{stroke:var(--ok)}
.pxr.over .v{stroke:var(--bad)}
.px-al{display:flex;flex-direction:column;align-items:center;gap:var(--s3);padding:var(--s5) var(--s4);color:var(--muted);text-align:center}
.px-al p{max-width:22rem;text-wrap:balance}
.px-tile{display:inline-grid;place-items:center;flex:none;width:2rem;height:2rem;border:1px solid var(--px-line2);border-radius:var(--r-sm);background:var(--px-card);color:var(--text);font-weight:500}
.px-tile .ni,.px-tile .ic{width:1rem;height:1rem}
.px-cards{list-style:none;display:grid;grid-template-columns:repeat(auto-fill,minmax(min(100%,18rem),1fr));gap:var(--s3)}
.px-c{display:flex;flex-direction:column;gap:var(--s3);min-width:0;padding:var(--s4);border:1px solid var(--px-line);border-radius:var(--r-sm);background:var(--px-card)}
.px-c:hover{border-color:var(--px-line2)}
.px-c-h{display:flex;align-items:flex-start;gap:var(--s3)}
.px-c-h>div{flex:1;min-width:0}
.px-c b{display:block;font-weight:500}
.px-c small{display:block;margin-top:0;color:var(--muted);font-size:var(--t-sm)}
.px-c-v{display:flex;flex-wrap:wrap;align-items:baseline;gap:0 var(--s2);font-family:var(--font)}
.px-c-v strong{font-weight:500}
.px-c-v span{color:var(--muted)}
.px-c .bar{height:3px;margin:0;border-radius:999px;background:var(--px-line2)}
.px-c .bar i{border-radius:999px;background:var(--primary)}
.px .bar i.warn{background:var(--warn)}
.px .bar i.full{background:var(--ok)}
.px .bar i.over{background:var(--bad)}
.px-c-f{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:var(--s1) var(--s2);margin-top:auto;color:var(--muted)}
.pxp{display:inline-flex;align-items:center;gap:var(--s1);min-height:1.5rem;padding:0 var(--s2);border-radius:999px;background:var(--px-sel);color:var(--text);font-size:var(--t-xs);font-weight:500;line-height:1.3;white-space:nowrap;font-variant-numeric:tabular-nums}
.pxp i{width:.375rem;height:.375rem;margin-right:var(--s1);border-radius:50%;background:currentcolor;opacity:.8}
.pxs{display:inline-flex;align-items:center;gap:var(--s2);color:var(--text);font-weight:500;white-space:nowrap}
.pxs i{width:.5rem;height:.5rem;border-radius:50%;background:var(--muted)}
.pxs.ok i{background:var(--ok)}
.pxs.info i{background:var(--info)}
.pxp.ok{background:var(--ok-t);color:var(--ok-x)}
.pxp.warn{background:var(--warn-t);color:var(--warn-x)}
.pxp.bad{background:var(--bad-t);color:var(--bad-x)}
.pxp.info{background:var(--inf-t);color:var(--inf-x)}
.pxp:not(.ok):not(.warn):not(.bad):not(.info) i{display:none}
.px-kpi{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));border-bottom:1px solid var(--px-line)}
.px-kpi>div{display:flex;flex-direction:column;gap:var(--s1);min-width:0;padding:var(--s3) var(--s4);border-right:1px solid var(--px-line)}
.px-kpi>div:first-child{box-shadow:inset 0 -2px 0 var(--text)}
.px-kpi>div:last-child{border-right:0}
.px-kpi .lbl{color:var(--muted);font-size:var(--t-sm)}
.px-kpi p{display:flex;flex-wrap:wrap;align-items:center;gap:var(--s1) var(--s2)}
.px-kpi strong{font-family:var(--font);font-size:var(--t-xl);font-weight:500;line-height:1.2;letter-spacing:-.02em}
@container (min-width:48rem){.px-kpi strong{font-size:var(--t-title)}}
.px-ch{display:grid;grid-template-columns:3rem minmax(0,1fr);gap:0 var(--s2);padding:var(--s5) var(--s4) var(--s2)}
.px-yl{position:relative}
.px-yl span{position:absolute;right:0;transform:translateY(-50%);color:var(--muted);font-size:var(--t-xs);line-height:1}
.px-plot{position:relative;height:clamp(10rem,22vw,15rem)}
.px-plot svg{position:absolute;inset:0;width:100%;height:100%;overflow:visible}
.px-plot .g{stroke:var(--px-line);stroke-width:1;vector-effect:non-scaling-stroke}
.px-plot .ln,.px-plot .lim{fill:none;vector-effect:non-scaling-stroke}
.px-plot .ln{stroke:var(--primary);stroke-width:1.5;stroke-linejoin:round}
.px-plot .lim{stroke:var(--muted);stroke-width:1.25;stroke-dasharray:4 4}
.px-plot .s0{stop-color:var(--primary);stop-opacity:.22}
.px-plot .s1{stop-color:var(--primary);stop-opacity:0}
.px-plot i{position:absolute;width:.5rem;height:.5rem;transform:translate(-50%,-50%);border-radius:50%;background:var(--px-card);box-shadow:0 0 0 1.5px var(--primary)}
.px-plot i.bad{box-shadow:0 0 0 1.5px var(--bad)}
.px-xl{grid-column:2;display:flex;gap:var(--s1)}
.px-xl span{flex:1;min-width:0;padding-top:var(--s2);color:var(--muted);font-size:var(--t-xs);line-height:1.3;text-align:center;overflow-wrap:anywhere}
@container (max-width:40rem){.px-xl span:not(.k){visibility:hidden}.px-xl span.k{overflow:visible;white-space:nowrap}.px-ch{grid-template-columns:2.5rem minmax(0,1fr);padding-inline:var(--s3)}}
.px-lg{grid-column:1/-1;display:flex;gap:var(--s4);padding:var(--s2) var(--s4) var(--s4);color:var(--muted);font-size:var(--t-xs)}
.px-lg span{display:inline-flex;align-items:center;gap:var(--s2)}
.px-lg span::before{content:"";width:1rem;height:0;border-top:2px solid var(--primary)}
.px-lg .l::before{border-top:2px dashed var(--muted)}
.px-act{list-style:none}
.px-act li{display:flex;align-items:center;gap:var(--s3);min-height:3.5rem;padding:var(--s2) var(--s4);border-top:1px solid var(--px-line)}
.px-act li:first-child{border-top:0}
.px-act li>div{flex:1;min-width:0}
.px-act b{display:block;font-weight:500}
.px-act small{display:block;color:var(--muted)}
.px-chips{display:flex;flex-wrap:wrap;gap:var(--s2)}
.px-fc{display:inline-flex;align-items:center;gap:var(--s2);height:2rem;padding:0 var(--s3);border:1px dashed var(--px-line2);border-radius:999px;color:var(--muted)}
.px-fc b{color:var(--text);font-weight:500}
.px-fc.on{border-style:solid;background:var(--px-card);color:var(--text);font-weight:500}
.px-tw{min-width:0;overflow:hidden;border:1px solid var(--px-line);border-radius:var(--r-sm);background:var(--px-card)}
.px-tbl{width:100%;border-collapse:collapse;text-align:left}
.px-tbl thead{position:absolute;width:1px;height:1px;overflow:hidden;clip:rect(0 0 0 0)}
.px-tbl td{height:3rem;padding:var(--s2) var(--s3);border-top:1px solid var(--px-line);vertical-align:middle}
.px-tbl tr:first-child td{border-top:0}
.px-tbl tbody tr:hover{background:var(--px-hov)}
.px-tbl td.nm{width:50%}
.px-tbl .nm b{display:block;font-weight:500}
.px-tbl .nm small{display:block;color:var(--muted);font-size:var(--t-sm)}
.px-tbl td:not(.nm){color:var(--muted)}
.px-tbl td.st{color:var(--text)}
.px:not([data-pro=neon]) .px-tbl td:last-child:not(.nm){text-align:right}
.px-tbl td .bar{height:3px;margin:var(--s1) 0 0;border-radius:999px;background:var(--px-line2)}
.px-tbl td .bar i{border-radius:999px;background:var(--primary)}
.px-tbl .nmw{display:flex;align-items:center;gap:var(--s3)}
.px-cols{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,13rem),1fr));gap:var(--s3);align-items:start}
.px-col{padding:var(--s2);border:1px solid var(--px-line);border-radius:var(--r-sm);background:var(--px-card)}
.px-col h3{display:flex;align-items:center;justify-content:space-between;gap:var(--s2);min-height:2.25rem;padding:0 var(--s2);font-size:var(--t-sm);font-weight:500}
.px-col .n{min-width:1.5rem;padding:0 var(--s2);border-radius:999px;background:var(--px-sel);color:var(--muted);font-size:var(--t-xs);text-align:center}
.px-col ul{list-style:none;display:flex;flex-direction:column;gap:var(--s2)}
.px-col .px-c{padding:var(--s3);background:var(--px-page)}
.px-form{padding:var(--s4)}
.px .form{gap:var(--s4)}
.px .fld .lbl{color:var(--text);font-weight:500}
.px .inp{min-height:2.25rem;border-color:var(--px-line2);border-radius:var(--r-sm);background:var(--px-page)}
.px .tall .inp{min-height:7rem}
.px .rows{border-top:0}
.px .set .row{align-items:center;min-height:3rem;padding:var(--s3) var(--s4)}
.px .set .row:last-child{border-bottom:0}
.px .set .row:hover{background:var(--px-hov)}
.px .rt b{font-weight:500}
.px .sw{border-color:var(--px-line2);background:var(--px-sel)}
.px .sw.on{border-color:var(--text);background:var(--text)}
.px .sw.on::after{background:var(--bg)}
.px .cal{grid-template-columns:3.25rem minmax(0,1fr)}
.px .day{background-image:repeating-linear-gradient(to bottom,var(--px-line) 0 1px,transparent 1px var(--hh))}
.px .slot{border-radius:var(--r-sm);background:var(--px-sel);box-shadow:inset 2px 0 0 var(--primary)}
.px .slot.s-bad{box-shadow:inset 2px 0 0 var(--bad)}
.px .slot.s-done{box-shadow:inset 2px 0 0 var(--ok)}
.px .agenda{border-top:0}
.px .detail{gap:var(--s5)}
.px .prose{font-size:var(--t-lg);line-height:1.5}
.px .thread{padding:var(--s4);border:1px solid var(--px-line);border-radius:var(--r-sm);background:var(--px-card)}
.px .thread .row{padding:var(--s3) 0}
.px .compose{border-color:var(--px-line);color:var(--muted)}
.px .av{background:var(--px-sel)}
.px-two{display:grid;grid-template-columns:minmax(0,1fr);gap:var(--s5);align-items:start}
.px-mc{display:flex;flex-direction:column;gap:var(--s4);min-width:0}
@container (min-width:56rem){.px-two{grid-template-columns:minmax(0,1fr) 18.25rem}}
.px-info{padding:var(--s4)}
.px-ih{display:flex;align-items:center;gap:var(--s3);margin-bottom:var(--s3)}
.px-ih h2{font-size:var(--t-sm);font-weight:600}
.px-info p{color:var(--muted)}
.px-info .px-lede{color:var(--text);font-size:var(--t-lg);line-height:1.5}
.px-tl{display:flex;flex:none;flex-wrap:wrap;align-items:center;justify-content:flex-end;gap:var(--s2);max-width:50%;color:var(--muted)}
.px-mt{color:var(--muted);white-space:nowrap}
.px .compose{display:flex;align-items:center;gap:var(--s3);padding:var(--s2) var(--s3);border:1px solid var(--px-line);border-radius:var(--r-sm);background:var(--px-card)}
.px .acts{display:flex}
.px-info .bar{height:4px;margin:var(--s3) 0 0;border-radius:999px;background:var(--px-line2)}
.px-info .bar i{border-radius:999px;background:var(--primary)}
.px-ct{padding:var(--s4) var(--s4) 0;font-size:var(--t-md);font-weight:500}
.px-rail{border-top:1px solid var(--px-line);min-width:0}
.px-rail section{padding:var(--s3) var(--s3);border-bottom:1px solid var(--px-line)}
.px-rail h3{margin-bottom:var(--s3);font-size:var(--t-sm);font-weight:500}
.px-rail dl>div{display:flex;gap:var(--s3);padding:var(--s1) 0;font-size:var(--t-xs)}
.px-rail dt{flex:none;width:6.5rem;color:var(--muted);font-weight:500}
.px-rail dd{min-width:0;color:var(--muted)}
.px-rail dd{overflow-wrap:anywhere}
@media(min-width:48rem){.px-rail{border:1px solid var(--px-line);border-radius:var(--r-sm)}}
.px-banner{grid-area:ban;display:flex;flex-wrap:wrap;align-items:center;justify-content:center;gap:var(--s2) var(--s4);padding:var(--s3) var(--s4);background:#ffd69d;color:#1c1c1c;font-size:var(--t-sm)}
.px-bp{display:inline-flex;align-items:center;height:1.25rem;padding:0 var(--s2);border:1px solid #df910c;border-radius:999px;background:#7d5319;color:#ffffff;font-size:var(--t-xs);font-weight:500}
@container (max-width:40rem){
.px-tbl,.px-tbl tbody,.px-tbl tr,.px-tbl td{display:block}
.px-tbl tr{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:var(--s1) var(--s3);align-items:center;padding:var(--s3) var(--s4);border-top:1px solid var(--px-line)}
.px-tbl tr:first-child{border-top:0}
.px-tbl td{height:auto;padding:0;border:0}
.px-tbl td.nm{grid-column:1/-1;width:auto}
.px-tbl td[data-l]::before{content:attr(data-l) " ";color:var(--muted);font-size:var(--t-xs)}
.px-tbl td.st::before,.px-tbl td[data-l=Details]::before{display:none}
.px-tbl td .bar{display:none}
.px:not([data-pro=neon]) .px-tw{display:flex;flex-direction:column;gap:var(--s2);border:0;background:none}
.px:not([data-pro=neon]) .px-tbl tr{border:1px solid var(--px-line);border-radius:var(--r-sm);background:var(--px-card)}
.px:not([data-pro=neon]) .px-tbl tr:first-child{border-top:1px solid var(--px-line)}
}
@media(min-width:64rem){
.app.px{grid-template-columns:16rem minmax(0,1fr);grid-template-rows:auto 3.5rem minmax(0,1fr);grid-template-areas:"ban ban" "side top" "side main"}
.px-ttl{position:absolute;left:50%;display:block;transform:translateX(-50%)}
.px-side.tb{grid-area:side;position:sticky;top:0;z-index:5;display:flex;flex-direction:column;align-items:stretch;gap:0;height:100vh;padding:0 var(--s2) var(--s3);overflow:hidden auto;border:0;border-right:1px solid var(--px-line);background:var(--px-page);mask:none;animation:none}
.px-side.tb .px-team,.px-side.tb .px-find,.px-side.tb .px-foot,.px-side.tb .rk{display:flex}
.px-side.tb .ni{display:block}
.px-side.tb nav{flex-direction:column;flex:0 0 auto;gap:1px;padding:var(--s2) 0}
.px-side.tb nav a{height:2.25rem;gap:var(--s3);padding:0 var(--s3);border-radius:var(--r-sm)}
.px-side.tb nav a:hover{background:var(--px-hov);color:var(--text)}
.px-side.tb nav a.on{background:var(--px-sel);color:var(--text)}
.px-side.tb nav a.on::after{display:none}
.px-side .ni{width:1rem;height:1rem;color:inherit}
.px-side .nl{flex:1;min-width:0}
.px-side .ct{min-width:1.25rem;padding:0 var(--s1);border-radius:999px;background:var(--px-sel);text-align:center}
.px-side .gap{display:block;height:1px;margin:var(--s2) var(--s3);background:var(--px-line)}
.px-team{align-items:center;gap:var(--s2);height:3.5rem;padding:0 var(--s2);font-weight:500}
.px-team .ic{margin-left:auto;color:var(--muted)}
.px-tn{line-height:1.25}
.px-plan{display:inline-flex;align-items:center;height:1.25rem;padding:0 var(--s2);border-radius:999px;background:var(--px-sel);font-size:var(--t-xs);font-weight:500}
.px-find{align-items:center;gap:var(--s2);height:2.25rem;margin-bottom:var(--s1);padding:0 var(--s2) 0 var(--s3);border:1px solid var(--px-line);border-radius:var(--r-sm);background:var(--px-card);color:var(--muted)}
.px-find span{flex:1}
.px-side .rk{align-items:baseline;justify-content:space-between;gap:var(--s2);margin:var(--s3) var(--s1) 0;padding:var(--s3);border:1px solid var(--px-line);border-radius:var(--r-sm);background:var(--px-card);color:var(--muted);font-size:var(--t-xs)}
.px-side .rk b{color:var(--text);font-weight:500}
.px-foot{align-items:center;gap:var(--s2);margin-top:auto;padding:var(--s3) var(--s2) 0}
.px-fn{flex:1;min-width:0}
.px-rb{position:relative;display:inline-grid;place-items:center;width:1.5rem;height:1.5rem;border:1px solid var(--px-line2);border-radius:50%;background:var(--px-card);color:var(--muted)}
.px-rb.dot::after{content:"";position:absolute;top:-1px;right:-1px;width:.5rem;height:.5rem;border-radius:50%;background:var(--info)}
.px-main{padding:var(--s5) var(--s5) var(--s7)}
}
.px-pill{position:fixed;left:50%;bottom:var(--s4);z-index:7;display:flex;align-items:center;gap:var(--s1);padding:var(--s1);transform:translateX(-50%);border:1px solid var(--px-line2);border-radius:999px;background:var(--px-card);box-shadow:0 .5rem 1.5rem rgba(0,0,0,.35)}
.px-pf{display:inline-flex;align-items:center;gap:var(--s2);height:2.5rem;padding:0 var(--s4) 0 var(--s3);color:var(--muted)}
.px-pill button{display:grid;place-items:center;width:2.5rem;height:2.5rem;border-radius:50%;color:var(--text)}
.px-pill button:hover{background:var(--px-sel)}
.px-pop{position:fixed;inset:auto var(--s3) 5rem var(--s3);width:auto;max-height:calc(100dvh - 8rem);margin:0;padding:var(--s2);overflow:auto;border:1px solid var(--px-line2);border-radius:var(--r);background:var(--px-card);color:var(--text);box-shadow:0 1rem 2.5rem rgba(0,0,0,.45)}
.px-pop:not(:popover-open){display:none}
.px-pop::backdrop{background:rgba(0,0,0,.5)}
.px-pt{display:flex;align-items:center;gap:var(--s2);padding:var(--s2) var(--s3);font-weight:500}
.px-pop nav{display:flex;flex-direction:column;gap:1px}
.px-pop nav a{display:flex;align-items:center;gap:var(--s3);min-height:3rem;padding:0 var(--s3);border-radius:var(--r-sm);color:var(--muted);font-size:var(--t-md);font-weight:500}
.px-pop nav a.on{background:var(--px-sel);color:var(--text)}
.px-pop nav .ni{width:1.25rem;height:1.25rem}
.px-pop nav .nl{flex:1}
.px-pop nav .ct{color:var(--muted);font-size:var(--t-sm);font-weight:400}
.px-pop nav .gap{display:block;height:1px;margin:var(--s2) var(--s3);background:var(--px-line)}
.px-ham{display:inline-grid;place-items:center;flex:none;width:2.25rem;height:2.25rem;border:1px solid var(--px-line2);border-radius:var(--r-sm);color:var(--text)}
@media(min-width:64rem){.px-pill,.px-pop,.px-ham{display:none!important}}
.px[data-pro=neon] .px-pop{inset:0 auto 0 0;width:min(20rem,80vw);max-height:none;height:100%;border-width:0 1px 0 0;border-radius:0;background:var(--px-chrome)}
.px[data-pro=neon]{background:var(--px-chrome)}
.px[data-pro=neon] .px-main{margin:0 var(--s2) var(--s2);border-radius:var(--r-sm);background:var(--px-page)}
.px[data-pro=neon] .px-top{display:flex;justify-content:space-between;background:var(--px-chrome);border-bottom:0}
.px-logo{display:inline-flex;align-items:center;gap:var(--s2);font-weight:600;letter-spacing:-.01em}
.px-mk{display:inline-grid;place-items:center;width:1.5rem;height:1.5rem;border:2px solid var(--primary);border-radius:var(--r-sm);color:var(--text);font-size:var(--t-xs);font-style:normal;font-weight:700}
.px-gs{display:none}
.px-un,.px-ud{display:none}
.px-sb{display:inline-grid;place-items:center;width:2rem;height:2rem}
.px-gs{align-items:center;gap:var(--s2);width:17rem;height:2rem;padding:0 var(--s2) 0 var(--s3);border:1px solid var(--px-line2);border-radius:2px;background:var(--px-page);color:var(--muted)}
.px-gs span{flex:1}
.px-user{display:inline-flex;align-items:center;gap:var(--s2);font-weight:600}
@media(min-width:48rem){.px[data-pro=neon] .px-gs,.px[data-pro=neon] .px-un,.px[data-pro=neon] .px-ud{display:inline-flex}.px-sb{display:none}.px[data-pro=neon] .px-top{display:grid;grid-template-columns:1fr auto 1fr}.px[data-pro=neon] .px-user{justify-self:end}}
.px[data-pro=neon] .px-ph h1{font-size:var(--t-xl)}
.px-bc{display:flex;flex-wrap:wrap;align-items:center;gap:var(--s2);margin-top:var(--s2);color:var(--muted)}
.px-bc a{color:var(--text);font-weight:500;text-decoration:underline}
.px[data-pro=neon] .px-card,.px[data-pro=neon] .px-tw{border-radius:2px}
.px[data-pro=neon] .px-tbl thead{position:static;width:auto;height:auto;overflow:visible;clip:auto}
.px[data-pro=neon] .px-tbl th{height:2.25rem;padding:0 var(--s3);background:var(--px-chrome);color:var(--muted);font-weight:600}
.px[data-pro=neon] .px-tbl td{height:2.5rem}
.px[data-pro=neon] .px-tbl td.nm{width:auto}
@container (max-width:40rem){.px[data-pro=neon] .px-tbl thead{position:absolute;width:1px;height:1px;overflow:hidden;clip:rect(0 0 0 0)}}
.px-sel,.px-conn{display:none}
@media(min-width:64rem){
.px[data-pro=neon]{grid-template-columns:13.75rem minmax(0,1fr);grid-template-rows:auto 3.5rem minmax(0,1fr);grid-template-areas:"ban ban" "top top" "side main"}
.px[data-pro=neon] .px-side.tb{top:3.5rem;height:calc(100vh - 3.5rem);padding:var(--s2) var(--s3) 0;background:var(--px-chrome);border:0}
.px[data-pro=neon] .px-side.tb .px-sel{display:grid;grid-template-columns:minmax(0,1fr) auto;align-items:center;column-gap:var(--s2);min-height:3.5rem;padding:var(--s2) var(--s3);border:1px solid var(--px-line2);border-radius:2px;background:var(--px-page);line-height:1.3}
.px-sel .px-s1{display:block;color:var(--muted);font-size:var(--t-xs)}
.px-sel>.ic{grid-column:2;grid-row:1/3;color:var(--muted)}
.px-s1,.px-s2{grid-column:1;min-width:0}
.px-s2{display:flex;align-items:center;gap:var(--s2)}
.px-s2 b{font-weight:600}
.px[data-pro=neon] .px-side.tb .px-conn{display:inline-flex;align-items:center;justify-content:center;gap:var(--s2);height:2rem;margin:var(--s3) 0;border:1px solid var(--primary);border-radius:2px;background:color-mix(in oklab,var(--primary) 12%,transparent);color:var(--text);font-weight:600}
.px-conn .ic{color:var(--primary)}
.px[data-pro=neon] .px-side.tb nav a{height:2rem;font-weight:400;border-radius:2px}
.px[data-pro=neon] .px-side.tb nav a.on{font-weight:600}
.px[data-pro=neon] .px-side.tb nav a.on .ni{color:var(--primary)}
.px[data-pro=neon] .px-side.tb .px-foot{flex-direction:column;align-items:stretch;gap:0;margin:auto calc(-1 * var(--s3)) 0;padding:0;border-top:1px solid var(--px-line2)}
.px[data-pro=neon] .px-foot>span{display:flex;align-items:center;gap:var(--s3);height:2.5rem;padding:0 var(--s4);color:var(--muted)}
.px[data-pro=neon] .px-foot>span+span{border-top:1px solid var(--px-line2)}
.px[data-pro=neon] .px-main{margin:0 var(--s2) var(--s2) 0;border-radius:var(--r-sm)}
.px[data-pro=neon] .px-page{max-width:76rem;margin-inline:auto}
}
@media(min-width:48rem) and (max-width:63.99rem){.px[data-pro=neon] .px-top{padding:0 var(--s4)}}
@media(forced-colors:active){.pxp,.px-chip,.px-card,.px-c{border:1px solid CanvasText}.px-side.tb nav a.on{outline:2px solid Highlight}}
`
