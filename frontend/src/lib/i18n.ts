import { writable, derived } from 'svelte/store';
import type { GemColor } from './stores/game';

export type Lang = 'id' | 'en';

function getInitialLang(): Lang {
	if (typeof window !== 'undefined') {
		const saved = localStorage.getItem('splendor_lang');
		if (saved === 'id' || saved === 'en') return saved;
	}
	return 'id';
}

export const lang = writable<Lang>(getInitialLang());

export function setLang(next: Lang) {
	lang.set(next);
	if (typeof window !== 'undefined') {
		localStorage.setItem('splendor_lang', next);
	}
}

export function toggleLang() {
	lang.update((curr) => {
		const next: Lang = curr === 'id' ? 'en' : 'id';
		if (typeof window !== 'undefined') {
			localStorage.setItem('splendor_lang', next);
		}
		return next;
	});
}

const translations = {
	id: {
		gems: {
			diamond: 'Berlian',
			sapphire: 'Safir',
			emerald: 'Zamrud',
			ruby: 'Rubi',
			onyx: 'Oniks',
			gold: 'Emas'
		} as Record<GemColor, string>,
		lobbySubtitle: 'Tactile Tabletop • Bermain Lintas Perangkat Tanpa Login',
		playerNameLabel: 'Nama Pemain (Guest)',
		playerNamePlaceholder: 'Contoh: Opak',
		targetPointsLabel: 'Target Poin Menang',
		targetPointsHint: '15 – 50 poin (standar 15)',
		deckScaleInfo: 'Stok dek otomatis',
		targetBadge: 'Target',
		createRoom: 'Buat Room Baru',
		creatingRoom: 'Membuat Room...',
		orJoinRoom: 'atau gabung room',
		roomCodePlaceholder: 'Kode Room (SPL-89X)',
		join: 'Gabung',
		errEnterName: 'Masukkan username terlebih dahulu.',
		errEnterCode: 'Masukkan kode room (misal: SPL-89X).',
		errCreateRoom: 'Gagal membuat room.',
		errRoomNotFound: 'Room tidak ditemukan atau sudah berakhir.',
		errCheckRoom: 'Gagal memeriksa room.',
		joinRoomTitle: 'Gabung Room',
		joinRoomDesc: 'Masukkan nama tampilan Anda untuk masuk ke meja.',
		yourNamePlaceholder: 'Nama Anda',
		enterTable: 'Masuk Meja',
		connectingToRoom: 'Menghubungkan ke room',
		backToLobby: 'Kembali ke Lobby',
		roomCodeLabel: 'Kode Room',
		copyLink: 'Salin Link',
		copied: 'Disalin!',
		linkCopied: 'Link Disalin!',
		playersLabel: 'Pemain',
		minPlayers: 'Minimal 2 pemain',
		youBadge: 'Anda',
		leave: 'Keluar',
		waitingPlayers: 'Menunggu Pemain Lain...',
		startGame: 'Mulai Permainan',
		waitingHost: 'Menunggu host memulai permainan...',
		discardTokenBadge: 'Buang Token',
		yourTurn: 'Giliran Anda',
		yourTurnPopupTitle: 'Giliran Anda!',
		yourTurnPopupSub: 'Ambil token, beli, atau simpan kartu',
		turnOf: 'Giliran',
		finalRound: 'Ronde Terakhir',
		leftSuffix: 'sisa',
		emptySlot: 'Habis',
		clickToReserveDeck: 'Klik untuk Reserve tertutup Tier',
		deckTier: 'Dek Tier',
		affordableTip: 'Dapat dibeli',
		permanentDiscount: 'Diskon permanen',
		levelLabel: 'Level',
		ptsLabel: 'Poin',
		hiddenDeck: 'Dek Tertutup',
		deckReserveDesc: 'Ambil 1 kartu acak secara tertutup dari dek Level {tier} dan simpan ke slot cadangan Anda.',
		payPrefix: 'Bayar',
		freeDiscount: 'Gratis (tertutup diskon)',
		cannotAfford: 'Token dan diskon Anda belum mencukupi untuk membeli kartu ini.',
		buyCard: 'Beli kartu ini',
		reservedFull: 'Slot cadangan penuh (3/3)',
		reserveWithGold: 'Simpan + ambil 1 emas',
		reserveNoGold: 'Simpan kartu (stok emas habis)',
		cancel: 'Batal',
		goldHint: 'Emas (Wild) didapat saat Reserve kartu',
		stockLabel: 'stok',
		pickHint: 'Pilih 3 beda / 2 sama',
		pickHintDesktop: 'Pilih 3 warna berbeda, atau 2 warna sama.',
		waitingTurn: 'Menunggu giliran...',
		waitingOtherTurn: 'Menunggu giliran pemain lain...',
		selectedLabel: 'Dipilih:',
		clickToRemove: 'Klik untuk hapus',
		takeShort: 'Ambil',
		takeChips: 'Ambil Token',
		turnTag: 'GILIRAN',
		movesTitle: 'Moves',
		gameBegins: 'Permainan dimulai.',
		toGo: 'lagi',
		reachedTarget: 'target tercapai',
		discardLabel: 'Buang',
		discardAction: 'Buang',
		emptyReserved: 'kosong',
		gameOverTitle: 'Permainan Selesai!',
		winnerLabel: 'Pemenang:',
		cardsUnit: 'kartu',
		backToMainLobby: 'Kembali ke Lobby Utama'
	},
	en: {
		gems: {
			diamond: 'Diamond',
			sapphire: 'Sapphire',
			emerald: 'Emerald',
			ruby: 'Ruby',
			onyx: 'Onyx',
			gold: 'Gold'
		} as Record<GemColor, string>,
		lobbySubtitle: 'Tactile Tabletop • Cross-Device Play Without Login',
		playerNameLabel: 'Player Name (Guest)',
		playerNamePlaceholder: 'e.g. Alex',
		targetPointsLabel: 'Target Win Points',
		targetPointsHint: '15 – 50 points (standard 15)',
		deckScaleInfo: 'Auto deck scaling',
		targetBadge: 'Target',
		createRoom: 'Create New Room',
		creatingRoom: 'Creating Room...',
		orJoinRoom: 'or join a room',
		roomCodePlaceholder: 'Room Code (SPL-89X)',
		join: 'Join',
		errEnterName: 'Please enter your username first.',
		errEnterCode: 'Please enter a room code (e.g. SPL-89X).',
		errCreateRoom: 'Failed to create room.',
		errRoomNotFound: 'Room not found or has ended.',
		errCheckRoom: 'Failed to check room.',
		joinRoomTitle: 'Join Room',
		joinRoomDesc: 'Enter your display name to join the table.',
		yourNamePlaceholder: 'Your Name',
		enterTable: 'Join Table',
		connectingToRoom: 'Connecting to room',
		backToLobby: 'Back to Lobby',
		roomCodeLabel: 'Room Code',
		copyLink: 'Copy Link',
		copied: 'Copied!',
		linkCopied: 'Link Copied!',
		playersLabel: 'Players',
		minPlayers: 'Minimum 2 players',
		youBadge: 'You',
		leave: 'Quit',
		waitingPlayers: 'Waiting for Players...',
		startGame: 'Start Game',
		waitingHost: 'Waiting for host to start the game...',
		discardTokenBadge: 'Discard Chips',
		yourTurn: 'Your turn',
		yourTurnPopupTitle: 'Your Turn!',
		yourTurnPopupSub: 'Take chips, buy, or reserve a card',
		turnOf: 'Turn:',
		finalRound: 'Final Round',
		leftSuffix: 'left',
		emptySlot: 'Empty',
		clickToReserveDeck: 'Click to blind-reserve Tier',
		deckTier: 'Tier Deck',
		affordableTip: 'Affordable',
		permanentDiscount: 'Permanent discount',
		levelLabel: 'Level',
		ptsLabel: 'Pts',
		hiddenDeck: 'Hidden Deck',
		deckReserveDesc: 'Draw 1 random face-down card from the Level {tier} deck and keep it in your reserved hand.',
		payPrefix: 'Pay',
		freeDiscount: 'Free (covered by discounts)',
		cannotAfford: 'You cannot afford this card yet.',
		buyCard: 'Buy this card',
		reservedFull: 'Reserved slots full (3/3)',
		reserveWithGold: 'Reserve + take a gold',
		reserveNoGold: 'Reserve card (no gold left)',
		cancel: 'Cancel',
		goldHint: 'Gold (Wild) is earned when reserving a card',
		stockLabel: 'stock',
		pickHint: 'Pick 3 different / 2 same',
		pickHintDesktop: 'Pick 3 different colors, or 2 of the same.',
		waitingTurn: 'Waiting for turn...',
		waitingOtherTurn: 'Waiting for another player...',
		selectedLabel: 'Selected:',
		clickToRemove: 'Click to remove',
		takeShort: 'Take',
		takeChips: 'Take chips',
		turnTag: 'TURN',
		movesTitle: 'Moves',
		gameBegins: 'The game begins.',
		toGo: 'to go',
		reachedTarget: 'target reached',
		discardLabel: 'Discard',
		discardAction: 'Discard',
		emptyReserved: 'none',
		gameOverTitle: 'Game Over!',
		winnerLabel: 'Winner:',
		cardsUnit: 'cards',
		backToMainLobby: 'Back to Main Lobby'
	}
} as const;

export const t = derived(lang, ($lang) => translations[$lang]);
