package ui

// Every flavour is measured off one real site (design/mock-references/landing.md). Sizes that differ
// between flavours are tokens (--t-h1, --t-h2, --t-card, --t-lede) so font-size always reads var(--t-*);
// the flavour's radius is --r itself, set once on the page.
const landingBaseCSS = `
.lp{gap:0}
.lp>*+*{margin-top:var(--sec)}
.lp-mn{padding-bottom:var(--sec)}
.lp-fw{flex:none;padding-top:0}
.lp-foot{gap:0}
.lp-mn :is(h1,h2,h3,p,li),.lp-fw :is(p,h2),.lp-tb .brand span,.lp-next{overflow-wrap:anywhere}
.lp-mn :is(a,button,span),.lp-fw a{overflow-wrap:break-word}
.lp-foot .brand{max-width:100%}
.lp-foot .brand span{white-space:normal;line-height:1.15}
.lp-tb{height:auto;overflow:visible;mask:none;animation:none;border-bottom:0;gap:var(--s5)}
.lp-tb nav a.on::after{display:none}
.lp-tb .brand{flex:0 1 auto}
.lp-tb nav{flex:0 1 auto;min-width:0;flex-wrap:wrap}
.lp-tb nav a{flex:0 1 auto;white-space:normal;padding-block:var(--s2)}
.lp-tb .brand span{white-space:normal;line-height:1.15}
.lp-tb .tbr{flex:0 0 auto;max-width:min(18rem,45%);margin-left:auto}
.lp-next{display:inline-flex;align-items:center;justify-content:center;padding-block:var(--s2);text-align:center}
.lp-hero .btn,.lp-head .btn,.lp-plate .btn,.lpb,.lp-ring{white-space:normal;text-align:center;padding-block:var(--s2)}
@media(max-width:40rem){.lp-tb nav{display:none}}
.lp-tag{display:inline-block;font-size:var(--t-sm)}
.lp-head{display:flex;flex-direction:column;align-items:flex-start;gap:var(--s4)}
.lp-head h1{font-size:var(--t-h2);line-height:1.05;text-wrap:balance}
.lp-head .lede{max-width:var(--measure)}
.lp-strip{list-style:none;display:flex;flex-wrap:wrap}
.lpb{display:inline-flex;align-items:center;justify-content:center;gap:var(--s2);min-height:2.5rem;padding:var(--s2) var(--s4);border-radius:var(--r);background:var(--primary);color:var(--on-p);font-size:var(--t-md);font-weight:500}
.lp-ring{display:inline-flex;align-items:center;justify-content:center;min-height:2.5rem;padding:var(--s2) var(--s4);border-radius:999px;box-shadow:inset 0 0 0 1px var(--lp);color:var(--lp);font-size:var(--t-md);font-weight:500}
.lp-foot .lp-links{display:flex;flex-wrap:wrap;align-items:center;gap:var(--s4) var(--s6)}
.lp-foot nav{display:flex;flex-wrap:wrap;gap:var(--s2) var(--s5)}
.lp-foot nav a{color:var(--text);font-size:var(--t-md)}
.lp-foot nav a.on{font-weight:600}
.lp-fine{color:var(--lm);font-size:var(--t-sm)}
.pt h3{line-height:1.25}
.pt .idx{font-variant-numeric:tabular-nums}
.price{font-variant-numeric:tabular-nums}
.plan .per{margin-top:calc(var(--s2) * -1)}
.price.num{font-family:var(--font)}
.plan{display:flex;flex-direction:column;align-items:flex-start;gap:var(--s2)}
.plan h3,.plan p{max-width:none}
.points,.plans{align-items:stretch}
@container (max-width:40rem){.lp-head .btn{width:100%}}
@media(forced-colors:active){.lp-next,.lp-ring,.lp-frame,.lp-pic,.pt,.plan,.plan .btn.ghost,.lp-tag,.lp-plate{border:1px solid CanvasText}}
.lp-tb a:focus-visible,.lp-mn a:focus-visible,.lp-mn button:focus-visible,.lp-fw a:focus-visible{outline-color:var(--lg)}
.lp-plate a:focus-visible,.lp-plate button:focus-visible{outline-color:var(--on-p)}
`

var landingFlavourCSS = map[landingFlavour]string{
	flavourSmooth:  landingSmoothCSS,
	flavourNeon:    landingNeonCSS,
	flavourMinimal: landingMinimalCSS,
	flavourCute:    landingCuteCSS,
}

const landingSmoothCSS = `
@fl{--r:.875rem;--r-sm:.5rem;--t-h1:clamp(2.2rem,1.2rem + 4vw,4.2rem);--t-h2:clamp(1.8rem,1rem + 3.4vw,3.5rem);--t-card:clamp(1.4rem,1.1rem + 1vw,1.75rem);--t-lede:1.1rem;--sec:clamp(4.5rem,9vw,6rem);--tp:clamp(1.75rem,4.4vw,3rem);--gp:clamp(1rem,2vw,1.5rem)}
@fl .lp-tb,@fl .lp-mn{font-family:var(--fb)}
@fl h1,@fl h2,@fl .idx,@fl .price,@fl .brand span{font-family:var(--font)}
@fl .lp-tb{min-height:4.5rem}
@fl .brand i{border-radius:var(--r-sm);background:var(--text);color:var(--bg)}
@fl .brand span{font-size:var(--t-xl);font-weight:400;letter-spacing:-.03em}
@fl .lp-tb nav{margin-inline:auto}
@fl .lp-tb nav a{color:var(--text);font-weight:400}
@fl .lp-next{min-height:2.75rem;padding:var(--s2) var(--s5);border-radius:var(--r);box-shadow:inset 0 0 0 1px var(--text);color:var(--text);font-weight:400}
@fl .lp-mn{padding-top:0}
@fl .lp-tag{padding:var(--s3);border-radius:var(--r-sm);background:var(--plate);color:var(--text);font-size:var(--t-md);line-height:1}
@fl h1,@fl h2{font-weight:400;letter-spacing:-.03em}
@fl h1.display{max-width:none;margin:0;font-size:var(--t-h1);line-height:1.05}
@fl .lede{max-width:none;color:var(--text);font-size:var(--t-lede)}
@fl .lp-hero{display:grid;grid-template-columns:minmax(0,2fr) minmax(0,3fr);gap:var(--gp)}
@fl .lp-hl{display:flex;flex-direction:column;gap:var(--gp)}
@fl .lp-tile{flex:1;display:flex;flex-direction:column;align-items:flex-start;gap:var(--s4);padding:var(--tp);border-radius:var(--r);background:var(--t3);color:var(--text)}
@fl .lp-tile .lede{margin-top:auto;padding-top:var(--s7)}
@fl .lp-cta{position:relative;display:flex;align-items:center;justify-content:space-between;gap:var(--s4);padding:var(--tp);border-radius:var(--r);background:var(--text);color:var(--bg)}
@fl .lp-cta .btn,@fl .lp-cta .lpb{height:auto;padding:0;background:none;color:inherit;font-size:var(--t-xl);font-weight:400;text-align:left;white-space:normal}
@fl .lp-cta .btn::after,@fl .lp-cta .lpb::after{content:"";position:absolute;inset:0;border-radius:var(--r)}
@fl .lp-cta .ic{width:2.25rem;height:2.25rem}
@fl .lp-cta .btn:focus-visible,@fl .lp-cta .lpb:focus-visible{outline-color:var(--bg)}
@fl .lp-cta:has(:focus-visible){outline:2px solid var(--lg);outline-offset:2px}
@fl .lp-plate{display:flex;align-items:center;padding:var(--tp);border-radius:var(--r);background:var(--plate)}
@fl .lp-cards{width:100%;display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:var(--s5);align-items:start}
@fl .lp-card{position:relative;width:100%}
@fl .lp-card svg{width:100%;height:auto}
@fl .lp-card+.lp-card::before{content:"";position:absolute;top:50%;right:100%;width:var(--s5);border-top:1px dashed var(--text);opacity:.4}
@fl .lp-strip{justify-content:center;gap:var(--s3) var(--s7);margin-top:var(--s7)}
@fl .lp-strip li{color:var(--lm);font-size:var(--t-md)}
@fl .points,@fl .plans{gap:var(--gp)}
@fl .pt{display:flex;flex-direction:column;gap:var(--s5);min-height:22rem;padding:var(--tp);border-radius:var(--r);color:var(--text)}
@fl .pt:nth-child(3n+1),@fl .plan:nth-child(3n+1){background:var(--t1)}
@fl .pt:nth-child(3n+2),@fl .plan:nth-child(3n+2){background:var(--t2)}
@fl .pt:nth-child(3n+3),@fl .plan:nth-child(3n+3){background:var(--t3)}
@fl .pt .idx{font-family:var(--font);font-size:var(--t-title);font-weight:400;line-height:1;color:var(--text)}
@fl .pt h3{font-size:var(--t-card);font-weight:400;letter-spacing:normal}
@fl .pt p{margin-top:auto;padding-top:var(--s5);color:var(--text);font-size:var(--t-md)}
@fl .plan{gap:var(--s3);min-height:18rem;padding:var(--tp);border-radius:var(--r);color:var(--text)}
@fl .plan h3{font-size:var(--t-lg);font-weight:400}
@fl .price{font-size:var(--t-title);font-weight:400;letter-spacing:-.02em}
@fl .per{color:var(--text);font-size:var(--t-sm)}
@fl .plan p{margin-bottom:auto;color:var(--text);font-size:var(--t-md)}
@fl .plan .btn.ghost{height:auto;min-height:2.75rem;margin-top:var(--s5);padding:var(--s2) var(--s5);border-radius:var(--r);box-shadow:inset 0 0 0 1px var(--text);font-size:var(--t-md);font-weight:400}
@fl .lp-head{padding-top:var(--s7)}
@fl .lp-head .lede{color:var(--text);font-size:var(--t-lede)}
@fl .lp-head .btn{height:auto;min-height:2.75rem;padding:var(--s2) var(--s5);border-radius:var(--r);background:var(--text);color:var(--bg);font-size:var(--t-md);font-weight:400}
@fl .lp-end{display:grid;grid-template-columns:minmax(0,3fr) minmax(0,2fr);gap:var(--gp)}
@fl .lp-el,@fl .lp-er{display:flex;flex-direction:column;gap:var(--gp)}
@fl .lp-big{flex:1;display:flex;padding:var(--tp);border-radius:var(--r);background:var(--t1);color:var(--text)}
@fl .lp-big h2{max-width:12em;font-size:var(--t-h1);line-height:1.05}
@fl .lp-art{flex:1;min-height:9rem;overflow:hidden;border-radius:var(--r);background:var(--plate)}
@fl .lp-art svg{width:100%;height:100%}
@fl .lp-links{display:flex;flex-direction:column;align-items:flex-start;gap:var(--s5);padding:var(--tp);border-radius:var(--r);background:var(--t3);color:var(--text)}
@fl .lp-foot>.lp-links{flex-direction:row;align-items:center;justify-content:space-between}
@fl .lp-fine{margin-top:var(--s5)}
@container (max-width:56rem){@fl .lp-hero,@fl .lp-end{grid-template-columns:minmax(0,1fr)}@fl .lp-plate{min-height:0}}
@container (max-width:40rem){@fl .pt,@fl .plan{min-height:0}@fl .lp-plate{padding:var(--s4)}@fl .lp-cards{gap:var(--s2)}@fl .lp-tile .lede{padding-top:var(--s5)}}
`

const landingNeonCSS = `
@fl{--r:1rem;--r-sm:.375rem;--t-h1:clamp(2.5rem,1.5rem + 3.2vw,3.5rem);--t-h2:clamp(2rem,1.4rem + 2vw,3rem);--t-card:var(--t-lg);--t-lede:clamp(1.1rem,1rem + .5vw,1.2rem);--sec:clamp(4rem,8vw,5rem)}
@fl .lp-tb{min-height:4.5rem}
@fl .lp-tb nav a{color:var(--text);font-size:var(--t-md);font-weight:500}
@fl .lp-next{min-height:2.375rem;padding:var(--s2) var(--s4);border-radius:999px;box-shadow:inset 0 0 0 1px var(--line);color:var(--text);font-weight:500}
@fl .lp-mn{padding-top:0}
@fl h1,@fl h2{font-weight:500;letter-spacing:-.025em}
@fl .lp-plate{display:flex;flex-direction:column;align-items:center;justify-content:center;gap:var(--s5);min-height:40rem;margin-inline:calc(var(--gutter) * -1 + var(--s2));padding:var(--s8) var(--gutter);border-radius:var(--r);background:var(--primary);color:var(--on-p);text-align:center}
@fl h1.display{max-width:22ch;margin:0;font-size:var(--t-h1);line-height:1}
@fl .lede{max-width:30rem;color:inherit;font-size:var(--t-lede)}
@fl .lp-plate .lp-tag{padding:var(--s1) var(--s3);border-radius:999px;box-shadow:inset 0 0 0 1px var(--on-p);color:var(--on-p)}
@fl .lp-plate .acts-row{justify-content:center;gap:var(--s2);margin-top:var(--s4)}
@fl .lp-plate .btn,@fl .lp-plate .lpb{height:auto;min-height:3rem;padding:var(--s2) var(--s5);border-radius:999px;background:var(--bg);color:var(--text);font-size:var(--t-md);font-weight:500}
@fl .lp-plate .lp-ring{min-height:3rem;padding:var(--s2) var(--s5);color:var(--on-p);box-shadow:inset 0 0 0 1px var(--ln)}
@fl .lp-strip{justify-content:center;gap:var(--s3) var(--s7);margin-top:var(--s5);padding:var(--s5) 0;border-block:1px solid var(--line)}
@fl .lp-strip li{color:var(--lm);font-size:var(--t-lg);font-weight:500}
@fl .lp-cells{position:relative}
@fl .lp-hd{position:absolute;z-index:1;width:var(--s2);height:var(--s2);background:var(--bg);border:1px solid var(--line)}
@fl .lp-hd.a{top:-4px;left:-4px}
@fl .lp-hd.b{top:-4px;right:-4px}
@fl .lp-hd.c{bottom:-4px;left:-4px}
@fl .lp-hd.d{right:-4px;bottom:-4px}
@fl .points,@fl .plans{gap:0;border-right:1px solid var(--line);border-bottom:1px solid var(--line)}
@fl .pt,@fl .plan{display:flex;flex-direction:column;align-items:flex-start;gap:var(--s3);padding:var(--s6);border-top:1px solid var(--line);border-left:1px solid var(--line)}
@fl .lpm{color:var(--lg)}
@fl .lpm svg{width:1.75rem;height:1.75rem}
@fl .pt h3,@fl .plan h3{font-size:var(--t-card);font-weight:500;line-height:1.2;letter-spacing:-.025em}
@fl .pt p,@fl .plan p{color:var(--lm);font-size:var(--t-md)}
@fl .price{font-size:var(--t-title);font-weight:500;letter-spacing:-.025em}
@fl .per{color:var(--lm);font-size:var(--t-sm)}
@fl .plan .btn.ghost{height:auto;min-height:2.375rem;margin-top:var(--s4);padding:var(--s2) var(--s4);border-radius:999px;font-size:var(--t-md);font-weight:500}
@fl .lp-head{align-items:center;padding-top:var(--s7);text-align:center}
@fl .lp-head .lede{color:var(--lm);font-size:var(--t-lede)}
@fl .lp-head .lp-tag{padding:var(--s1) var(--s3);border-radius:999px;box-shadow:inset 0 0 0 1px var(--line);color:var(--lm)}
@fl .lp-head .btn{height:auto;min-height:3rem;padding:var(--s2) var(--s5);border-radius:999px;font-size:var(--t-md);font-weight:500}
@fl .lp-close{justify-content:space-between;min-height:34rem;padding:var(--s8) 0 0}
@fl .lp-ct{flex:1;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:var(--s5);padding:0 var(--gutter)}
@fl .lp-close h2{max-width:20ch;font-size:var(--t-h1);line-height:1}
@fl .lp-fs{list-style:none;display:flex;flex-wrap:wrap;justify-content:center;gap:var(--s2) var(--s7);width:100%;padding:var(--s4) var(--gutter);border-top:1px solid var(--ln);font-size:var(--t-lg)}
@fl .lp-foot{padding-top:var(--s6);border-top:1px solid var(--line)}
@fl .lp-foot .lp-links{justify-content:space-between}
@fl .lp-foot .brand span{font-weight:700;letter-spacing:.02em}
@fl .lp-fine{margin-top:var(--s5)}
@container (max-width:40rem){@fl .lp-plate{align-items:flex-start;min-height:30rem;text-align:left}@fl .lp-ct{align-items:flex-start;padding-inline:var(--s5)}@fl .lp-plate .acts-row,@fl .lp-plate .btn,@fl .lp-plate .lpb{width:100%}@fl .lp-fs{justify-content:flex-start;padding-inline:var(--s5)}@fl .lp-head{align-items:flex-start;text-align:left}}
`

const landingMinimalCSS = `
@fl{--r:.5rem;--r-sm:.375rem;--t-h1:clamp(2.5rem,1.4rem + 3.6vw,4rem);--t-h2:clamp(2rem,1.2rem + 3vw,3.5rem);--t-card:var(--t-xl);--t-lede:var(--t-lg);--sec:clamp(5rem,12vw,8rem)}
@fl .lp-tb{min-height:4rem}
@fl .brand i{border-radius:var(--r-sm);background:var(--text);color:var(--bg)}
@fl .lp-tb nav a{color:var(--lm);font-weight:400}
@fl .lp-tb nav a.on{color:var(--text)}
@media(hover:hover){@fl .lp-tb nav a:hover{color:var(--text)}}
@fl .lp-next{min-height:2rem;padding:var(--s2) var(--s3);border-radius:var(--r-sm);background:var(--surface);box-shadow:0 0 0 1px var(--line);color:var(--text);font-size:var(--t-sm);font-weight:500}
@fl .lp-mn{padding-top:0}
@fl h1,@fl h2{font-weight:400;letter-spacing:-.06em}
@fl .lp-tag{color:var(--lm);font-size:var(--t-sm)}
@fl .lp-hero{display:grid;grid-template-columns:minmax(0,26rem) minmax(0,1fr) minmax(0,12rem);gap:var(--s6);align-items:center;min-height:34rem}
@fl .lp-hc{display:flex;flex-direction:column;align-items:flex-start;gap:var(--s4)}
@fl h1.display{max-width:none;margin:0;font-size:var(--t-h1);line-height:1}
@fl .lede{max-width:none;color:var(--lm);font-size:var(--t-lede)}
@fl .acts-row{gap:var(--s3);margin-top:var(--s4)}
@fl .lp-hero .btn,@fl .lp-head .btn,@fl .lpb{height:auto;min-height:2.5rem;padding:var(--s2) var(--s4);border-radius:999px;background:var(--text);color:var(--bg);font-size:var(--t-md);font-weight:500}
@fl .lp-ring{padding:0 var(--s4);background:var(--surface);box-shadow:0 0 0 1px var(--line);color:var(--text)}
@fl .lp-frame{display:grid;place-items:center;aspect-ratio:3/2;border-radius:var(--r);background:var(--surface);box-shadow:0 0 0 1px var(--line)}
@fl .lp-frame svg{width:46%;height:auto}
@fl .lp-lines{list-style:none;display:flex;flex-direction:column;gap:var(--s3)}
@fl .lp-lines li{color:var(--text);font-size:var(--t-md)}
@fl .lp-strip{display:grid;grid-template-columns:repeat(auto-fit,minmax(9rem,1fr));gap:var(--s4) var(--s6);margin-top:var(--s7)}
@fl .lp-strip li{color:var(--lm);font-size:var(--t-lg);letter-spacing:-.03em}
@fl .points.story{display:flex;flex-direction:column;gap:var(--sec)}
@fl .st{display:grid;grid-template-columns:repeat(12,minmax(0,1fr));gap:var(--s6) var(--s5);align-items:start}
@fl .st h2{grid-column:1/9;font-size:var(--t-h2);line-height:1}
@fl .st .lp-pic{grid-column:1/9;grid-row:2}
@fl .st aside{grid-column:10/13;grid-row:2;align-self:center}
@fl .st:nth-child(even) h2,@fl .st:nth-child(even) .lp-pic{grid-column:5/13}
@fl .st:nth-child(even) aside{grid-column:1/4}
@fl .lp-pic{aspect-ratio:2/1;overflow:hidden;border-radius:var(--r);background:var(--field);box-shadow:0 0 0 1px var(--line)}
@fl .lp-pic svg{width:100%;height:100%}
@fl .lead{max-width:none;color:var(--lm);font-size:var(--t-xl);line-height:1.4;letter-spacing:-.04em}
@fl .lp-meta{margin-top:var(--s4);color:var(--lm);font-size:var(--t-sm)}
@fl .points:not(.story),@fl .plans{gap:var(--s5)}
@fl .points:not(.story) .pt{display:flex;flex-direction:column;gap:var(--s3);overflow:hidden;border-radius:var(--r);background:var(--surface);box-shadow:0 0 0 1px var(--line)}
@fl .points:not(.story) .pt .lp-pic{border-radius:0;box-shadow:none}
@fl .points:not(.story) .pt h3{padding-inline:var(--s5);font-size:var(--t-card);font-weight:400;letter-spacing:-.05em}
@fl .points:not(.story) .pt p{padding:0 var(--s5) var(--s5);color:var(--lm);font-size:var(--t-sm)}
@fl .points:not(.story) .pt h3:last-child{padding-bottom:var(--s5)}
@fl .plan{padding:var(--s5);border-radius:var(--r);background:var(--surface);box-shadow:0 0 0 1px var(--line)}
@fl .plan h3{font-size:var(--t-lg);font-weight:500;letter-spacing:-.02em}
@fl .price{font-size:var(--t-title);font-weight:400;letter-spacing:-.05em}
@fl .per,@fl .plan p{color:var(--lm);font-size:var(--t-sm)}
@fl .plan .btn.ghost{height:auto;min-height:2.5rem;margin-top:var(--s4);padding:var(--s2) var(--s4);border-radius:999px;font-size:var(--t-md);font-weight:500}
@fl .lp-head{padding-top:var(--s7)}
@fl .lp-head .lede{font-size:var(--t-lede)}
@fl .lp-close{display:flex;flex-direction:column;align-items:center;gap:var(--s6);text-align:center}
@fl .lp-close h2{max-width:14ch;font-size:var(--t-h2);line-height:1}
@fl .lp-foot{padding-top:var(--s6);border-top:1px solid var(--line)}
@fl .lp-foot .lp-links{justify-content:space-between}
@fl .lp-fine{margin-top:var(--s5)}
@container (max-width:56rem){@fl .lp-hero{grid-template-columns:minmax(0,1fr);gap:var(--s5);min-height:0;text-align:center}@fl .lp-hc,@fl .lp-lines{align-items:center}@fl .lp-frame{width:100%;max-width:30rem;margin-inline:auto;aspect-ratio:2/1}@fl .st{grid-template-columns:minmax(0,1fr)}@fl .st h2,@fl .st .lp-pic,@fl .st aside,@fl .st:nth-child(even) h2,@fl .st:nth-child(even) .lp-pic,@fl .st:nth-child(even) aside{grid-column:1/-1;grid-row:auto}}
@container (max-width:40rem){@fl .acts-row{flex-direction:column;align-items:stretch;width:100%}@fl .lp-hero .btn,@fl .lp-ring,@fl .lpb{width:100%}@fl .lp-foot .lp-links{flex-direction:column;align-items:flex-start}}
`

const landingCuteCSS = `
@fl{--r:.875rem;--r-sm:.375rem;--r-phone:3rem;--t-h1:clamp(2.4rem,1.2rem + 4vw,4rem);--t-h2:clamp(2rem,1.2rem + 2.6vw,3rem);--t-card:clamp(1.25rem,.8rem + 1.6vw,2rem);--t-lede:clamp(1.1rem,1rem + .5vw,1.25rem);--t-giant:clamp(3rem,1.5rem + 8vw,6rem);--sec:clamp(4.5rem,8vw,7rem);--tp:var(--s5)}
@fl .lp-tb{min-height:4.25rem}
@fl .lp-tb nav a,@fl .lp-next{color:var(--lp);font-size:var(--t-md);font-weight:600}
@fl .lp-mn{padding-top:var(--s6)}
@fl h1,@fl h2{font-weight:400;letter-spacing:-.03em}
@fl .lp-tag{padding:var(--s1) var(--s3);border-radius:999px;box-shadow:inset 0 0 0 1px var(--lp);color:var(--lp);font-weight:600}
@fl .lp-hero{display:flex;flex-direction:column;align-items:center;gap:var(--s5);text-align:center}
@fl h1.display{max-width:18ch;margin:0;font-size:var(--t-h1);line-height:1.05;color:var(--lp)}
@fl .lede{max-width:36rem;color:var(--lp);font-size:var(--t-lede);font-weight:500}
@fl .lp-strip{justify-content:center;gap:var(--s2) var(--s6)}
@fl .lp-strip li{color:var(--lp);font-size:var(--t-lg);font-weight:600}
@fl .acts-row{justify-content:center;gap:var(--s2);margin-top:0}
@fl .lp-hero .btn,@fl .lp-head .btn,@fl .lpb{height:auto;min-height:2.5rem;padding:var(--s2) var(--s5);border-radius:999px;background:var(--primary);color:var(--on-p);font-size:var(--t-md);font-weight:600}
@fl .lp-ring{padding:0 var(--s5);font-weight:600}
@fl .lp-bed{width:100%;aspect-ratio:2/1;margin-top:var(--s5);overflow:hidden;border-radius:var(--r-phone);background:var(--panel)}
@fl .lp-bed svg{width:100%;height:100%}
@fl .lp-bed svg *{vector-effect:non-scaling-stroke}
@fl .points,@fl .plans{gap:var(--s5)}
@fl .points[data-dense]{gap:var(--s2)}
@fl .pt,@fl .plan{--hue:var(--h0);display:flex;flex-direction:column;gap:var(--s3);padding:var(--tp);border:1px solid var(--hue);border-radius:var(--r-sm);color:var(--hue)}
@fl .pt:nth-child(6n+2),@fl .plan:nth-child(6n+2){--hue:var(--h1)}
@fl .pt:nth-child(6n+3),@fl .plan:nth-child(6n+3){--hue:var(--h2)}
@fl .pt:nth-child(6n+4),@fl .plan:nth-child(6n+4){--hue:var(--h3)}
@fl .pt:nth-child(6n+5),@fl .plan:nth-child(6n+5){--hue:var(--h4)}
@fl .pt:nth-child(6n+6),@fl .plan:nth-child(6n+6){--hue:var(--h5)}
@fl .pt:nth-child(4n+1),@fl .plan:nth-child(4n+1){border-top-left-radius:var(--r)}
@fl .pt:nth-child(4n+2),@fl .plan:nth-child(4n+2){border-top-right-radius:var(--r)}
@fl .pt:nth-child(4n+3),@fl .plan:nth-child(4n+3){border-bottom-right-radius:var(--r)}
@fl .pt:nth-child(4n+4),@fl .plan:nth-child(4n+4){border-bottom-left-radius:var(--r)}
@fl .pt{min-height:16rem}
@fl .pt .idx{font-family:var(--font);font-size:var(--t-xl);font-weight:500;line-height:1;color:var(--hue)}
@fl .pt h3{font-size:var(--t-card);font-weight:400;line-height:1.1;letter-spacing:-.02em}
@fl .pt p{margin-top:auto;padding-top:var(--s3);border-top:1px solid var(--hue);color:var(--hue);font-size:var(--t-md);font-weight:500}
@fl .plan h3{font-size:var(--t-lg);font-weight:600}
@fl .price{font-size:var(--t-title);font-weight:400}
@fl .per,@fl .plan p{color:var(--hue);font-size:var(--t-md);font-weight:500}
@fl .plan .btn.ghost{height:auto;min-height:2.25rem;margin-top:var(--s3);padding:var(--s2) var(--s4);border-radius:999px;box-shadow:inset 0 0 0 1px var(--hue);color:var(--hue);font-size:var(--t-md);font-weight:600}
@fl .lp-head{align-items:center;text-align:center}
@fl .lp-head h1{color:var(--lp);font-weight:400}
@fl .lp-head .lede{color:var(--lp);font-size:var(--t-lede);font-weight:500}
@fl .lp-close{display:flex;flex-direction:column;align-items:center;gap:var(--s5);text-align:center}
@fl .lp-close h2{max-width:14ch;font-size:var(--t-giant);line-height:1;color:var(--lt)}
@fl .lp-close .lede{color:var(--lp)}
@fl .lp-foot{padding-top:var(--s6);border-top:1px solid var(--line)}
@fl .lp-foot .lp-links{justify-content:space-between}
@fl .lp-foot nav a{color:var(--lp);font-weight:600}
@fl .lp-fine{margin-top:var(--s5)}
@container (max-width:36rem){@fl .pt{min-height:0;padding:var(--s3)}@fl .lp-bed{aspect-ratio:4/3;border-radius:var(--r)}@fl .lp-foot .lp-links{flex-direction:column;align-items:flex-start}}
`
