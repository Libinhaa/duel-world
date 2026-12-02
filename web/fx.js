// Synthesized Web Audio TCG Sound Effects (zero external MP3 dependencies)
window.DuelSFX = (function () {
  let enabled = localStorage.getItem('dw_sfx') !== 'off';
  let ctx = null;

  function getCtx() {
    if (!enabled) return null;
    if (!ctx) ctx = new (window.AudioContext || window.webkitAudioContext)();
    if (ctx.state === 'suspended') ctx.resume();
    return ctx;
  }

  function tone(freq, type, dur, vol = 0.12, slideTo = null, delay = 0) {
    const c = getCtx();
    if (!c) return;
    const t = c.currentTime + delay;
    const osc = c.createOscillator();
    const gain = c.createGain();
    osc.type = type;
    osc.frequency.setValueAtTime(freq, t);
    if (slideTo) osc.frequency.exponentialRampToValueAtTime(slideTo, t + dur);
    gain.gain.setValueAtTime(vol, t);
    gain.gain.exponentialRampToValueAtTime(0.001, t + dur);
    osc.connect(gain);
    gain.connect(c.destination);
    osc.start(t);
    osc.stop(t + dur);
  }

  return {
    isEnabled: () => enabled,
    toggle() {
      enabled = !enabled;
      localStorage.setItem('dw_sfx', enabled ? 'on' : 'off');
      if (enabled) this.click();
      return enabled;
    },
    click() { tone(680, 'triangle', 0.06, 0.07, 920); },
    summon() {
      tone(260, 'sine', 0.22, 0.12, 520);
      tone(520, 'triangle', 0.28, 0.09, 780, 0.06);
    },
    attack() {
      tone(160, 'sawtooth', 0.18, 0.13, 55);
      tone(420, 'square', 0.1, 0.06, 120, 0.03);
    },
    packTear() {
      tone(320, 'sawtooth', 0.25, 0.09, 980);
      [523, 659, 784, 1046].forEach((f, i) => tone(f, 'triangle', 0.22, 0.1, null, 0.14 + i * 0.07));
    },
    victory() {
      [523.25, 659.25, 783.99, 1046.5].forEach((f, i) => tone(f, 'triangle', 0.35, 0.12, null, i * 0.09));
    },
    defeat() {
      [330, 293, 246, 196].forEach((f, i) => tone(f, 'sawtooth', 0.28, 0.08, null, i * 0.1));
    },
  };
})();
