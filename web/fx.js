// Synthesized Web Audio TCG Duel Sound Effects (zero external MP3 dependencies)
window.DuelSFX = (function () {
  let enabled = localStorage.getItem('dw_sfx') !== 'off';
  let ctx = null;
  let noiseBuf = null;

  function getCtx() {
    if (!enabled) return null;
    if (!ctx) ctx = new (window.AudioContext || window.webkitAudioContext)();
    if (ctx.state === 'suspended') ctx.resume();
    return ctx;
  }

  function getNoiseBuffer(c) {
    if (noiseBuf && noiseBuf.sampleRate === c.sampleRate) return noiseBuf;
    const len = Math.floor(c.sampleRate * 0.5);
    const buf = c.createBuffer(1, len, c.sampleRate);
    const data = buf.getChannelData(0);
    for (let i = 0; i < len; i++) data[i] = Math.random() * 2 - 1;
    noiseBuf = buf;
    return buf;
  }

  function tone(freq, type, dur, vol = 0.12, slideTo = null, delay = 0) {
    const c = getCtx();
    if (!c) return;
    const t = c.currentTime + delay;
    const osc = c.createOscillator();
    const gain = c.createGain();
    osc.type = type;
    osc.frequency.setValueAtTime(Math.max(20, freq), t);
    if (slideTo) osc.frequency.exponentialRampToValueAtTime(Math.max(20, slideTo), t + dur);
    gain.gain.setValueAtTime(Math.max(0.0001, vol), t);
    gain.gain.exponentialRampToValueAtTime(0.0008, t + dur);
    osc.connect(gain);
    gain.connect(c.destination);
    osc.start(t);
    osc.stop(t + dur + 0.01);
  }

  function noise(dur, vol = 0.1, filterType = 'bandpass', freq = 1200, slideTo = null, delay = 0) {
    const c = getCtx();
    if (!c) return;
    const t = c.currentTime + delay;
    const src = c.createBufferSource();
    src.buffer = getNoiseBuffer(c);
    const filter = c.createBiquadFilter();
    filter.type = filterType;
    filter.frequency.setValueAtTime(freq, t);
    if (slideTo) filter.frequency.exponentialRampToValueAtTime(Math.max(40, slideTo), t + dur);
    const gain = c.createGain();
    gain.gain.setValueAtTime(Math.max(0.0001, vol), t);
    gain.gain.exponentialRampToValueAtTime(0.0008, t + dur);
    src.connect(filter);
    filter.connect(gain);
    gain.connect(c.destination);
    src.start(t);
    src.stop(t + dur + 0.01);
  }

  return {
    isEnabled: () => enabled,
    toggle() {
      enabled = !enabled;
      localStorage.setItem('dw_sfx', enabled ? 'on' : 'off');
      if (enabled) this.click();
      return enabled;
    },
    click() {
      tone(680, 'triangle', 0.055, 0.07, 940);
    },
    zoom() {
      tone(520, 'sine', 0.07, 0.06, 860);
      tone(860, 'triangle', 0.06, 0.04, 1180, 0.03);
    },
    error() {
      tone(190, 'sawtooth', 0.11, 0.09, 130);
      tone(145, 'square', 0.12, 0.07, 105, 0.07);
    },
    cardDraw() {
      // Crisp card slide & flick
      noise(0.11, 0.09, 'highpass', 1800, 4200);
      tone(540, 'triangle', 0.06, 0.05, 880, 0.03);
    },
    cardSet() {
      // Tactile face-down thud onto the playmat
      noise(0.08, 0.11, 'lowpass', 700, 180);
      tone(175, 'sine', 0.11, 0.12, 72);
      tone(320, 'triangle', 0.05, 0.05, 160, 0.02);
    },
    summon() {
      // Holographic monster materialization
      noise(0.16, 0.06, 'bandpass', 900, 2600);
      tone(280, 'sine', 0.22, 0.11, 560);
      tone(560, 'triangle', 0.24, 0.09, 840, 0.05);
    },
    tributeSummon() {
      // Dramatic golden tribute swell + impact boom
      tone(140, 'sawtooth', 0.26, 0.11, 420);
      [392, 523.25, 659.25, 783.99, 1046.5].forEach((f, i) =>
        tone(f, 'triangle', 0.24, 0.09, f * 1.04, 0.05 + i * 0.045)
      );
      noise(0.22, 0.12, 'lowpass', 950, 140, 0.2);
      tone(95, 'sine', 0.28, 0.15, 42, 0.2);
    },
    spellActivate() {
      // Mystical emerald crystalline sweep
      [587.33, 739.99, 880, 1174.66, 1479.98].forEach((f, i) =>
        tone(f, 'sine', 0.22, 0.075, f * 1.06, i * 0.038)
      );
      noise(0.24, 0.05, 'bandpass', 2400, 5200, 0.02);
    },
    trapActivate() {
      // Iconic sharp metallic Trap Card flip & Chain Link ping
      tone(1320, 'sawtooth', 0.09, 0.1, 2640);
      tone(1760, 'square', 0.18, 0.08, 980, 0.05);
      noise(0.14, 0.09, 'highpass', 2600, 6000, 0.02);
      tone(2093, 'triangle', 0.22, 0.09, 1568, 0.11);
    },
    attack() {
      // Energy slash whoosh + punchy impact
      noise(0.15, 0.12, 'bandpass', 1900, 320);
      tone(240, 'sawtooth', 0.16, 0.13, 58);
      tone(520, 'square', 0.09, 0.07, 130, 0.03);
    },
    directAttack() {
      // Heavy cinematic beam + deep sub-bass hit
      noise(0.24, 0.15, 'bandpass', 2400, 220);
      tone(320, 'sawtooth', 0.22, 0.14, 48);
      tone(110, 'sine', 0.3, 0.17, 38, 0.06);
      tone(680, 'square', 0.12, 0.07, 160, 0.04);
    },
    destroy() {
      // Monster hologram shatter explosion
      noise(0.28, 0.14, 'lowpass', 1800, 180);
      tone(150, 'sawtooth', 0.22, 0.11, 44);
      tone(980, 'triangle', 0.08, 0.05, 360, 0.03);
      tone(740, 'triangle', 0.09, 0.04, 240, 0.08);
    },
    lpDrop() {
      // Classic Yu-Gi-Oh! rapid electronic LP counter tick-down
      for (let i = 0; i < 6; i++) {
        tone(960 - i * 65, 'square', 0.035, 0.045, 760 - i * 65, i * 0.042);
      }
    },
    changePos() {
      // Mechanical battle-position flip swish
      noise(0.09, 0.07, 'bandpass', 1400, 2800);
      tone(420, 'triangle', 0.09, 0.08, 660);
    },
    targetLock() {
      // Tactical radar lock-on double-beep
      tone(880, 'sine', 0.05, 0.07, 1100);
      tone(1320, 'sine', 0.07, 0.08, 1320, 0.055);
    },
    turnChange() {
      // Phase-shift chime
      tone(440, 'triangle', 0.14, 0.08, 554.37);
      tone(659.25, 'sine', 0.18, 0.08, 880, 0.07);
    },
    packTear() {
      noise(0.2, 0.1, 'bandpass', 1600, 4800);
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
