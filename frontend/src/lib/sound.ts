import { writable, get } from 'svelte/store';

function getInitialSound(): boolean {
	if (typeof window !== 'undefined') {
		const saved = localStorage.getItem('splendor_sound');
		if (saved === 'false') return false;
	}
	return true;
}

export const soundEnabled = writable<boolean>(getInitialSound());

export function toggleSound() {
	soundEnabled.update((curr) => {
		const next = !curr;
		if (typeof window !== 'undefined') {
			localStorage.setItem('splendor_sound', String(next));
		}
		if (next) {
			unlockAudio();
		}
		return next;
	});
}

let audioCtx: AudioContext | null = null;

function getAudioContext(): AudioContext | null {
	if (typeof window === 'undefined') return null;
	const Ctx =
		window.AudioContext ||
		(window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
	if (!Ctx) return null;
	if (!audioCtx) {
		audioCtx = new Ctx();
	}
	return audioCtx;
}

export function unlockAudio() {
	const ctx = getAudioContext();
	if (ctx && ctx.state === 'suspended') {
		ctx.resume().catch(() => {});
	}
}

/**
 * Memainkan nada lonceng lembut (E5 -> A5) saat giliran pemain aktif.
 */
export function playTurnChime() {
	if (!get(soundEnabled)) return;
	const ctx = getAudioContext();
	if (!ctx) return;

	if (ctx.state === 'suspended') {
		ctx.resume().catch(() => {});
	}

	const now = ctx.currentTime;
	const notes = [
		{ freq: 659.25, start: 0, duration: 0.28 }, // E5
		{ freq: 880.0, start: 0.12, duration: 0.45 } // A5
	];

	for (const note of notes) {
		const osc = ctx.createOscillator();
		const gain = ctx.createGain();

		osc.type = 'sine';
		osc.frequency.setValueAtTime(note.freq, now + note.start);

		gain.gain.setValueAtTime(0.0001, now + note.start);
		gain.gain.linearRampToValueAtTime(0.16, now + note.start + 0.02);
		gain.gain.exponentialRampToValueAtTime(0.0001, now + note.start + note.duration);

		osc.connect(gain);
		gain.connect(ctx.destination);

		osc.start(now + note.start);
		osc.stop(now + note.start + note.duration + 0.02);
	}
}
