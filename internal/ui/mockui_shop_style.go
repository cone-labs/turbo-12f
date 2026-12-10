package ui

// shopCSS is the three stores' stylesheet. The shared parts come first, then one block per flavour. Measurements are
// the references' own (design/mock-references/shop.md); the flavour tokens (--t-shop-*, --k*, --ls, --r) carry the sizes
// that are not on the shared scale, so every size in a rule still names a token.
const shopCSS = `
.shop{--k1:.625rem;--k2:1.25rem;--k3:2.5rem;--k4:3.75rem;--k5:5rem;--t-shop-h1:2rem;--t-shop-card:1rem;--t-shop-pdp:2rem;--ls:0}
.shop[data-flavour=warm]{--r:.625rem;--t-shop-h1:2.2rem;--t-shop-card:1.25rem;--t-shop-pdp:1.375rem;--ls:.03em}
.shop[data-flavour=clean]{--r:.875rem;--t-shop-h1:3rem;--t-shop-card:.875rem;--t-shop-pdp:2rem}
.shop[data-flavour=calm]{--r:.375rem;--t-shop-h1:2.75rem;--t-shop-card:1rem;--t-shop-pdp:2.75rem}
.shop .mn.pg-shelf,.shop .mn.pg-product,.shop .mn.pg-cart{padding:0;container-type:inline-size}
.shop .price,.shop .num{font-family:inherit}
.shop svg{flex:none}
.shop :is(h1,h2,h3,.rt,.lede,.sub,.t,.cost,.fh,.acc p,.dnote,.pill span){overflow-wrap:anywhere}
.sx{width:calc(100% - 2 * var(--gutter));max-width:75rem;margin-inline:auto}
.shop[data-flavour=clean] .sx[data-layout=product]{width:100%;max-width:none}
.ann{display:flex;align-items:center;justify-content:center;min-height:2.5rem;padding:var(--s2) var(--gutter);background:var(--primary);color:var(--on-p);font-size:var(--t-sm);text-align:center;text-wrap:balance}
.sh{position:relative;display:flex;align-items:center;column-gap:var(--k2);width:calc(100% - 2 * var(--gutter));max-width:75rem;min-height:4.125rem;margin:0 auto}
.sh .bg{display:none;grid-area:bg}
.bg summary{display:grid;place-items:center;width:2.5rem;height:2.5rem;list-style:none;cursor:pointer}
.bg summary::-webkit-details-marker{display:none}
.bg summary svg{width:1.25rem;height:1.25rem}
.wm{grid-area:wm;min-width:0;padding:var(--s3) 0;font-size:var(--t-md);font-weight:600;letter-spacing:-.01em;overflow-wrap:anywhere}
.sh nav{grid-area:nav;display:flex;gap:var(--s5);min-width:0;overflow-x:auto}
.sh nav a{padding:var(--s2) 0;font-size:var(--t-sm);white-space:nowrap}
.sh a[aria-current]{text-decoration:underline;text-underline-offset:.35em}
@supports(animation-timeline:scroll()){.sh nav{--fade-size:2rem;mask:linear-gradient(#000,#000) no-clip subtract,linear-gradient(to right,#000,transparent) 0 0/var(--fade-start) 100% no-repeat no-clip,linear-gradient(to right,transparent,#000) 100% 0/var(--fade-end) 100% no-repeat no-clip;animation:fade-start linear both,fade-end linear both;animation-timeline:scroll(self inline);animation-range:0 var(--fade-size),calc(100% - var(--fade-size)) 100%}}
.tools{grid-area:tools;display:flex;align-items:center;gap:var(--s4);margin-left:auto;font-size:var(--t-sm)}
.cartl{display:inline-flex;align-items:center;gap:var(--s1);white-space:nowrap}
.ico,.bag{position:relative;display:grid;flex:none;place-items:center;width:1.5rem;height:1.5rem}
.ico svg,.bag svg{width:1.25rem;height:1.25rem}
.bag b{position:absolute;top:-.5rem;right:-.5rem;display:grid;place-items:center;min-width:1.25rem;height:1.25rem;padding:0 var(--s1);border-radius:999px;background:var(--text);color:var(--bg);font-size:var(--t-xs);font-weight:500;line-height:1}
.shop[data-flavour=warm] .sh{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,auto) minmax(max-content,1fr);grid-template-areas:"wm nav tools";min-height:4.5rem;border-bottom:1px solid var(--rule)}
.shop[data-flavour=warm] .wm{justify-self:start;font-size:var(--t-sm);font-weight:400;letter-spacing:var(--ls);text-transform:uppercase}
.shop[data-flavour=warm] .sh nav{gap:var(--k2)}
.shop[data-flavour=warm] .sh nav a{font-size:var(--t-sm);letter-spacing:var(--ls);text-transform:uppercase}
.shop[data-flavour=warm] .tools{justify-self:end;gap:var(--s4);letter-spacing:var(--ls);text-transform:uppercase}
.shop[data-flavour=warm] .ico svg{width:.875rem;height:.875rem}
.shop[data-flavour=warm] .cartl{gap:0}
.shop[data-flavour=warm] .cartl b{margin-left:calc(-1 * var(--s1));font-weight:400}
.shop[data-flavour=warm] .cartl b::before{content:"("}
.shop[data-flavour=warm] .cartl b::after{content:")"}
.shop[data-flavour=calm] .sh{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,auto) minmax(max-content,1fr);grid-template-areas:"srch wm tools" "nav nav nav";align-items:center;padding-top:var(--s3)}
.shop[data-flavour=calm] .srch{grid-area:srch;justify-self:start}
.shop[data-flavour=calm] .wm{justify-self:center;padding:var(--s4) 0;font-size:var(--t-xl);font-weight:600;text-align:center}
.shop[data-flavour=calm] .sh nav{justify-self:center;max-width:100%;padding:var(--s2) 0 var(--s4);gap:var(--s5)}
.shop[data-flavour=calm] .tools{justify-self:end}
.shop[data-flavour=clean] .wm{padding:var(--s3) 0;font-size:var(--t-md);font-weight:700}
@media(max-width:40rem){
.sh,.shop[data-flavour=calm] .sh{display:grid;grid-template-columns:2.5rem minmax(0,1fr) auto;grid-template-areas:"bg wm tools";column-gap:var(--s2);min-height:3.75rem;padding-top:0}
.shop[data-flavour=warm] .sh{grid-template-columns:minmax(0,1fr) auto 2.5rem;grid-template-areas:"wm tools bg";min-height:4.5rem}
.sh .bg{display:block}
.wm,.shop[data-flavour=calm] .wm{justify-self:center;padding:var(--s2) 0;text-align:center;font-size:var(--t-md)}
.shop[data-flavour=warm] .wm{justify-self:start;text-align:left}
.shop[data-flavour=calm] .srch,.shop[data-flavour=clean] .tools .ico:not(.acct){display:none}
.sh nav,.shop[data-flavour=warm] .sh nav,.shop[data-flavour=calm] .sh nav{display:none;mask:none;animation:none}
.sh:has(.bg[open]) nav{position:absolute;top:100%;left:calc(-1 * var(--gutter));right:calc(-1 * var(--gutter));z-index:6;display:flex;flex-direction:column;gap:0;padding:var(--s2) var(--gutter);border-bottom:1px solid var(--rule);background:var(--bg)}
.sh nav a,.shop[data-flavour=warm] .sh nav a{padding:var(--s3) 0}
.shop[data-flavour]{--t-shop-h1:1.875rem;--t-shop-pdp:1.75rem}
.shop[data-flavour=clean]{--t-shop-h1:2.25rem;--t-shop-pdp:2rem}
.shop[data-flavour=warm]{--t-shop-pdp:1.25rem}
}
.sp{display:flex;flex-wrap:wrap;align-items:flex-end;justify-content:space-between;gap:var(--s3) var(--s6);padding:var(--s7) 0 var(--s5)}
.sp h1{font-size:var(--t-shop-h1)}
.sp .link{color:var(--text);font-size:var(--t-sm)}
.cartpg .sp{padding:var(--s5) 0 var(--s4)}
.cartpg .sp h1{font-size:var(--t-xl)}
.sp .ttl{display:flex;align-items:center;gap:var(--s3)}
.chip{display:inline-grid;flex:none;place-items:center;min-width:1.5rem;min-height:1.5rem;padding:0 var(--s2);border-radius:999px;background:var(--field);font-size:var(--t-sm);font-weight:500}
.shop[data-flavour=clean] .sp h1{font-weight:700;letter-spacing:-.02em}
.shop[data-flavour=clean] .cartpg .sp{padding-bottom:var(--s4)}
.shop[data-flavour=clean] .sp{padding-bottom:var(--s6)}
.shop[data-flavour=calm] .sp h1{font-weight:400;letter-spacing:normal}
.shop[data-flavour=calm] .sp{padding-bottom:var(--s6)}
.shop[data-flavour=warm] .sp{position:relative;flex-direction:column;align-items:center;gap:var(--s3);padding:var(--k4) 0 var(--s6);text-align:center}
.shop[data-flavour=warm] .hd{width:100%}
.shop[data-flavour=warm] .ttl{justify-content:center}
.shop[data-flavour=warm] h1{font-weight:400;letter-spacing:var(--ls);text-transform:uppercase}
.shop[data-flavour=warm] .sub{max-width:31.25rem;margin-inline:auto;color:var(--text)}
.sp.ban{max-width:none;margin-inline:calc(50% - 50vw);padding-inline:var(--gutter);background:var(--bn);overflow:hidden}
.bart{position:absolute;bottom:var(--s3);width:clamp(5.5rem,14vw,10rem);aspect-ratio:1;pointer-events:none}
.bart.l{left:max(var(--gutter),calc(50% - 37rem))}
.bart.r{right:max(var(--gutter),calc(50% - 37rem))}
.bart svg{position:absolute;inset:0;width:100%;height:100%}
@media(max-width:56rem){.bart{display:none}}
.tbar{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:var(--s2) var(--s5);min-height:3.75rem;font-size:var(--t-sm)}
.tl,.tr{display:flex;flex-wrap:wrap;align-items:center;gap:var(--s2) var(--s5)}
.tf{display:inline-flex;align-items:center;gap:var(--s1);white-space:nowrap}
.cv svg{width:1rem;height:1rem}
.cnt,.lb{color:var(--muted);white-space:nowrap}
.vw svg{width:1.25rem;height:1.25rem}
.shop[data-flavour=warm] .tbar{margin-bottom:var(--s6);border-block:1px solid var(--rule);min-height:3rem;letter-spacing:var(--ls);text-transform:uppercase}
.shop[data-flavour=warm] .tbar .cnt{color:var(--text)}
.shop[data-flavour=calm] .tbar{margin-bottom:var(--s3)}
.shop[data-flavour=clean] .tbar{margin-bottom:var(--s3)}
.shop .shelf{--rg:var(--s5);gap:0 var(--s4)}
.shop[data-flavour=warm] .shelf{--rg:var(--s7);column-gap:var(--s5)}
.shop[data-flavour=calm] .shelf{--rg:var(--s5);column-gap:var(--k2)}
.product{display:grid;grid-template-rows:repeat(5,auto);grid-template-rows:subgrid;grid-row:span 5;row-gap:0;justify-self:start;width:100%;min-width:0;padding-bottom:var(--rg);overflow-wrap:break-word}
.product>.plate{grid-row:1}
.product>h3{grid-row:2;align-self:end;margin-top:var(--s2);font-size:var(--t-shop-card);font-weight:400;line-height:1.4}
.product>.t{grid-row:3;margin-top:var(--s1);color:var(--muted);font-size:var(--t-sm);text-wrap:pretty}
.product>.cost{grid-row:4;margin-top:var(--s1);font-size:var(--t-xs);font-weight:500}
.product>footer{grid-row:5;margin-top:var(--s3)}
.product>.cost .per,.product>.cost .meta{max-width:none;font-size:var(--t-xs)}
.plate.pa{aspect-ratio:4/5;border-radius:0;background:var(--bd)}
.plate.pa svg{inset:6%;width:88%;height:88%}
.badge{position:absolute;top:var(--s2);left:var(--s2);padding:var(--s1) var(--s2);border-radius:var(--r-sm);background:var(--accent);color:var(--on-a);font-size:var(--t-xs);font-weight:500;line-height:1.3}
.cost .badge{position:static;display:inline-block;margin-left:var(--s3);vertical-align:middle}
.qa{position:absolute;right:var(--s3);bottom:var(--s3);display:grid;place-items:center;width:2.25rem;height:2.25rem;border-radius:50%;background:var(--bg);color:var(--text);box-shadow:0 0 0 1px var(--line),0 1px 4px rgba(0,0,0,.12)}
.qa svg{width:1.25rem;height:1.25rem}
.qa:disabled{color:var(--muted);cursor:default}
.product:has(.qa:disabled) .art,.product:has(.btn:disabled) .art{opacity:.4}
.btn:disabled{color:var(--muted);cursor:default}
.btn.ghost:disabled:hover{background:none}
.shop .btn svg{width:1.25rem;height:1.25rem}
.shop[data-flavour=clean] .product>.t{font-size:var(--t-xs)}
.shop[data-flavour=clean] .product>h3{margin-top:var(--s2);font-weight:400}
.shop[data-flavour=clean] .product>.cost{margin-top:var(--s1)}
.shop[data-flavour=clean] .badge{top:var(--s3);left:var(--s3);border-radius:999px;padding:var(--s1) var(--s3)}
.shop[data-flavour=calm] .product{border:1px solid var(--rule);border-radius:var(--r);overflow:hidden;background:var(--bg)}
.shop[data-flavour=calm] .product{border-color:var(--line)}
.shop[data-flavour=calm] .product>.plate{margin:-1px -1px 0}
.shop[data-flavour=calm] .product>h3,.shop[data-flavour=calm] .product>.t,.shop[data-flavour=calm] .product>.cost,.shop[data-flavour=calm] .product>footer{margin-inline:var(--k1)}
.shop[data-flavour=calm] .product>h3{margin-top:var(--s3);font-size:var(--t-shop-card)}
.shop[data-flavour=calm] .product>.cost{font-size:var(--t-sm)}
.shop[data-flavour=calm] .product>footer{margin-bottom:var(--k1)}
.shop[data-flavour=calm] .product>footer .btn{width:100%}
.shop[data-flavour=calm] .badge{top:auto;left:var(--k1);bottom:var(--k1);padding:var(--s1) var(--s3);background:var(--primary);color:var(--on-p)}
.shop[data-flavour=warm] .product{justify-self:center;text-align:center}
.shop[data-flavour=warm] .product>.plate{aspect-ratio:1;border-radius:0;background:none}
.shop[data-flavour=warm] .plate.pa svg{inset:12%;width:76%;height:76%}
.shop[data-flavour=warm] .product>h3{max-width:14rem;margin:var(--s4) auto 0;font-size:var(--t-shop-card);letter-spacing:var(--ls);text-transform:uppercase;text-wrap:balance}
.shop[data-flavour=warm] .product>.t{display:none}
.shop[data-flavour=warm] .product>.cost{margin-top:var(--s3);font-size:var(--t-sm);font-weight:400}
.shop[data-flavour=warm] .product>.cost .per,.shop[data-flavour=warm] .product>.cost .meta{font-size:var(--t-sm)}
.shop[data-flavour=warm] .btn.ghost{min-height:2.625rem;padding:0 var(--s6);border-radius:var(--r);background:var(--surface);box-shadow:inset 0 0 0 1px var(--rule);font-weight:400;letter-spacing:var(--ls);text-transform:uppercase}
@media(hover:hover){.shop[data-flavour=warm] .btn.ghost:hover{background:var(--field)}}
@container (max-width:36rem){
.shop .shelf{--rg:var(--s5);column-gap:var(--s3)}
.shop[data-flavour=warm] .shelf{--rg:var(--s6)}
.shop[data-flavour=warm] .btn.ghost{padding:0 var(--s4)}
.shop[data-flavour=warm] .product>h3{margin-top:var(--s3)}
.shop[data-flavour=clean] .product{padding-bottom:var(--s5)}
.qa{right:var(--s2);bottom:var(--s2);width:2rem;height:2rem}
}
.pdx{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr);gap:var(--s7);align-items:start}
.gal{display:grid;gap:var(--s2)}
.info{display:flex;flex-direction:column;gap:var(--s4);min-width:0}
.info h1{font-size:var(--t-shop-pdp)}
.cost{font-weight:500}
.cost .was,.product .was,.rc .was{margin-right:var(--s2);color:var(--muted);font-weight:400}
.pdx .cost{font-size:var(--t-sm)}
.opt{min-width:0;margin:0;padding:0;border:0}
.opt legend{margin-bottom:var(--s2);padding:0}
.pills{display:flex;flex-wrap:wrap;gap:var(--s2)}
.pill{position:relative}
.pill input{position:absolute;inset:0;width:100%;height:100%;margin:0;opacity:0;cursor:pointer}
.pill span{display:grid;place-items:center;min-width:3.5rem;min-height:2.875rem;padding:0 var(--s4);border:1px solid var(--line);border-radius:var(--r);font-size:var(--t-sm);white-space:nowrap}
.pill:has(input:checked) span{border-color:var(--primary);background:var(--primary);color:var(--on-p)}
.pill:has(input:focus-visible) span{outline:2px solid var(--primary);outline-offset:2px}
.dv{width:100%;height:0;border:0;border-top:1px solid var(--line)}
.buyrow{display:flex;gap:var(--s3)}
.qty{display:flex;flex:none;align-items:center;justify-content:space-between;gap:var(--s3);width:7.875rem;min-height:3.25rem;padding:0 var(--s4);border:1px solid var(--line);border-radius:var(--r);font-size:var(--t-sm)}
.buyrow .btn{flex:1;min-width:0;min-height:3.25rem;font-size:var(--t-sm);font-weight:400}
.btn.now{width:100%}
.pdx .lede{font-size:var(--t-sm);line-height:1.6}
.accs{border-top:1px solid var(--line)}
.acc{border-bottom:1px solid var(--line)}
.acc summary{display:flex;align-items:center;gap:var(--s3);padding:var(--s4) 0;list-style:none;font-size:var(--t-sm);font-weight:500;cursor:pointer}
.acc summary::-webkit-details-marker{display:none}
.acc summary .cv{margin-left:auto}
.acc .gl{width:1.25rem;height:1.25rem}
.acc[open] summary .cv svg{transform:rotate(180deg)}
.acc p{padding:0 0 var(--s4) calc(var(--k2) + var(--s3));color:var(--muted);font-size:var(--t-sm);line-height:1.6}
.shop[data-flavour=clean] .pdx{grid-template-columns:minmax(0,1.68fr) minmax(0,1fr);gap:0;width:100%;max-width:none}
.shop[data-flavour=clean] .gal{grid-template-columns:repeat(2,minmax(0,1fr));gap:2px}
.shop[data-flavour=clean] .gal .plate.pa{background:var(--bd)}
.shop[data-flavour=clean] .info{position:sticky;top:var(--s3);padding:var(--s5) var(--gutter) var(--s7) var(--s7);gap:var(--s4)}
.shop[data-flavour=clean] .info h1{font-weight:700;letter-spacing:-.02em;line-height:1.1}
.shop[data-flavour=clean] .info .eyb{font-size:var(--t-xs);letter-spacing:var(--ls);text-transform:uppercase}
.shop[data-flavour=clean] .dv{margin:var(--s3) 0 var(--s2)}
.shop[data-flavour=clean] .opt .lbl{color:var(--text);font-weight:400}
.shop[data-flavour=clean] .btn.now{min-height:3.25rem;background:none}
.shop[data-flavour=clean] .btn.ghost{box-shadow:inset 0 0 0 1px var(--text)}
.swatch{position:absolute;inset:0;background:repeating-linear-gradient(45deg,var(--m0) 0 3px,var(--m2) 3px 4px)}
.gal .swatch{--m0:var(--primary);--m2:var(--text)}
.shop[data-flavour=calm] .pdx{grid-template-columns:minmax(0,1.2fr) minmax(0,1fr);gap:var(--k3);max-width:68.75rem;padding-top:var(--s6)}
.shop[data-flavour=calm] .gal{grid-template-columns:repeat(4,minmax(0,1fr));gap:var(--s3)}
.shop[data-flavour=calm] .gal .plate.pa{border-radius:var(--r-sm)}
.shop[data-flavour=calm] .gal .main{grid-column:1/-1;aspect-ratio:4/5;border-radius:var(--r)}
.shop[data-flavour=calm] .gal .plate:not(.main){aspect-ratio:1;box-shadow:inset 0 0 0 1px var(--line)}
.shop[data-flavour=calm] .gal .plate:nth-child(2){box-shadow:inset 0 0 0 2px var(--text)}
.shop[data-flavour=calm] .info{gap:var(--s3)}
.shop[data-flavour=calm] .info .eyb{font-size:var(--t-xs);letter-spacing:var(--ls-cap);text-transform:uppercase}
.shop[data-flavour=calm] .info h1{font-weight:400;letter-spacing:normal;line-height:1.1}
.shop[data-flavour=calm] .pdx .cost{font-size:var(--t-lg);font-weight:400}
.shop[data-flavour=calm] .badge.on{background:var(--primary);color:var(--on-p)}
.shop[data-flavour=calm] .lbl,.shop[data-flavour=calm] .ql{margin-top:var(--s1);color:var(--muted);font-weight:400}
.shop[data-flavour=calm] .pill span{min-height:2.5rem;padding:0 var(--s5);border-color:var(--rule);border-radius:999px}
.shop[data-flavour=calm] .buyrow{flex-direction:column;gap:var(--s3)}
.shop[data-flavour=calm] .qty{width:8.75rem;min-height:2.875rem;border-color:var(--rule);border-radius:var(--r)}
.shop[data-flavour=calm] .buyrow .btn{flex:none;width:100%;min-height:2.875rem;border-radius:var(--r)}
.shop[data-flavour=calm] .btn.ghost{box-shadow:inset 0 0 0 1px var(--text)}
.shop[data-flavour=calm] .acc summary{font-weight:400}
.shop[data-flavour=warm] .pdx{grid-template-columns:minmax(0,1fr) minmax(0,1fr);gap:0;align-items:stretch;border:1px solid var(--rule)}
.shop[data-flavour=warm] .gal{position:relative;display:grid;place-items:center;padding:var(--s6) var(--s6) var(--k4);border-right:1px solid var(--rule)}
.shop[data-flavour=warm] .gal .plate{width:100%;max-width:26rem;aspect-ratio:5/6;background:none}
.dots{position:absolute;right:0;bottom:var(--s5);left:0;display:flex;justify-content:center;gap:var(--s2)}
.dots i{width:.5rem;height:.5rem;border-radius:50%;background:var(--line)}
.dots i.on{background:var(--muted)}
.shop[data-flavour=warm] .info{gap:0}
.shop[data-flavour=warm] .head{display:flex;flex-direction:column;align-items:center;gap:var(--s1);padding:var(--s5);border-bottom:1px solid var(--rule);text-align:center}
.shop[data-flavour=warm] .head h1{font-size:var(--t-shop-pdp);font-weight:400;letter-spacing:var(--ls);text-transform:uppercase}
.shop[data-flavour=warm] .body{flex:1;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:var(--s4);padding:var(--s6) var(--k3);text-align:center}
.shop[data-flavour=warm] .body>*{max-width:26rem}
.shop[data-flavour=warm] .pdx .lede{color:var(--text);font-size:var(--t-sm);line-height:1.45}
.shop[data-flavour=warm] .opt{align-items:center}
.shop[data-flavour=warm] .opt .lbl{color:var(--text);letter-spacing:var(--ls);text-transform:uppercase}
.shop[data-flavour=warm] .pills{justify-content:center}
.shop[data-flavour=warm] .pill span{min-height:2.375rem;border-color:var(--rule)}
.shop[data-flavour=warm] .buyrow{flex-direction:column;gap:0}
.shop[data-flavour=warm] .qty{justify-content:center;gap:var(--s6);width:auto;min-height:3.125rem;padding:0;border:0;border-top:1px solid var(--rule);border-radius:0}
.tot{display:flex;align-items:center;justify-content:center;gap:var(--s2);min-height:3.125rem;border-top:1px solid var(--rule);font-size:var(--t-sm);letter-spacing:var(--ls);text-transform:uppercase}
.tot .price,.tot .num{font-weight:400}
.shop[data-flavour=warm] .buyrow .btn{flex:none;min-height:4rem;border-radius:0;font-weight:400;letter-spacing:var(--ls);text-transform:uppercase}
.strip{display:grid;grid-template-columns:repeat(var(--c),minmax(0,1fr));gap:var(--s6);margin-top:var(--k4);list-style:none;text-align:center}
.strip li{display:flex;flex-direction:column;align-items:center;gap:var(--s2)}
.strip .gl{width:2.5rem;height:2.5rem;margin-bottom:var(--s2);stroke-width:1}
.strip h3{font-size:var(--t-sm);font-weight:400;letter-spacing:var(--ls);text-transform:uppercase}
.strip p{max-width:20rem;font-size:var(--t-sm)}
.rel{width:calc(100% - 2 * var(--gutter));max-width:75rem;margin:var(--k4) auto 0}
.rel h2{margin-bottom:var(--s5);font-size:var(--t-xl);font-weight:700}
.rcs{display:grid;grid-template-columns:repeat(var(--c),minmax(0,1fr));gap:var(--s4);list-style:none}
.rc{position:relative;min-width:0}
.rc h3{margin-top:var(--s2);font-size:var(--t-sm);font-weight:400}
.rc .cost{margin-top:var(--s1);font-size:var(--t-xs)}
.shop[data-flavour=calm] .rel h2{font-weight:400}
.shop[data-flavour=calm] .rc .plate{border-radius:var(--r-sm)}
.shop[data-flavour=warm] .rel{text-align:center}
.shop[data-flavour=warm] .rel h2{font-size:var(--t-shop-card);font-weight:400;letter-spacing:var(--ls);text-transform:uppercase}
.shop[data-flavour=warm] .rcs{gap:var(--s6)}
.shop[data-flavour=warm] .rc .plate{aspect-ratio:1;background:none}
.shop[data-flavour=warm] .rc h3{max-width:14rem;margin:var(--s3) auto 0;font-size:var(--t-lg);letter-spacing:var(--ls);text-transform:uppercase}
.shop[data-flavour=warm] .rc .cost{margin:var(--s2) 0 var(--s3);font-size:var(--t-sm);font-weight:400}
@container (max-width:56rem){
.shop[data-flavour=clean] .pdx{grid-template-columns:minmax(0,1fr);gap:0}
.shop[data-flavour=clean] .info{position:static;padding:var(--s5) var(--gutter) var(--s6)}
}
@container (max-width:44rem){
.pdx,.shop[data-flavour=clean] .pdx,.shop[data-flavour=calm] .pdx{grid-template-columns:minmax(0,1fr);gap:var(--s5)}
.shop[data-flavour=clean] .pdx{gap:0}
.shop[data-flavour=clean] .gal{grid-template-columns:none;grid-auto-flow:column;grid-auto-columns:100%;gap:0;overflow-x:auto;scroll-snap-type:x mandatory;overscroll-behavior-x:contain;scrollbar-width:none}
.shop[data-flavour=clean] .gal .plate{aspect-ratio:1;scroll-snap-align:start}
.shop[data-flavour=clean] .info{position:static;padding:var(--s5) var(--gutter) var(--s6)}
.shop[data-flavour=clean] .pdx{width:100%}
.shop[data-flavour=warm] .pdx{grid-template-columns:minmax(0,1fr);gap:0}
.shop[data-flavour=warm] .info{display:contents}
.shop[data-flavour=warm] .head{order:1}
.shop[data-flavour=warm] .gal{order:2;padding:var(--s5);border-right:0;border-bottom:1px solid var(--rule)}
.shop[data-flavour=warm] .body{order:3;padding:var(--s5) var(--s4)}
.shop[data-flavour=warm] .buyrow{order:4}
.shop[data-flavour=warm] .gal .plate{max-width:20rem}
.rcs,.strip{grid-template-columns:repeat(2,minmax(0,1fr))}
.strip{grid-template-columns:minmax(0,1fr)}
.shop[data-flavour=warm] .rcs{grid-template-columns:minmax(0,1fr)}
}
.cartx{display:grid;gap:var(--s7);align-items:start}
.lines{border-top:0}
.line{display:grid;grid-template-columns:7.5rem minmax(0,1fr) auto auto auto;align-items:start;gap:var(--s4);padding:var(--s4) 0}
.line .plate{aspect-ratio:4/5}
.line .rt b{font-weight:400;font-size:var(--t-md)}
.line .lu{color:var(--muted);font-size:var(--t-sm)}
.line .lu .price{font-weight:400}
.line .lp,.line .lp .price{font-size:var(--t-sm);font-weight:500}
.lq{display:flex;align-items:center;justify-content:space-between;gap:var(--s3);width:6.5rem;min-height:2.25rem;padding:0 var(--s3);border:1px solid var(--line);border-radius:var(--r-sm);font-size:var(--t-sm)}
.rm{display:grid;place-items:center;width:2.25rem;height:2.25rem;color:var(--muted);font-size:var(--t-sm)}
.rm svg{width:1.25rem;height:1.25rem}
.sumpanel{position:sticky;top:var(--s5);display:flex;flex-direction:column;gap:var(--s4);padding:var(--s3) var(--k3) var(--s6);background:var(--field)}
.disc{display:flex;align-items:center;justify-content:space-between;padding:var(--s3) 0;border-block:1px solid var(--line);font-size:var(--t-xs)}
.sumtot{display:flex;align-items:baseline;justify-content:space-between;gap:var(--s3);padding:var(--s2) 0;font-weight:500}
.sumtot b{font-size:var(--t-md);font-weight:500}
.note{color:var(--muted);font-size:var(--t-xs)}
.sumpanel .btn{width:100%;min-height:3.25rem;font-size:var(--t-sm);font-weight:400}
.back{align-self:center;font-size:var(--t-sm)}
.shop[data-flavour=calm] .cartx{gap:var(--s5)}
.shop[data-flavour=calm] .cartpg .sp{padding:var(--s6) 0 var(--s5)}
.shop[data-flavour=calm] .cartpg .sp h1{font-size:var(--t-shop-h1)}
.shop[data-flavour=calm] .sp .link{text-decoration:underline;text-underline-offset:.25em}
.th{display:grid;grid-template-columns:6.75rem minmax(0,1fr) 7.5rem 2.25rem 7rem;gap:var(--s4);padding-bottom:var(--s3);border-bottom:1px solid var(--line);color:var(--muted);font-size:var(--t-xs);letter-spacing:var(--ls-cap);text-transform:uppercase}
.th span:nth-child(1){grid-column:1/3}
.th span:nth-child(2){grid-column:3/5}
.th span:nth-child(3){grid-column:5;text-align:right}
.shop[data-flavour=calm] .lines{margin-top:calc(-1 * var(--s5))}
.shop[data-flavour=calm] .line{grid-template-columns:6.75rem minmax(0,1fr) 7.5rem 2.25rem 7rem;padding:var(--s5) 0}
.shop[data-flavour=calm] .line .rt b{font-size:var(--t-md)}
.shop[data-flavour=calm] .lp{text-align:right}
.shop[data-flavour=calm] .lq{border-color:var(--rule);border-radius:var(--r);min-height:2.875rem;width:7.5rem}
.shop[data-flavour=calm] .sumpanel{position:static;align-self:end;justify-self:end;width:min(100%,22rem);padding:0;background:none;text-align:right}
.shop[data-flavour=calm] .sumtot{justify-content:flex-end;gap:var(--s4);padding:0}
.shop[data-flavour=calm] .sumtot span,.shop[data-flavour=calm] .sumtot b{font-size:var(--t-lg);font-weight:400}
.shop[data-flavour=calm] .sumpanel .btn{border-radius:var(--r)}
.shop[data-flavour=calm] .line .plate{border-radius:var(--r-sm)}
.shop[data-flavour=warm] .dw{position:fixed;top:0;right:0;bottom:0;z-index:7;width:min(31.25rem,100%);padding:0 var(--k3);overflow-y:auto;container-type:inline-size;background:var(--bg)}
.shop[data-flavour=warm] .dw.solo{position:static;width:100%;max-width:31.25rem;margin:0 auto;padding:0 var(--gutter)}
.scrim{position:fixed;inset:0;z-index:6;background:rgba(0,0,0,.4)}
.bd{pointer-events:none}
@media(max-width:40rem){.shop:has(.dw) .ann,.shop:has(.dw) .sh{display:none}.bd,.scrim{display:none}.shop[data-flavour=warm] .dw{position:static;width:100%;padding:0 var(--gutter);overflow:visible}}
.dh{display:flex;align-items:center;justify-content:space-between;min-height:4.4rem;border-bottom:1px solid var(--rule)}
.dh h1{font-size:var(--t-sm);font-weight:400;letter-spacing:var(--ls);text-transform:uppercase}
.dh .cl{font-size:var(--t-sm);letter-spacing:var(--ls);text-transform:uppercase}
.dnote{margin:var(--s5) 0;padding:var(--s4);border-block:1px solid var(--rule);background:var(--field);font-size:var(--t-sm);text-align:center}
.shop[data-flavour=warm] .cartx{gap:var(--s5)}
.shop[data-flavour=warm] .lines,.shop[data-flavour=warm] .line{border-color:var(--rule)}
.shop[data-flavour=warm] .line{grid-template-columns:5.625rem minmax(0,1fr) auto;grid-template-areas:"pl rt lp" "pl lq lq" "pl rm rm";gap:var(--s2) var(--s4);padding:var(--s5) 0}
.shop[data-flavour=warm] .line .plate{grid-area:pl;aspect-ratio:1;background:none}
.shop[data-flavour=warm] .line .plate svg,.shop[data-flavour=warm] .dw .rc .plate svg{inset:0;width:100%;height:100%}
.shop[data-flavour=warm] .line .rt{grid-area:rt;display:flex;flex-direction:column}
.shop[data-flavour=warm] .line .rt b{letter-spacing:var(--ls);text-transform:uppercase;font-size:var(--t-sm)}
.shop[data-flavour=warm] .lq{grid-area:lq;border:0;padding:0;justify-content:flex-start;gap:var(--s5);width:auto}
.shop[data-flavour=warm] .rm{grid-area:rm;justify-self:end;color:var(--muted);font-size:var(--t-xs);width:auto;height:auto;text-decoration:underline;text-underline-offset:.25em}
.shop[data-flavour=warm] .lp{grid-area:lp;font-size:var(--t-sm)}
.shop[data-flavour=warm] .sumpanel{position:static;padding:0;background:none;text-align:right}
.shop[data-flavour=warm] .sumtot{justify-content:flex-end;padding:0;font-weight:400}
.shop[data-flavour=warm] .sumpanel .btn{min-height:4rem;border-radius:0;font-weight:400;letter-spacing:var(--ls);text-transform:uppercase}
.shop[data-flavour=warm] .back{letter-spacing:var(--ls);text-transform:uppercase}
.cartpg .rel,.dw .rel{width:100%;margin-top:var(--k4)}
.shop[data-flavour=warm] .dw .rel{margin:0;padding:var(--s5) 0;border-bottom:1px solid var(--rule);text-align:left}
.shop[data-flavour=warm] .dw .rel h2{margin-bottom:var(--s3);font-size:var(--t-sm);text-transform:none}
.shop[data-flavour=warm] .dw .rcs{grid-template-columns:minmax(0,1fr);gap:var(--s3)}
.shop[data-flavour=warm] .dw .rc{display:grid;grid-template-columns:3.5rem minmax(0,1fr) auto;grid-template-areas:"pl h3 btn" "pl cost btn";align-items:center;column-gap:var(--s3);text-align:left}
.shop[data-flavour=warm] .dw .rc .plate{grid-area:pl}
.shop[data-flavour=warm] .dw .rc h3{grid-area:h3;margin:0;max-width:none;font-size:var(--t-sm)}
.shop[data-flavour=warm] .dw .rc .cost{grid-area:cost;margin:0}
.shop[data-flavour=warm] .dw .rc .btn{grid-area:btn;min-height:2.25rem;padding:0 var(--s4);font-size:var(--t-xs)}
@container (min-width:48rem){.shop[data-flavour=clean] .cartx{grid-template-columns:minmax(0,1.98fr) minmax(0,1fr);gap:var(--k3)}}
@container (max-width:36rem){
.th{display:none}
.shop[data-flavour=calm] .lines{margin-top:0}
.shop:not([data-flavour=warm]) .line{grid-template-columns:3.5rem minmax(0,1fr) auto;grid-template-areas:"pl rt lp" "pl lq rm"}
.shop:not([data-flavour=warm]) .line .plate{grid-area:pl}
.shop:not([data-flavour=warm]) .line .rt{grid-area:rt}
.shop:not([data-flavour=warm]) .line .lp{grid-area:lp}
.shop:not([data-flavour=warm]) .line .lq{grid-area:lq}
.shop:not([data-flavour=warm]) .line .rm{grid-area:rm;justify-self:end}
.sumpanel{padding:var(--s3) var(--s4) var(--s5)}
}
.sf{width:calc(100% - 2 * var(--gutter));max-width:75rem;margin:var(--k4) auto 0;padding-bottom:var(--s5)}
.fg{display:grid;gap:var(--s6);padding:var(--k4) 0;border-top:1px solid var(--line)}
.fh{font-size:var(--t-xl);font-weight:700}
.fsub{margin-top:var(--s2);color:var(--muted);font-size:var(--t-sm)}
.nlf{display:flex;align-items:center;justify-content:space-between;gap:var(--s3);min-height:3.75rem;padding:0 var(--s5);border:1px solid var(--line);border-radius:var(--r);color:var(--muted);font-size:var(--t-sm)}
.nlf .go svg{width:1.5rem;height:.625rem}
.nlf .em{min-width:0}
.fs{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:var(--s2) var(--s5);padding-top:var(--s4);border-top:1px solid var(--text);color:var(--muted);font-size:var(--t-xs)}
.fs nav{display:flex;flex-wrap:wrap;gap:var(--s2) var(--s4)}
.fc{display:flex;flex-direction:column;gap:var(--s2);font-size:var(--t-sm)}
.shop[data-flavour=clean] .fg{grid-template-columns:minmax(0,1fr) minmax(0,1fr);align-items:center}
.shop[data-flavour=warm] .sf{margin-top:var(--k4)}
.shop[data-flavour=warm] .fg{grid-template-columns:minmax(0,1fr) minmax(0,1fr) minmax(0,1fr) minmax(0,1.4fr);align-items:start;border-top-color:var(--rule);font-size:var(--t-sm)}
.shop[data-flavour=warm] .fb,.shop[data-flavour=warm] .fh{font-size:var(--t-sm);font-weight:400;letter-spacing:var(--ls);text-transform:uppercase}
.shop[data-flavour=warm] .nlf{min-height:2.5rem;padding:0;border:0;border-bottom:1px solid var(--rule);border-radius:0;font-size:var(--t-xs);letter-spacing:var(--ls);text-transform:uppercase}
.shop[data-flavour=warm] .nl{margin-top:var(--s3)}
.shop[data-flavour=warm] .fs{border-top:1px solid var(--rule);color:var(--text);font-size:var(--t-sm)}
.shop[data-flavour=calm] .sf{width:100%;max-width:none;margin:var(--k4) 0 0;padding:0 var(--gutter) var(--s5);background:var(--text);color:var(--bg)}
.shop[data-flavour=calm] .fg{grid-template-columns:minmax(0,1.4fr) minmax(0,1fr) minmax(0,1fr);width:100%;max-width:75rem;margin-inline:auto;border-top:0}
.shop[data-flavour=calm] .fh{font-size:var(--t-md);font-weight:600}
.shop[data-flavour=calm] .fc,.shop[data-flavour=calm] .fs{color:var(--fm)}
.shop[data-flavour=calm] .fs{width:100%;max-width:75rem;margin-inline:auto;border-top-color:var(--fm)}
.shop[data-flavour=calm] .nlf{border-color:var(--fm);color:var(--fm)}
@container (max-width:44rem){.shop .rcs{grid-template-columns:repeat(2,minmax(0,1fr))}}
@media(max-width:40rem){
.shop[data-flavour=clean] .fg,.shop[data-flavour=calm] .fg,.shop[data-flavour=warm] .fg{grid-template-columns:minmax(0,1fr)}
.shop[data-flavour=warm] .fg{grid-template-columns:minmax(0,1fr) minmax(0,1fr)}
.shop[data-flavour=warm] .fn,.shop[data-flavour=warm] .fb{grid-column:1/-1}
.shop[data-flavour=clean] .rcs,.shop[data-flavour=calm] .rcs{grid-template-columns:repeat(2,minmax(0,1fr))}
.rel{margin-top:var(--k3)}
}
`
