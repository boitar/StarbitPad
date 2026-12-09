let context: AudioContext | null = null;

function audioContext(): AudioContext | null {
  if (typeof window === "undefined" || !("AudioContext" in window)) return null;
  context ??= new AudioContext();
  if (context.state === "suspended") void context.resume();
  return context;
}

function tone(enabled: boolean, frequency: number, startAt: number, duration: number, volume: number) {
  if (!enabled) return;
  const audio = audioContext();
  if (!audio) return;
  const oscillator = audio.createOscillator();
  const gain = audio.createGain();
  oscillator.type = "triangle";
  oscillator.frequency.setValueAtTime(frequency, startAt);
  gain.gain.setValueAtTime(0.0001, startAt);
  gain.gain.linearRampToValueAtTime(volume, startAt + Math.min(.004, duration / 3));
  gain.gain.exponentialRampToValueAtTime(0.0001, startAt + duration);
  oscillator.connect(gain);
  gain.connect(audio.destination);
  oscillator.start(startAt);
  oscillator.stop(startAt + duration + .002);
}

export function playClick(enabled: boolean) {
  const audio = enabled ? audioContext() : null;
  if (audio) tone(true, 740, audio.currentTime, .025, .045);
}

export function playMappingSaved(enabled: boolean) {
  const audio = enabled ? audioContext() : null;
  if (!audio) return;
  tone(true, 659.25, audio.currentTime, .075, .07);
  tone(true, 987.77, audio.currentTime + .092, .09, .065);
}

export function playScaleTick(enabled: boolean, level: number) {
  const audio = enabled ? audioContext() : null;
  if (!audio) return;
  const clamped = Math.min(10, Math.max(1, Math.round(level)));
  tone(true, 370 * 2 ** ((clamped - 1) / 12), audio.currentTime, .028, .038);
}
