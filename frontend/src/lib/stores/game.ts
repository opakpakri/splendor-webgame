import { writable } from 'svelte/store';

export type GemColor = 'diamond' | 'sapphire' | 'emerald' | 'ruby' | 'onyx' | 'gold';
export const STANDARD_GEMS: GemColor[] = ['diamond', 'sapphire', 'emerald', 'ruby', 'onyx'];
export const ALL_GEMS: GemColor[] = ['diamond', 'sapphire', 'emerald', 'ruby', 'onyx', 'gold'];

export type GemSet = Record<GemColor, number>;

export interface Card {
	id: string;
	tier: number;
	points: number;
	discount: GemColor;
	cost: Partial<Record<GemColor, number>>;
}

export interface Noble {
	id: string;
	name: string;
	points: number;
	requirements: Partial<Record<GemColor, number>>;
}

export interface ChatMessage {
	player_id: string;
	username: string;
	text: string;
	sent_at: number;
}

export interface Player {
	id: string;
	username: string;
	is_host: boolean;
	is_bot?: boolean;
	bot_difficulty?: 'easy' | 'normal' | 'hard';
	connected: boolean;
	score: number;
	tokens: GemSet;
	bonuses: GemSet;
	reserved_count: number;
	nobles: Noble[];
	card_count: number;
	play_time_sec: number;
}

export type RoomPhase = 'LOBBY' | 'PLAYING' | 'DISCARD_EXCESS' | 'FINAL_ROUND' | 'FINISHED';

export interface Room {
	code: string;
	phase: RoomPhase;
	target_points: number;
	max_players: number;
	hide_opponent_chips: boolean;
	turn_time_limit_sec?: number;
	has_password?: boolean;
	terminate_votes: string[];
	terminate_vote_expires_at?: number;
	terminate_vote_cooldowns?: Record<string, number>;
	players: Player[];
	turn_index: number;
	round: number;
	bank: GemSet;
	nobles: Noble[];
	board_tier1: (Card | null)[];
	board_tier2: (Card | null)[];
	board_tier3: (Card | null)[];
	winner_id?: string;
	logs: string[];
	chats: ChatMessage[];
	started_at?: number;
	finished_at?: number;
	turn_started_at?: number;
}

export interface GameState {
	connected: boolean;
	connecting: boolean;
	disconnected: boolean;
	room: Room | null;
	deckCounts: [number, number, number];
	myReserved: Card[];
	myPlayerID: string;
	error: string | null;
}

export const GEM_META: Record<
	GemColor,
	{ label: string; bg: string; text: string; border: string; ring: string }
> = {
	diamond: {
		label: 'Berlian',
		bg: 'bg-[#F4F4F0]',
		text: 'text-[#181A1F]',
		border: 'border-[#D4D4D0]',
		ring: 'ring-[#F4F4F0]/50'
	},
	sapphire: {
		label: 'Safir',
		bg: 'bg-[#1D63DC]',
		text: 'text-white',
		border: 'border-[#60A5FA]',
		ring: 'ring-[#1D63DC]/50'
	},
	emerald: {
		label: 'Zamrud',
		bg: 'bg-[#15803D]',
		text: 'text-white',
		border: 'border-[#4ADE80]',
		ring: 'ring-[#15803D]/50'
	},
	ruby: {
		label: 'Rubi',
		bg: 'bg-[#DC2626]',
		text: 'text-white',
		border: 'border-[#F87171]',
		ring: 'ring-[#DC2626]/50'
	},
	onyx: {
		label: 'Oniks',
		bg: 'bg-[#27272A]',
		text: 'text-[#F4F4F0]',
		border: 'border-[#A1A1AA]',
		ring: 'ring-[#A1A1AA]/50'
	},
	gold: {
		label: 'Emas',
		bg: 'bg-[#EAB308]',
		text: 'text-[#181A1F]',
		border: 'border-[#FEF08A]',
		ring: 'ring-[#EAB308]/50'
	}
};

export const gameStore = writable<GameState>({
	connected: false,
	connecting: false,
	disconnected: false,
	room: null,
	deckCounts: [0, 0, 0],
	myReserved: [],
	myPlayerID: '',
	error: null
});

let ws: WebSocket | null = null;
let intentionalClose = false;
let errorTimer: ReturnType<typeof setTimeout> | null = null;

function setError(msg: string | null) {
	gameStore.update((s) => ({ ...s, error: msg }));
	if (errorTimer) clearTimeout(errorTimer);
	if (msg) {
		errorTimer = setTimeout(() => {
			gameStore.update((s) => ({ ...s, error: null }));
		}, 4500);
	}
}

export function getOrCreateSessionToken(): string {
	if (typeof window === 'undefined') return '';
	let token = sessionStorage.getItem('splendor_session_token');
	if (!token) {
		token =
			typeof crypto !== 'undefined' && crypto.randomUUID
				? crypto.randomUUID()
				: Math.random().toString(36).slice(2) + Date.now().toString(36);
		sessionStorage.setItem('splendor_session_token', token);
	}
	return token;
}

export function getSavedUsername(): string {
	if (typeof window === 'undefined') return '';
	return sessionStorage.getItem('splendor_username') || '';
}

export function saveUsername(username: string) {
	if (typeof window !== 'undefined') {
		sessionStorage.setItem('splendor_username', username.trim());
	}
}

export function getSavedRoomPassword(roomCode: string): string {
	if (typeof window === 'undefined') return '';
	return sessionStorage.getItem(`splendor_room_pw_${roomCode.toUpperCase().trim()}`) || '';
}

export function saveRoomPassword(roomCode: string, password: string) {
	if (typeof window !== 'undefined') {
		const key = `splendor_room_pw_${roomCode.toUpperCase().trim()}`;
		const clean = password.trim();
		if (clean) {
			sessionStorage.setItem(key, clean);
		} else {
			sessionStorage.removeItem(key);
		}
	}
}

export function connectAndJoin(roomCode: string, username: string, password?: string) {
	if (typeof window === 'undefined') return;
	disconnect();

	const sessionToken = getOrCreateSessionToken();
	saveUsername(username);
	const resolvedPassword =
		password !== undefined ? password.trim() : getSavedRoomPassword(roomCode);
	if (password !== undefined) {
		saveRoomPassword(roomCode, resolvedPassword);
	}

	intentionalClose = false;
	gameStore.update((s) => ({ ...s, connecting: true, disconnected: false, error: null }));

	const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
	const wsUrl = `${protocol}//${window.location.host}/ws`;
	ws = new WebSocket(wsUrl);

	ws.onopen = () => {
		gameStore.update((s) => ({ ...s, connected: true, connecting: false, disconnected: false }));
		sendRaw('JOIN_ROOM', {
			room_code: roomCode.toUpperCase().trim(),
			username: username.trim(),
			session_token: sessionToken,
			password: resolvedPassword
		});
	};

	ws.onmessage = (event) => {
		try {
			const msg = JSON.parse(event.data);
			if (msg.type === 'STATE_SYNC') {
				gameStore.update((s) => ({
					...s,
					room: msg.room,
					deckCounts: msg.deck_counts || [0, 0, 0],
					myReserved: msg.my_reserved || [],
					myPlayerID: msg.my_player_id || s.myPlayerID
				}));
			} else if (msg.type === 'ERROR') {
				setError(msg.message || 'Terjadi kesalahan');
			}
		} catch {
			// Abaikan pesan tidak valid
		}
	};

	ws.onclose = () => {
		const wasIntentional = intentionalClose;
		gameStore.update((s) => ({
			...s,
			connected: false,
			connecting: false,
			disconnected: !wasIntentional
		}));
	};

	ws.onerror = () => {
		setError('Koneksi WebSocket terputus');
	};
}

export function disconnect() {
	intentionalClose = true;
	if (ws) {
		ws.close();
		ws = null;
	}
	gameStore.update((s) => ({
		...s,
		connected: false,
		connecting: false,
		disconnected: false,
		room: null,
		myReserved: [],
		myPlayerID: ''
	}));
}

function sendRaw(type: string, payload: unknown) {
	if (!ws || ws.readyState !== WebSocket.OPEN) {
		setError('Belum terhubung ke server');
		return;
	}
	ws.send(JSON.stringify({ type, payload }));
}

export function startGame() {
	sendRaw('START_GAME', {});
}

export function leaveRoom() {
	if (ws && ws.readyState === WebSocket.OPEN) {
		ws.send(JSON.stringify({ type: 'LEAVE_ROOM', payload: {} }));
	}
	disconnect();
}

export function addBot(difficulty: 'easy' | 'normal' | 'hard') {
	sendRaw('ADD_BOT', { difficulty });
}

export function removeBot(botId: string) {
	sendRaw('REMOVE_BOT', { bot_id: botId });
}

export function takeTokens(tokens: GemColor[]) {
	sendRaw('TAKE_TOKENS', { tokens });
}

export function reserveCard(source: 'BOARD' | 'DECK', tier: number, slotIndex: number) {
	sendRaw('RESERVE_CARD', { source, tier, slot_index: slotIndex });
}

export function buyCard(source: 'BOARD' | 'RESERVED', tier: number, slotIndex: number) {
	sendRaw('BUY_CARD', { source, tier, slot_index: slotIndex });
}

export function discardTokens(tokens: GemColor[]) {
	sendRaw('DISCARD_TOKENS', { tokens });
}

export function voteTerminate(agree: boolean) {
	sendRaw('VOTE_TERMINATE', { agree });
}

export function sendChat(text: string) {
	const clean = text.trim();
	if (!clean) return;
	sendRaw('SEND_CHAT', { text: clean });
}

export function totalTokens(tokens: Partial<Record<GemColor, number>>): number {
	return ALL_GEMS.reduce((sum, g) => sum + (tokens[g] || 0), 0);
}

export function calculatePaymentPreview(
	player: Player | undefined,
	card: Card
): { affordable: boolean; payment: Partial<Record<GemColor, number>> } {
	if (!player) return { affordable: false, payment: {} };
	const payment: Partial<Record<GemColor, number>> = {};
	let goldNeeded = 0;

	for (const color of STANDARD_GEMS) {
		const cost = card.cost[color] || 0;
		if (cost <= 0) continue;
		const discounted = Math.max(0, cost - (player.bonuses[color] || 0));
		if (discounted <= 0) continue;

		const avail = player.tokens[color] || 0;
		if (avail >= discounted) {
			payment[color] = discounted;
		} else {
			if (avail > 0) payment[color] = avail;
			goldNeeded += discounted - avail;
		}
	}

	if (goldNeeded > (player.tokens.gold || 0)) {
		return { affordable: false, payment: {} };
	}
	if (goldNeeded > 0) {
		payment.gold = goldNeeded;
	}
	return { affordable: true, payment };
}
