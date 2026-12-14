package ui

// The stylesheets of the blog and portfolio flavours. Each flavour is measured from its site (design/mock-references/
// blog-portfolio.md), so the type sizes, radii and gaps below are the site's own and sit outside the shared scale: the
// whole sheet is wrapped in /*flavour:content*/ markers, which the shared scale test leaves out. Colour still comes only
// from the page's custom properties.

const blogStyle = `
/*flavour:content*/
.blog,.pf{overflow-wrap:break-word}
.blog{gap:var(--s8)}
.bh{display:flex;flex-direction:column;align-items:flex-start;gap:var(--s4);padding-top:var(--s6)}
.bh h1{max-width:none}
.btn.chip{background:var(--pillon);border-radius:var(--r-sm)}
.btn.chip:hover{filter:none;background:var(--line)}
.sq{display:grid;place-items:center;flex:none;width:1.75rem;height:1.75rem;border:1px solid var(--line);border-radius:.5rem;background:var(--pill);color:var(--text)}
.sq:hover{background:var(--pillon)}
.sq .ic{width:1.25rem;height:1.25rem}
.cards{display:grid;grid-template-columns:repeat(var(--c),minmax(0,1fr));gap:var(--s7) var(--s4)}
.story{display:flex;flex-direction:column;min-width:0}
.cards .pl{aspect-ratio:var(--ar)}
.story :is(h2,h3){font-family:var(--ui)}
.bf{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:var(--s3) var(--s6);padding-top:var(--s5);border-top:1px solid var(--line);color:var(--muted);font-size:var(--t-sm)}
.bf nav{display:flex;flex-wrap:wrap;gap:var(--s2) var(--s5)}
.bf a{padding-block:var(--s1)}
.bf a:hover{color:var(--text)}
@container (max-width:60rem){.cards{grid-template-columns:repeat(var(--cm),minmax(0,1fr))}}
@container (max-width:36rem){.cards{grid-template-columns:minmax(0,1fr)}.blog{gap:var(--s7)}}

.app:has(.bp){--pad:clamp(1rem,6.25vw,5rem)}
.app:has(.bp) .tb{height:5.25rem;padding-inline:max(var(--pad),calc(50% - 35rem));gap:var(--s4);align-items:center;border-bottom:0}
.app:has(.bp) .tb .brand i{display:none}
.app:has(.bp) .tb .brand{flex:0 1 auto;min-width:0}
.app:has(.bp) .tb .brand span{font-size:1.0625rem;font-weight:700;letter-spacing:.16em;text-transform:uppercase;white-space:normal}
.app:has(.bp) .tb nav{margin-inline:auto;gap:var(--s2)}
.app:has(.bp) .tb nav a{height:1.75rem;padding:0 1rem;border:1px solid var(--line);border-radius:999px;background:var(--pill);color:var(--text);font-size:.8125rem;font-weight:400}
.app:has(.bp) .tb nav a.on{background:var(--pillon);border-color:var(--line)}
.app:has(.bp) .tb nav a.on::after{display:none}
.tbi{gap:var(--s2);margin-left:0}
.app:has(.bp) .mn{padding:var(--s6) var(--pad) var(--s8)}
.bp{max-width:70rem;gap:0}
.bp .bh{display:block;padding-top:var(--s5)}
.bp .bh .eyb{display:block;margin-bottom:var(--s4);font-family:var(--mono);font-size:.6875rem;letter-spacing:.02em;text-transform:uppercase}
.bp .bh h1,.bp .bh .lede{display:inline;max-width:none;color:var(--text);font-family:ui-serif,Georgia,Cambria,"Times New Roman",serif;font-size:clamp(1.5rem,1.19rem + 1.5vw,2.4rem);font-weight:400;line-height:1.25;letter-spacing:-.01em;text-wrap:pretty}
.bp .bh h1{margin-right:.2em}
.bp .bh h1 b{font-family:var(--ui);font-weight:600}
.bp .bh h1.np::after{content:". "}
.tile-mk{display:inline-block;vertical-align:-.09em;width:1em;height:1em;margin:0 .12em;border-radius:.2em;background:var(--text)}
.tile-mk svg{display:block;width:100%;height:100%}.tile-mk g{stroke:var(--bg)}
.bp .acts-row{margin-top:var(--s4)}
.mr{display:flex;align-items:center;gap:.75rem;color:var(--muted);font-family:var(--ui);font-size:.8125rem;line-height:1.5;letter-spacing:.01em}
.more{display:grid;place-items:center;flex:none;width:2.25rem;height:1.125rem;border:1px solid var(--line);border-radius:999px;background:var(--pillon);color:var(--text)}
.dots{width:.75rem;height:.125rem;fill:currentColor}
.bp .fr{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,2.04fr);gap:1rem;margin-top:6rem}
.bp .fr .pl{grid-column:2;grid-row:1;aspect-ratio:12/7;border-radius:4px}
.bp .fr .ft{grid-column:1;grid-row:1;display:flex;flex-direction:column;align-items:flex-start;padding-top:3rem;border-top:1px solid var(--line);font-family:var(--ui)}
.bp .fr .mr{margin-bottom:.75rem}
.bp .fr h2{max-width:17rem;font-size:1.3rem;font-weight:700;line-height:1.25}
.bp .fr .deck{max-width:17rem;margin-top:1.5rem;color:var(--text);font-size:.9125rem;line-height:1.5}
.bp .fr .btn{margin-top:var(--s4)}
.bp .pg{display:flex;align-items:center;gap:var(--s4);margin-top:auto;padding-top:var(--s5)}
.cnt2{font-family:var(--mono);font-size:.6875rem;letter-spacing:.02em;color:var(--muted)}
.bp .idx{margin-top:7.5rem}
.bp .stat{display:flex;gap:.75rem;padding-bottom:1.5rem;border-bottom:1px solid var(--line);color:var(--muted);font-family:var(--mono);font-size:.8125rem;letter-spacing:.02em;text-transform:uppercase}
.bp .stat b{color:var(--text);font-weight:400}
.bp .tools{display:flex;flex-wrap:wrap;justify-content:flex-end;gap:.75rem;margin-top:1.5rem}
.ctl{display:inline-flex;align-items:center;justify-content:space-between;gap:.75rem;height:1.75rem;padding:0 .75rem 0 1rem;border:1px solid var(--line);border-radius:.5rem;background:var(--pill);color:var(--text);font-family:var(--ui);font-size:.8125rem;letter-spacing:.01em}
.ctl .ic{width:1.25rem;height:1.25rem}
.ctl.srch{width:17.75rem;color:var(--muted)}
.bp .cards{margin-top:4rem;gap:3.5rem 1rem}
.bp .story .mr{margin-bottom:.5rem}
.bp .cards .pl{border-radius:4px}
.bp .story :is(h2,h3){max-width:20ch;margin-top:var(--s4);font-size:1rem;font-weight:700;line-height:1.3;text-wrap:balance}
.bp[data-soft] .story :is(h2,h3),.bp[data-soft] .fr h2{font-weight:600}
.bp .story .deck{margin-top:var(--s2);color:var(--muted);font-family:var(--ui);font-size:var(--t-sm)}
.bp .bf{margin:var(--s8) calc(50% - 50vw) calc(var(--s8) * -1);padding:var(--s8) max(var(--pad),calc(50vw - 35rem));align-items:flex-start;border-top:0;background:var(--qd);color:var(--fm)}
.bp .bf>span{color:var(--ql);font-weight:600}
.bp .bf a:hover{color:var(--ql)}
@container (max-width:48rem){.bp .fr{grid-template-columns:minmax(0,1fr);margin-top:var(--s7)}.bp .fr .pl,.bp .fr .ft{grid-column:1;grid-row:auto}.bp .fr .ft{order:2;padding-top:var(--s5);border-top:0}.bp .idx{margin-top:var(--s7)}.bp .pg{margin-top:var(--s4);padding-top:0}.bp .tools{justify-content:flex-start}.ctl.srch{width:100%}}
@container (max-width:36rem){.bp .cards{margin-top:var(--s6);row-gap:var(--s7)}.bp .story :is(h2,h3){max-width:none}}
@media(max-width:40rem){.app:has(.bp) .tb{flex-wrap:wrap;height:auto;padding-block:var(--s3) var(--s2);overflow:visible}.app:has(.bp) .tb nav{order:3;flex:1 0 100%;margin-inline:0;overflow-x:auto;padding-bottom:var(--s1)}.app:has(.bp) .tb .brand{margin-right:auto}}

.app:has(.bl) .tb{height:4.5rem;padding-inline:max(var(--gutter),calc(50% - 38rem));border-bottom:1px solid var(--line)}
.app:has(.bl) .tb nav{margin-left:auto}
.app:has(.bl) .tb nav a{font-size:.8125rem;font-weight:400}
.app:has(.bl) .tb nav a.on::after{display:none}
.app:has(.bl) .mn{padding-inline:max(var(--gutter),calc(50% - 37.25rem))}
.bl{max-width:none}
.bl .bh{gap:var(--s2);padding-top:var(--s7)}
.bl .bh h1{font-size:3rem;font-weight:500;line-height:1;letter-spacing:-.022em}
.bl .bh .lede{font-size:var(--t-md)}
.bl .tabs{display:flex;align-items:center;gap:var(--s4);width:100%;min-height:2.5rem;margin-top:var(--s2);overflow-x:auto;color:var(--muted);white-space:nowrap}
.bl .tab.on{color:var(--text)}
.bl .rss{display:inline-flex;margin-left:auto}
.bl .btn.rss{height:1.75rem;gap:.375rem;font-size:.8125rem}
.bl .cards{gap:4rem}
.bl .story{position:relative}
.bl .story .pl{aspect-ratio:16/9;border:1px solid var(--line);border-radius:5px;background:var(--field)}
.bl .story :is(h2,h3){margin-top:var(--s5);font-size:1.25rem;font-weight:500;line-height:1.33;letter-spacing:-.012em}
.bl .story .deck{margin-top:var(--s2);color:var(--muted);font-size:.9375rem;line-height:1.6}
.bl .story .stamp{margin-top:auto;padding-top:var(--s5);color:var(--muted);font-size:.8125rem}
.bl .story.dw::before{content:"";position:absolute;top:0;bottom:0;left:-2rem;width:1px;background:var(--line)}
.bl .arc{overflow-x:clip}
.bl .arc h2{margin-bottom:var(--s6);font-size:2.5rem;font-weight:500;line-height:1.1;letter-spacing:-.022em;color:var(--text)}
.bl .tl{list-style:none;display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:var(--s7) 4rem}
.bl .tl li{position:relative;display:flex;flex-direction:column;gap:var(--s2);padding-top:var(--s8)}
.bl .tl li::before{content:"";position:absolute;top:.4375rem;left:0;right:-4rem;height:1px;background:var(--line)}
.bl .tl .dot{position:absolute;top:0;left:0;display:grid;place-items:center;width:.875rem;height:.875rem;border:1px solid var(--line);border-radius:50%;background:var(--field)}
.bl .tl .dot::after{content:"";width:.25rem;height:.25rem;border-radius:50%;background:var(--muted)}
.bl .tl li:first-child .dot::after{background:var(--primary)}
.bl .tl b{font-size:var(--t-sm);font-weight:500}
.bl .tl .deck{color:var(--muted);font-size:.9375rem;line-height:1.6}
.bl .tl .meta{max-width:none;font-size:var(--t-xs);text-align:left}
@container (max-width:60rem){.bl .cards{gap:var(--s7)}.bl .story.dw::before{display:none}.bl .story.dm::before{content:"";display:block;position:absolute;top:0;bottom:0;left:calc(var(--s7) / -2);width:1px;background:var(--line)}.bl .tl{grid-template-columns:repeat(2,minmax(0,1fr))}}
@container (max-width:36rem){.bl .story.dm::before{display:none}.bl .tl{grid-template-columns:minmax(0,1fr)}.bl .tl li::before{right:0}}

.bc .bh h1{font-size:var(--t-display);font-weight:400;line-height:1.1;letter-spacing:-.02em;text-wrap:pretty}
.bc .bh .lede{max-width:none;color:var(--muted);font-size:var(--t-title);font-weight:300;line-height:1.4}
.bc .cards{gap:var(--s4)}
.bc .story{padding:var(--s5);border:1px solid var(--line);border-radius:var(--r);background:var(--surface)}
.bc .story .pl{aspect-ratio:1/1}
.bc .story :is(h2,h3){margin-top:var(--s3);font-size:var(--t-xl);font-weight:400;line-height:1.3}
.bc .story .deck{margin-top:var(--s2);color:var(--muted);font-size:var(--t-sm);line-height:1.5}
.bc .story .stamp{margin-top:auto;padding-top:var(--s3);color:var(--muted);font-size:var(--t-sm)}

.art{gap:var(--s7)}
.ar{--ag:calc(var(--s7) + var(--s4));display:flex;flex-direction:column;gap:var(--ag)}
.ah{display:flex;flex-direction:column;align-items:center;gap:var(--s3);padding-top:var(--s6);text-align:center}
.ah h1{max-width:var(--measure);font-size:var(--t-title);line-height:1.15}
.ar .pl{width:100%;margin-inline:auto}
.copy{width:100%;margin-inline:auto}
.copy p{margin-top:calc(var(--s4) + var(--s1));font-size:var(--t-md);line-height:1.55;text-wrap:pretty}
.copy>:first-child{margin-top:0}
.copy .note{font-style:italic}
.copy h2{margin-top:var(--s7);margin-bottom:var(--s5);font-size:var(--t-xl);line-height:1.2}
.copy h2+p,.copy h2+.eyb{margin-top:0}
.copy .eyb{margin-top:calc(var(--s2) * -1);margin-bottom:var(--s3)}
.thr{width:100%;margin-inline:auto}
.thread.thr{padding-top:var(--s6);border-top:1px solid var(--line)}
.acts-row.thr{justify-content:flex-start}
.bp.art{gap:0}
.bp .toc{display:flex;align-items:center;gap:var(--s4);height:3.25rem;margin:calc(var(--s6) * -1) calc(50% - 50vw) var(--s7);padding-inline:max(var(--pad),calc(50vw - 35rem));border-block:1px solid var(--line);font-family:var(--ui);font-size:.8125rem}
.bp .toc .ic{width:1.25rem;height:1.25rem;margin-left:auto}
@media(min-width:40rem){.bp .toc{position:sticky;top:5.25rem;z-index:4;background:var(--bg)}}
.bp .ar{gap:var(--s7)}
.bp .ah{padding-top:var(--s5)}
.bp .ah h1{font-family:var(--ui);font-size:clamp(1.5rem,1.39rem + .72vw,2rem);font-weight:700;line-height:1.15;letter-spacing:-.01em}
.bp .ah .eyb{font-family:var(--mono);font-size:.6875rem;letter-spacing:.02em;text-transform:uppercase}
.bp .ar>.pl{max-width:57.4rem;aspect-ratio:16/9;border-radius:4px}
.bp .bdy{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,34em) minmax(0,1fr);column-gap:var(--s5)}
.bp .bdy .copy{grid-column:2;grid-row:1}
.bp .side{grid-column:3;grid-row:1;align-self:start;justify-self:end;width:min(100%,10.7rem);font-family:var(--ui);font-size:.8125rem}
.bp .side>div{padding:.75rem 0;border-top:1px solid var(--line)}
.bp .side dt{font-weight:600}
.bp .side dd{margin-top:.25rem;color:var(--muted)}
.bp .copy,.bp .thr{max-width:34em;font-family:ui-serif,Georgia,Cambria,"Times New Roman",serif}
.bp .copy p{margin-top:1.25rem;font-size:1.04rem;line-height:1.53}
.bp .copy h2{margin-top:var(--s7);margin-bottom:var(--s4);font-family:var(--ui);font-size:1.6rem;font-weight:700;line-height:1.2}
.bp .copy h2+p{margin-top:0}
.bp .fig{margin:var(--s7) -5.8rem}
.bp .fig .pl{aspect-ratio:200/110;border-radius:4px}
.bp .fig figcaption{display:flex;flex-wrap:wrap;gap:var(--s2) var(--s6);margin-top:var(--s3);color:var(--muted);font-family:var(--ui);font-size:.8125rem}
.bp.art .bf{margin-top:var(--s8)}
.bl .ar{--ag:var(--s7)}
.bl .ah{gap:var(--s4);padding-top:var(--s6)}
.bl .crumb{color:var(--muted);font-size:.8125rem;font-weight:500}
.bl .crumb i{margin-inline:.5rem;font-style:normal}
.bl .ah h1{max-width:56rem;font-size:3rem;font-weight:600;line-height:1.05;letter-spacing:-.022em}
.bl .ar>.pl{max-width:61rem;aspect-ratio:11/5;border:0;border-radius:1rem;background:none}
.bl .ar>.pl .o{stroke-width:.24}
.bl .by{margin-top:calc(var(--ag) * -1 + var(--s4));color:var(--muted);font-size:.9375rem;text-align:center}
.bl .copy,.bl .thr{max-width:39rem}
.bl .copy p{color:var(--body);font-size:1.0625rem;line-height:1.6}
.bl .copy h2{font-size:1.5rem;font-weight:600;line-height:1.33;letter-spacing:-.012em}
.bc .ah{align-items:flex-start;width:100%;max-width:34em;margin-inline:auto;text-align:start}
.bc .ah h1{max-width:none;font-size:var(--t-display);font-weight:600;line-height:1.1;letter-spacing:-.02em}
.bc .ar .pl{max-width:34em;aspect-ratio:3/2;border:1px solid var(--line);border-radius:var(--r);background:var(--surface)}
.bc .copy,.bc .thr{max-width:34em}
.bc .copy p{line-height:1.7}
.bc .copy h2{font-weight:400}
@container (max-width:60rem){.bp .fig{margin-inline:0}.bp .bdy{display:flex;flex-direction:column;gap:var(--s5)}.bp .side{order:-1;width:100%;max-width:34em;margin-inline:auto}.bp .side>div{display:flex;justify-content:space-between;gap:var(--s4)}.bp .side dd{margin-top:0}}
@container (max-width:36rem){.bp .ah{align-items:flex-start;text-align:left}.ah h1,.bc .ah h1{font-size:var(--t-title)}.bl .ah h1{font-size:2rem}.bp .toc{margin-top:calc(var(--s5) * -1)}}
/*end:content*/
`

var portfolioCSS = plateArtCSS + `
/*flavour:content*/
.pf{gap:var(--s7)}
.work .tile{min-width:0}
.tags{list-style:none;display:flex;flex-wrap:wrap;gap:var(--s2)}
.tags li{padding:.125rem .5rem;border-radius:4px;background:var(--field);color:var(--muted);font-size:.8125rem;line-height:1.5}
.facts{display:grid;grid-template-columns:repeat(var(--n),minmax(0,1fr));gap:var(--s5)}
.facts>div{display:flex;flex-direction:column;gap:var(--s1);padding-bottom:var(--s3);border-bottom:2px solid var(--primary)}
.facts dt{color:var(--muted);font-size:var(--t-md);font-weight:500;line-height:1.4}
.facts dd{font-size:var(--t-xl);font-weight:600;line-height:1.2;text-wrap:balance}
.facts.list{display:block;border-top:1px solid var(--line)}
.facts.list>div{flex-direction:row;align-items:baseline;justify-content:space-between;gap:var(--s4);padding:var(--s3) 0;border-bottom:1px solid var(--line)}
.facts.list dd{font-size:var(--t-md);font-weight:500;text-align:right}
@container (max-width:60rem){.facts:not(.list){grid-template-columns:repeat(var(--nm),minmax(0,1fr))}}
@container (max-width:36rem){.facts:not(.list){grid-template-columns:minmax(0,1fr)}}

.app:has(.ps) .tb{position:relative;height:3.75rem;padding-inline:1.5rem;gap:var(--s5);border-bottom:0;background:var(--bg)}
.app:has(.ps) .tb .brand i{display:none}
.app:has(.ps) .tb .brand{margin-right:auto}
.app:has(.ps) .tb .brand span{font-family:ui-serif,Georgia,"Times New Roman",serif;font-size:1.1875rem;font-weight:700;letter-spacing:-.02em}
.app:has(.ps) .tb nav{gap:var(--s5)}
.app:has(.ps) .tb nav a{padding:0;color:var(--muted);font-size:1rem;font-weight:400}
.app:has(.ps) .tb nav a.on{color:var(--text)}
.app:has(.ps) .tb nav a.on::after{display:none}
.app:has(.ps) .mn{padding:0 1.5rem var(--s8)}
.ps{max-width:none;gap:0}
.ps .pfh{display:flex;flex-direction:column;padding-top:3.25rem}
.ps h1.display{max-width:24ch;font-size:clamp(2.25rem,1.8rem + 1.8vw,3.25rem);font-weight:400;line-height:1.05;letter-spacing:-.02em}
.ps .pfd{display:flex;flex-wrap:wrap;align-items:flex-start;justify-content:space-between;gap:var(--s4) var(--s6);margin-top:6rem}
.ps .cnt{max-width:var(--measure);color:var(--muted);font-size:1rem;line-height:1.25}
.ps .pfd .btn{height:2.25rem;padding:0 .75rem;border-radius:4px;background:var(--field);box-shadow:none;font-size:1rem;font-weight:400}
.ps .work{display:grid;grid-template-columns:repeat(12,minmax(0,1fr));gap:3rem .75rem;margin-top:2.75rem}
.ps .s4{grid-column:span 4}.ps .s6{grid-column:span 6}.ps .s8{grid-column:span 8}.ps .s12{grid-column:span 12}
.ps .tile .pl{aspect-ratio:3/2}
.ps .tile h2{margin-top:.5rem;font-size:1rem;font-weight:400;line-height:1.25}
.ps .tile p{max-width:96%;color:var(--muted);font-size:1rem;line-height:1.25}
.ps .tile .stamp{margin-top:var(--s1);font-size:var(--t-sm)}
.ps .tile .pl{transition:opacity .2s}
@media(hover:hover){.ps .tile:hover .pl{opacity:.88}}
.ps[data-dark] .pl{border:1px solid var(--line)}
.ps[data-tech] .facts dd{font-family:var(--mono);font-size:var(--t-lg)}
.pff{margin:var(--s8) -1.5rem -4.5rem;padding:var(--s7) 1.5rem var(--s5);background:var(--qd);color:var(--ql)}
.pff .fw{width:100%;height:auto;overflow:visible}
.pff .fw text{fill:var(--ql);font-family:ui-serif,Georgia,"Times New Roman",serif;font-weight:700}
.pff .fl{display:flex;flex-wrap:wrap;justify-content:space-between;gap:var(--s3) var(--s6);margin-top:var(--s5);font-size:.875rem}
.pff nav{display:flex;flex-wrap:wrap;gap:var(--s2) var(--s5)}
.pff a{color:var(--fm)}.pff a:hover{color:var(--ql)}
.pff .fl span{color:var(--fm)}
.wd{position:fixed;left:50%;bottom:1.5rem;z-index:6;display:flex;flex-wrap:wrap;align-items:center;justify-content:center;gap:.25rem .75rem;width:max-content;max-width:calc(100vw - 3rem);padding:.75rem 1rem;border-radius:4px;background:color-mix(in srgb,var(--bg) 84%,transparent);box-shadow:0 1px 8px rgba(0,0,0,.12);transform:translateX(-50%);font-size:1rem;line-height:1.25;pointer-events:none}
.wd b{display:inline-flex;align-items:center;font-weight:400}
.wd .ic{width:.75rem;height:.75rem}
@container (max-width:60rem){.ps .work{grid-template-columns:repeat(2,minmax(0,1fr))}.ps .work .tile{grid-column:auto}.ps .work[data-odd] .tile:first-child{grid-column:1/-1}}
@container (max-width:36rem){.ps .work{grid-template-columns:minmax(0,1fr);gap:var(--s6)}.ps .work[data-odd] .tile:first-child{grid-column:auto}.ps .pfd{margin-top:var(--s7)}.ps .pfh{padding-top:var(--s5)}}

.cs .pfd{margin-top:var(--s6);align-items:flex-start}
.cs .dsc{display:flex;flex-direction:column;gap:var(--s3);max-width:var(--measure)}
.cs .dsc .cnt{color:var(--text)}
.cs .hero-plate{margin-top:var(--s6)}
.cs .hero-plate .pl{aspect-ratio:16/9}
.cs .facts{margin-top:var(--s7)}
.cs .pair{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:.75rem;margin-top:var(--s7)}
.cs .pair .pl{aspect-ratio:5/4}
@container (max-width:36rem){.cs .pair{grid-template-columns:minmax(0,1fr)}}

.app:has(.pc) .tb{height:2.625rem;padding-inline:var(--gutter);justify-content:center;border-bottom:0;background:var(--bg)}
.app:has(.pc) .tb .brand{display:none}
.app:has(.pc) .tb nav a{font-size:.875rem;font-weight:500}
.app:has(.pc) .tb nav a:not(.on){color:var(--muted)}
.app:has(.pc) .tb nav a.on::after{display:none}
.app:has(.pc) .mn{padding-top:4.375rem}
.page.pc{--pw:37.375rem;max-width:var(--pw);gap:0;font-size:.875rem;font-weight:500;line-height:1.5}
.pc :is(h1,h2,h3,p,span,button,dt,dd){font-size:inherit;font-weight:inherit;letter-spacing:normal}
.pc .who,.pc .cw{display:flex;flex-direction:column;align-items:flex-start;gap:.875rem}
.pc .cw{width:100%;max-width:var(--pw);margin-inline:auto}
.pc .disc{width:1.75rem;height:1.75rem;margin-bottom:.125rem}
.pc .nm{display:flex;flex-wrap:wrap;gap:var(--s1) var(--s2);margin-top:.5rem}
.pc .nm b{font-weight:500}
.pc .role{color:var(--muted)}
.pc h1,.pc .bio{color:var(--muted);text-wrap:pretty}
.pc .link{color:var(--muted);text-decoration:underline dotted;text-underline-offset:2px;text-decoration-thickness:1px}
.pc .link .ic{display:none}
.pc .projects{display:flex;flex-direction:column;gap:var(--s4);margin-top:5.25rem}
.pc .lbl{color:var(--muted);font-size:inherit;font-weight:inherit}
.pc .work{display:flex;flex-direction:column;gap:.5rem;margin-inline:calc(var(--s4) * -1)}
.pc .tile{display:grid;grid-template-columns:minmax(0,1fr) fit-content(40%);column-gap:var(--s3);padding:var(--s4);border-radius:.875rem}
.pc .tile .pl{grid-column:1/-1;aspect-ratio:2.11/1;margin-bottom:var(--s3);border-radius:.75rem;background:var(--dk)}
.pc .tile h3{line-height:1.5}
.pc .tile .stamp{align-self:baseline;color:var(--muted);text-align:right}
.pc .tile p:not(.stamp){grid-column:1/-1;margin-top:.25rem;color:var(--muted);line-height:1.5}
@media(hover:hover){.pc .tile:hover{background:var(--field)}}
.pc .cw h1{color:var(--text);font-size:1.25rem;font-weight:500;line-height:1.25}
.pc .cm{display:flex;flex-wrap:wrap;align-items:baseline;gap:var(--s1) var(--s4);color:var(--muted);font-size:1rem}
.pc .cw .bio{color:var(--text);font-size:1rem;line-height:1.35}
.pc.cs{gap:var(--s7)}
.pc.cs .facts{max-width:var(--pw);margin-inline:auto;width:100%}
.pc .facts dt{color:var(--muted)}
.pc .facts>div{padding-bottom:var(--s2)}
.pc .gal{display:flex;flex-direction:column;gap:var(--s7);width:min(75rem,100vw - 2 * var(--gutter));margin-inline:auto;position:relative;left:50%;transform:translateX(-50%)}
.pc .gal .pl{aspect-ratio:16/10;border:1px solid var(--line);border-radius:1.25rem}
.pc .back .ic{display:inline;transform:scaleX(-1)}
.pc .cw .back{margin-top:var(--s5)}
/*end:content*/
`
