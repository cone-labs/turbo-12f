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
