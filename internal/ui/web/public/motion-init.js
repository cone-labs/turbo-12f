// Applies a saved "Pause animations" choice (MotionPauseToggle) before the first paint, so a kerb never starts moving
// for a reader who paused it. Same code as motionPauseScript in src/lib/motion.ts; the CSP allows no inline script.
try{if(localStorage.getItem("motion")==="paused")document.documentElement.dataset.motion="paused"}catch{}
