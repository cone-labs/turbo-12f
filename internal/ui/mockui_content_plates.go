package ui

// A plate is the stand-in for a photograph or an illustration: one SVG that is itself the media region of its card.
// The generators are in mockui_content_art.go; this file is the stylesheet they draw with.
//
// Colours come from custom properties set by contentVars: --q0..--q4 are primary, secondary, accent, text and
// background; --qd and --ql the dark and the light of the page; --o0..--o2 the colour that reads on each of the first
// three; --gr0..--gr8 and --sh0..--sh10 the print palette; --pp the paper of a cover and --pt0, --pt2 its tints.

var plateArtCSS = `:root{--disp:` + fontStacks["display"] + `}
/*flavour:art*/
.pl{display:block;width:100%;height:auto;max-width:none}
.defs{position:absolute}
.pl .g0{fill:var(--gr0)}.pl .g1{fill:var(--gr1)}.pl .g2{fill:var(--gr2)}.pl .g3{fill:var(--gr3)}.pl .g4{fill:var(--gr4)}.pl .g5{fill:var(--gr5)}.pl .g6{fill:var(--gr6)}.pl .g7{fill:var(--gr7)}.pl .g8{fill:var(--gr8)}
.pl .s0{fill:var(--sh0)}.pl .s1{fill:var(--sh1)}.pl .s2{fill:var(--sh2)}.pl .s3{fill:var(--sh3)}.pl .s4{fill:var(--sh4)}.pl .s5{fill:var(--sh5)}.pl .s6{fill:var(--sh6)}.pl .s7{fill:var(--sh7)}.pl .s8{fill:var(--sh8)}.pl .s9{fill:var(--sh9)}.pl .s10{fill:var(--sh10)}
.pl .mu{mix-blend-mode:multiply}
.pl:not([data-art]){isolation:isolate}

.pl .k0{fill:var(--q0)}.pl .k1{fill:var(--q1)}.pl .k2{fill:var(--q2)}.pl .k3{fill:var(--qd)}.pl .k4{fill:var(--ql)}.pl .kf{fill:var(--pp)}.pl .k0t{fill:var(--pt0)}.pl .k2t{fill:var(--pt2)}
.pl .k3t{fill:var(--qd);fill-opacity:.8}.pl .sl{fill:var(--qd);fill-opacity:.55}
.pl .wm{font-family:var(--disp);font-weight:800;fill:var(--ql)}
.pl .wm.c{text-anchor:middle}.pl .wm.dim{fill-opacity:.5}
.pl .x0{fill:var(--o0)}.pl .x1{fill:var(--o1)}.pl .x2{fill:var(--o2)}.pl .x3{fill:var(--ql)}.pl .xw{fill:#fff}
.pl .sx{font-family:var(--disp);font-weight:700;fill:var(--qd)}
.pl .sp{font-family:ui-serif,Georgia,serif;font-weight:600;fill:var(--qd)}
.pl .mk.f0{fill:var(--o0);stroke:var(--o0)}.pl .mk.f1{fill:var(--o1);stroke:var(--o1)}.pl .mk.f2{fill:var(--o2);stroke:var(--o2)}
.pl .mk .cut{stroke:none}.pl .mk.f0 .cut{fill:var(--q0)}.pl .mk.f1 .cut{fill:var(--q1)}.pl .mk.f2 .cut{fill:var(--q2)}
.pl .st1{stroke:var(--o1)}

.pl[data-art=ln] .o{fill:none;stroke:var(--muted);stroke-opacity:.5;stroke-width:.4;stroke-linecap:round}
.pl[data-art=ln] .o.t{stroke-opacity:.9}.pl[data-art=ln] .dsh{stroke-dasharray:1.6 1.6}
.pl[data-art=ln] .d{fill:var(--muted)}.pl[data-art=ln] .a{fill:var(--primary)}.pl[data-art=ln] .w{fill:var(--text)}
.pl[data-art=ln] .lt{font-family:var(--font);font-weight:600;fill:var(--text);fill-opacity:.85}

.pl[data-art=ch] .pn{fill:var(--field)}.pl[data-art=ch] .card{fill:var(--bg)}
.pl[data-art=ch] .ax{fill:none;stroke:var(--muted);stroke-width:.5}.pl[data-art=ch] .bars rect{fill:var(--q0)}.pl[data-art=ch] .tk rect{fill:var(--muted);fill-opacity:.5}
.pl[data-art=dv] .pn{fill:var(--field)}.pl[data-art=dv] .m{fill:var(--q3);fill-opacity:.14}
/*end:art*/
`
