<script lang="ts">
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import { onMount, onDestroy } from 'svelte';
	import { fade, fly, scale } from 'svelte/transition';
	import { flip } from 'svelte/animate';
	import { cubicOut, backOut } from 'svelte/easing';
	import GemIcon from '$lib/components/GemIcon.svelte';
	import LangToggle from '$lib/components/LangToggle.svelte';
	import CardComponent from '$lib/components/Card.svelte';
	import CardModal from '$lib/components/CardModal.svelte';
	import TokenStack from '$lib/components/TokenStack.svelte';
	import PlayerSidebar from '$lib/components/PlayerSidebar.svelte';
	import PlayerDock from '$lib/components/PlayerDock.svelte';
	import { t } from '$lib/i18n';
	import { soundEnabled, toggleSound, unlockAudio, playTurnChime } from '$lib/sound';
	import {
		type Card,
		gameStore,
		connectAndJoin,
		disconnect,
		startGame,
		leaveRoom,
		addBot,
		removeBot,
		takeTokens,
		reserveCard,
		buyCard,
		discardTokens,
		voteTerminate,
		sendChat,
		getSavedUsername,
		saveUsername,
		getSavedRoomPassword,
		saveRoomPassword,
		STANDARD_GEMS,
		GEM_META
	} from '$lib/stores/game';

	const roomCode = $derived(($page.params.code || '').toUpperCase());
	let botDifficulty = $state<'easy' | 'normal' | 'hard'>('normal');

	let usernamePrompt = $state('');
	let passwordPrompt = $state('');
	let needsUsername = $state(false);
	let copied = $state(false);

	type ActiveSelection =
		| {
				kind: 'CARD';
				card: Card;
				source: 'BOARD' | 'RESERVED';
				tier: number;
				slotIndex: number;
		  }
		| {
				kind: 'DECK';
				tier: number;
				roman: string;
				remaining: number;
				pattern: string;
				border: string;
		  }
		| null;

	let activeSelection = $state<ActiveSelection>(null);

	interface FlyingGhost {
		id: number;
		card?: Card;
		deck?: { roman: string; pattern: string; border: string };
		left: number;
		top: number;
		width: number;
		height: number;
		dx: number;
		dy: number;
		active: boolean;
	}

	let flyingGhosts = $state<FlyingGhost[]>([]);
	let ghostCounter = 0;

	function findVisibleEl(selector: string): HTMLElement | null {
		if (typeof document === 'undefined') return null;
		const els = document.querySelectorAll<HTMLElement>(selector);
		for (const el of els) {
			if (el.offsetParent !== null || el.getBoundingClientRect().width > 0) {
				return el;
			}
		}
		return null;
	}

	function launchFlyingCard(
		fromSelector: string,
		toSelector: string,
		payload: { card?: Card; deck?: { roman: string; pattern: string; border: string } }
	) {
		const fromEl = findVisibleEl(fromSelector);
		const toEl = findVisibleEl(toSelector);
		if (!fromEl || !toEl) return;

		const fromRect = fromEl.getBoundingClientRect();
		const toRect = toEl.getBoundingClientRect();

		const dx = toRect.left + toRect.width / 2 - (fromRect.left + fromRect.width / 2);
		const dy = toRect.top + toRect.height / 2 - (fromRect.top + fromRect.height / 2);
		const id = ++ghostCounter;

		flyingGhosts = [
			...flyingGhosts,
			{
				id,
				card: payload.card,
				deck: payload.deck,
				left: fromRect.left,
				top: fromRect.top,
				width: fromRect.width,
				height: fromRect.height,
				dx,
				dy,
				active: false
			}
		];

		requestAnimationFrame(() => {
			requestAnimationFrame(() => {
				flyingGhosts = flyingGhosts.map((g) => (g.id === id ? { ...g, active: true } : g));
			});
		});

		setTimeout(() => {
			flyingGhosts = flyingGhosts.filter((g) => g.id !== id);
		}, 820);
	}

	onMount(() => {
		const saved = getSavedUsername();
		passwordPrompt = getSavedRoomPassword(roomCode);
		if (saved) {
			connectAndJoin(roomCode, saved, passwordPrompt);
		} else {
			needsUsername = true;
		}
		const onFirstInteract = () => unlockAudio();
		window.addEventListener('pointerdown', onFirstInteract, { once: true });
		window.addEventListener('keydown', onFirstInteract, { once: true });
		const tickTimer = setInterval(() => {
			nowSec = Math.floor(Date.now() / 1000);
		}, 1000);
		return () => {
			window.removeEventListener('pointerdown', onFirstInteract);
			window.removeEventListener('keydown', onFirstInteract);
			clearInterval(tickTimer);
		};
	});

	onDestroy(() => {
		disconnect();
	});

	function handleJoinWithUsername(e: SubmitEvent) {
		e.preventDefault();
		const clean = usernamePrompt.trim();
		if (!clean) return;
		saveUsername(clean);
		needsUsername = false;
		connectAndJoin(roomCode, clean, passwordPrompt);
	}

	function handleRetryPassword(e: SubmitEvent) {
		e.preventDefault();
		const cleanName = (getSavedUsername() || usernamePrompt).trim();
		if (!cleanName) {
			needsUsername = true;
			return;
		}
		connectAndJoin(roomCode, cleanName, passwordPrompt);
	}

	function handleLeaveRoom() {
		saveRoomPassword(roomCode, '');
		leaveRoom();
		goto('/');
	}

	function copyRoomLink() {
		if (typeof window === 'undefined') return;
		navigator.clipboard?.writeText(window.location.href);
		copied = true;
		setTimeout(() => (copied = false), 2000);
	}

	const room = $derived($gameStore.room);
	const myPlayer = $derived(room?.players.find((p) => p.id === $gameStore.myPlayerID));
	const currentTurnPlayer = $derived(room ? room.players[room.turn_index] : undefined);
	const isMyTurn = $derived(
		Boolean(room && currentTurnPlayer && currentTurnPlayer.id === $gameStore.myPlayerID)
	);
	const canAct = $derived(
		isMyTurn && (room?.phase === 'PLAYING' || room?.phase === 'FINAL_ROUND')
	);

	$effect(() => {
		if (!canAct && activeSelection) {
			activeSelection = null;
		}
	});

	let showTurnPopup = $state(false);
	let prevIsMyTurn = false;
	let turnPopupTimer: ReturnType<typeof setTimeout> | null = null;

	$effect(() => {
		const activeTurn = canAct;
		if (activeTurn && !prevIsMyTurn) {
			showTurnPopup = true;
			playTurnChime();
			if (turnPopupTimer) clearTimeout(turnPopupTimer);
			turnPopupTimer = setTimeout(() => {
				showTurnPopup = false;
			}, 1900);
		} else if (!activeTurn) {
			showTurnPopup = false;
		}
		prevIsMyTurn = activeTurn;
	});

	const tiers = [
		{ tier: 3, roman: 'III', pattern: 'deck-pattern-3', border: 'border-indigo-300/40' },
		{ tier: 2, roman: 'II', pattern: 'deck-pattern-2', border: 'border-amber-200/40' },
		{ tier: 1, roman: 'I', pattern: 'deck-pattern-1', border: 'border-emerald-200/40' }
	];

	function getBoardRow(tier: number) {
		if (!room) return [];
		if (tier === 3) return room.board_tier3;
		if (tier === 2) return room.board_tier2;
		return room.board_tier1;
	}

	function getDeckRemaining(tier: number) {
		return $gameStore.deckCounts[tier - 1] ?? 0;
	}

	let nowSec = $state(Math.floor(Date.now() / 1000));

	function formatDuration(totalSec: number): string {
		const s = Math.max(0, Math.floor(totalSec));
		const hrs = Math.floor(s / 3600);
		const mins = Math.floor((s % 3600) / 60);
		const secs = s % 60;
		const pad = (n: number) => String(n).padStart(2, '0');
		return hrs > 0 ? `${hrs}:${pad(mins)}:${pad(secs)}` : `${pad(mins)}:${pad(secs)}`;
	}

	const gameDurationSec = $derived.by(() => {
		if (!room?.started_at) return 0;
		const end = room.phase === 'FINISHED' && room.finished_at ? room.finished_at : nowSec;
		return Math.max(0, end - room.started_at);
	});
	const turnRemainingSec = $derived.by(() => {
		if (!room || !room.turn_time_limit_sec || room.phase === 'LOBBY' || room.phase === 'FINISHED') {
			return null;
		}
		if (!room.turn_started_at) return room.turn_time_limit_sec;
		return Math.max(0, room.turn_time_limit_sec - Math.max(0, nowSec - room.turn_started_at));
	});

	const winner = $derived(room?.players.find((p) => p.id === room.winner_id));
	const terminateVotes = $derived(room?.terminate_votes || []);
	const hasVotedTerminate = $derived(terminateVotes.includes($gameStore.myPlayerID));
	const isVoteActive = $derived(
		Boolean(room && room.phase !== 'LOBBY' && room.phase !== 'FINISHED' && terminateVotes.length > 0)
	);
	const voteRemainingSec = $derived(
		room?.terminate_vote_expires_at ? Math.max(0, room.terminate_vote_expires_at - nowSec) : 0
	);
	const voteCooldownSec = $derived.by(() => {
		const myId = $gameStore.myPlayerID;
		const until = myId && room?.terminate_vote_cooldowns ? room.terminate_vote_cooldowns[myId] : 0;
		return until ? Math.max(0, until - nowSec) : 0;
	});
</script>

<svelte:head>
	<title>
		{isMyTurn && room && room.phase !== 'LOBBY' && room.phase !== 'FINISHED'
			? `Your Turn — Splendor (${roomCode})`
			: `Splendor — ${roomCode}`}
	</title>
</svelte:head>

<!-- Modal Input Username jika langsung membuka link room -->
{#if needsUsername}
	<main class="min-h-screen tabletop-surface flex items-center justify-center p-4">
		<form
			onsubmit={handleJoinWithUsername}
			class="w-full max-w-sm bg-[#0B1B15]/95 border border-amber-400/25 rounded-2xl p-6 shadow-2xl"
		>
			<h2 class="font-display text-xl font-bold text-amber-300 mb-1">{$t.joinRoomTitle} {roomCode}</h2>
			<p class="text-xs text-zinc-400 mb-4">{$t.joinRoomDesc}</p>
			<input
				type="text"
				maxlength={20}
				bind:value={usernamePrompt}
				placeholder={$t.yourNamePlaceholder}
				class="w-full rounded-lg bg-[#07120E] border border-white/15 px-3.5 py-2.5 text-sm text-[#F4F4F0] mb-3 focus:outline-none focus:border-amber-400"
			/>
			<input
				type="password"
				inputmode="numeric"
				pattern="[0-9]*"
				maxlength={6}
				value={passwordPrompt}
				oninput={(e) => {
					const clean = e.currentTarget.value.replace(/\D/g, '').slice(0, 6);
					e.currentTarget.value = clean;
					passwordPrompt = clean;
				}}
				placeholder={$t.roomPasswordJoinPlaceholder}
				class="w-full rounded-lg bg-[#07120E] border border-white/15 px-3.5 py-2.5 text-sm tracking-widest text-[#F4F4F0] placeholder:tracking-normal mb-3 focus:outline-none focus:border-amber-400"
			/>
			<button
				type="submit"
				class="w-full rounded-lg bg-gradient-to-b from-[#E5C158] to-[#B89027] hover:brightness-110 text-[#121814] font-bold text-sm py-2.5 transition cursor-pointer"
			>
				{$t.enterTable}
			</button>
		</form>
	</main>
{:else if !room}
	<main class="min-h-screen tabletop-surface flex flex-col items-center justify-center p-4 gap-3">
		{#if $gameStore.error}
			{@const isPasswordPrompt = $gameStore.error.toLowerCase().includes('password')}
			{@const isPasswordRequiredOnly = $gameStore.error.toLowerCase().includes('memerlukan password')}
			<div class="bg-[#0B1B15]/95 border {isPasswordRequiredOnly ? 'border-amber-400/40' : 'border-red-500/40'} rounded-2xl p-6 w-full max-w-sm text-center shadow-2xl">
				{#if isPasswordPrompt}
					<h2 class="font-display text-lg font-bold text-amber-300 mb-1">{$t.enterRoomPasswordTitle}</h2>
					<p class="text-xs {isPasswordRequiredOnly ? 'text-zinc-300' : 'text-red-300'} mb-4">{$gameStore.error}</p>
					<form onsubmit={handleRetryPassword} class="space-y-3 mb-3">
						<input
							type="password"
							inputmode="numeric"
							pattern="[0-9]*"
							maxlength={6}
							value={passwordPrompt}
							oninput={(e) => {
								const clean = e.currentTarget.value.replace(/\D/g, '').slice(0, 6);
								e.currentTarget.value = clean;
								passwordPrompt = clean;
							}}
							placeholder={$t.roomPasswordJoinPlaceholder}
							class="w-full rounded-lg bg-[#07120E] border border-white/15 px-3.5 py-2.5 text-sm tracking-widest text-[#F4F4F0] placeholder:tracking-normal focus:outline-none focus:border-amber-400"
						/>
						<button
							type="submit"
							class="w-full rounded-lg bg-gradient-to-b from-[#E5C158] to-[#B89027] hover:brightness-110 text-[#121814] font-bold text-xs py-2.5 transition cursor-pointer"
						>
							{$t.enterTable}
						</button>
					</form>
				{:else}
					<p class="text-sm text-red-200 mb-4">{$gameStore.error}</p>
				{/if}
				<button
					type="button"
					onclick={() => goto('/')}
					class="rounded-lg bg-white/10 hover:bg-white/20 px-4 py-2 text-xs font-semibold cursor-pointer"
				>
					{$t.backToLobby}
				</button>
			</div>
		{:else}
			<div class="text-sm text-zinc-300">{$t.connectingToRoom} {roomCode}...</div>
		{/if}
	</main>
{:else if room.phase === 'LOBBY'}
	<main class="min-h-screen tabletop-surface flex items-center justify-center p-4">
		<div class="w-full max-w-lg bg-[#0B1B15]/92 border border-amber-400/25 rounded-2xl p-6 shadow-2xl">
			<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 border-b border-white/10 pb-4 mb-5">
				<div>
					<div class="text-xs uppercase tracking-wider text-zinc-400 mb-0.5">{$t.roomCodeLabel}</div>
					<div class="flex flex-wrap items-center gap-2">
						<span class="font-display text-2xl font-extrabold tracking-widest text-amber-400 whitespace-nowrap">
							{room.code}
						</span>
						<span class="text-[11px] font-semibold px-2.5 py-0.5 rounded-full bg-amber-500/15 border border-amber-400/35 text-amber-300 tabular-nums whitespace-nowrap">
							{$t.targetBadge}: {room.target_points || 15} {$t.ptsLabel}
						</span>
						{#if room.hide_opponent_chips}
							<span class="text-[11px] font-semibold px-2.5 py-0.5 rounded-full bg-emerald-500/15 border border-emerald-400/35 text-emerald-300 whitespace-nowrap">
								{$t.hiddenChipsBadge}
							</span>
						{/if}
						{#if room.turn_time_limit_sec}
							<span class="text-[11px] font-semibold px-2.5 py-0.5 rounded-full bg-sky-500/15 border border-sky-400/35 text-sky-300 tabular-nums whitespace-nowrap">
								⏱ {$t.turnTimeLimitBadge}
							</span>
						{/if}
						{#if room.has_password}
							<span class="text-[11px] font-semibold px-2.5 py-0.5 rounded-full bg-red-500/15 border border-red-400/35 text-red-200 whitespace-nowrap">
								🔒 {$t.lockedBadge}
							</span>
						{/if}
					</div>
				</div>
				<div class="flex items-center justify-between sm:justify-end gap-2">
					<LangToggle />
					<button
						type="button"
						onclick={copyRoomLink}
						class="rounded-lg bg-[#07120E] hover:bg-white/10 border border-white/15 px-3 py-1.5 text-xs font-semibold text-zinc-200 transition whitespace-nowrap cursor-pointer"
					>
						{copied ? $t.linkCopied : $t.copyLink}
					</button>
				</div>
			</div>

			{#if $gameStore.error}
				<div class="mb-4 rounded-lg bg-red-950/50 border border-red-500/40 px-3 py-2 text-xs text-red-200">
					{$gameStore.error}
				</div>
			{/if}

			<div class="mb-5">
				<div class="flex items-center justify-between text-xs text-zinc-400 mb-2">
					<span class="uppercase tracking-wider font-semibold">{$t.playersLabel} ({room.players.length}/{room.max_players || 4})</span>
					<span>{$t.minPlayers}</span>
				</div>
				<div class="space-y-2">
					{#each room.players as p}
						<div class="flex items-center justify-between rounded-lg bg-[#07120E] border border-white/10 px-3.5 py-2.5">
							<div class="flex items-center gap-2 min-w-0">
								<span class="w-2 h-2 rounded-full shrink-0 {p.connected ? 'bg-emerald-400' : 'bg-zinc-600'}"></span>
								<span class="font-semibold text-sm text-[#F4F4F0] truncate">{p.username}</span>
								{#if p.id === $gameStore.myPlayerID}
									<span class="text-[10px] px-1.5 py-0.5 rounded bg-white/10 text-zinc-300">{$t.youBadge}</span>
								{/if}
								{#if p.is_bot}
									<span class="text-[10px] px-1.5 py-0.5 rounded bg-sky-500/15 border border-sky-400/35 text-sky-300 font-semibold uppercase">
										{$t.botBadge} · {p.bot_difficulty || 'normal'}
									</span>
								{/if}
							</div>
							<div class="flex items-center gap-2 shrink-0">
								{#if p.is_host}
									<span class="text-[11px] font-semibold text-amber-400">Host</span>
								{/if}
								{#if myPlayer?.is_host && p.is_bot}
									<button
										type="button"
										onclick={() => removeBot(p.id)}
										class="text-[11px] px-2 py-0.5 rounded bg-red-500/15 hover:bg-red-500/30 border border-red-400/30 text-red-300 font-semibold transition cursor-pointer"
									>
										{$t.removeBotBtn}
									</button>
								{/if}
							</div>
						</div>
					{/each}
				</div>
				{#if myPlayer?.is_host && room.players.length < (room.max_players || 4)}
					<div class="mt-3 pt-3 border-t border-white/10 flex flex-wrap items-center justify-between gap-2">
						<span class="text-xs font-semibold text-zinc-300">{$t.addBotLabel}</span>
						<div class="flex items-center gap-2">
							<select
								bind:value={botDifficulty}
								class="rounded-lg bg-[#07120E] border border-white/15 px-2.5 py-1.5 text-xs text-zinc-200 focus:outline-none focus:border-amber-400/60"
							>
								<option value="easy">{$t.botEasy}</option>
								<option value="normal">{$t.botNormal}</option>
								<option value="hard">{$t.botHard}</option>
							</select>
							<button
								type="button"
								onclick={() => addBot(botDifficulty)}
								class="rounded-lg bg-sky-500/20 hover:bg-sky-500/30 border border-sky-400/40 px-3 py-1.5 text-xs font-semibold text-sky-200 transition cursor-pointer"
							>
								{$t.addBotBtn}
							</button>
						</div>
					</div>
				{/if}
			</div>

			<div class="flex items-center gap-2">
				<button
					type="button"
					onclick={handleLeaveRoom}
					class="rounded-lg bg-[#07120E] hover:bg-white/10 border border-white/10 px-4 py-2.5 text-sm font-semibold text-zinc-300 transition cursor-pointer"
				>
					{$t.leave}
				</button>
				{#if myPlayer?.is_host}
					<button
						type="button"
						disabled={room.players.length < 2}
						onclick={startGame}
						class="flex-1 rounded-lg bg-gradient-to-b from-[#E5C158] to-[#B89027] hover:brightness-110 disabled:bg-zinc-800 disabled:from-zinc-800 disabled:to-zinc-800 disabled:text-zinc-500 text-[#121814] font-bold text-sm py-2.5 transition cursor-pointer disabled:cursor-not-allowed"
					>
						{room.players.length < 2 ? $t.waitingPlayers : $t.startGame}
					</button>
				{:else}
					<div class="flex-1 text-center text-xs text-zinc-400 py-2.5">
						{$t.waitingHost}
					</div>
				{/if}
			</div>
		</div>
	</main>
{:else}
	<!-- PAPAN PERMAINAN UTAMA (h-dvh agar di mobile header atas & tray chip bawah selalu pas tanpa scroll halaman) -->
	<div class="h-dvh w-full overflow-hidden tabletop-surface flex flex-col">
		<!-- Top Bar (2 baris rapi di mobile agar tidak bertumpuk, 1 baris di desktop) -->
		<header class="shrink-0 bg-[#081510]/90 border-b border-white/10 px-2.5 sm:px-5 py-1.5 sm:py-0 sm:h-12 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-1.5">
			<!-- Baris 1 Mobile / Kiri+Tengah Desktop -->
			<div class="flex items-center justify-between sm:justify-start gap-2 sm:flex-1">
				<!-- Kiri: Logo (desktop) / Keluar (mobile) -->
				<div class="flex items-center gap-1.5 shrink-0">
					<GemIcon gem="diamond" size={16} class="hidden sm:inline-block" />
					<span class="hidden sm:inline font-display font-bold tracking-[0.16em] text-amber-300 text-base">SPLENDOR</span>
					<button
						type="button"
						onclick={handleLeaveRoom}
						class="sm:hidden text-[11px] px-2.5 py-1 rounded-md bg-red-950/60 border border-red-500/35 text-red-200 whitespace-nowrap cursor-pointer"
					>
						{$t.leave}
					</button>
				</div>

				<!-- Tengah: Pill Giliran -->
				<div class="flex items-center gap-1.5 sm:mx-auto">
					{#if room.phase === 'DISCARD_EXCESS' && isMyTurn}
						<div class="px-3 py-1 rounded-full bg-red-600/90 border border-red-300/40 text-white text-[11px] sm:text-xs font-bold shadow whitespace-nowrap">
							{$t.discardTokenBadge}
						</div>
					{:else if isMyTurn}
						<div class="px-3.5 sm:px-4 py-1 rounded-full bg-gradient-to-b from-[#E5C158] to-[#C2992B] text-[#141A16] text-[11px] sm:text-xs font-bold shadow-[0_0_20px_rgba(229,193,88,0.35)] flex items-center gap-1 whitespace-nowrap">
							<span>◆</span>
							<span>{$t.yourTurn}</span>
						</div>
					{:else if currentTurnPlayer}
						<div class="px-3 py-1 rounded-full bg-[#0E241C] border {currentTurnPlayer.connected ? 'border-white/15' : 'border-red-500/50'} text-zinc-300 text-[11px] sm:text-xs font-medium truncate max-w-[140px] sm:max-w-[200px] flex items-center gap-1">
							<span class="truncate">{$t.turnOf} <strong class="text-amber-300">{currentTurnPlayer.username}</strong></span>
							{#if !currentTurnPlayer.connected}
								<span class="text-[10px] px-1 rounded bg-red-500/25 text-red-300 font-semibold shrink-0">{$t.offlineBadge}</span>
							{/if}
						</div>
					{/if}

					<span class="px-2.5 py-1 rounded-full bg-[#0B1B15] border border-white/15 text-zinc-200 text-[11px] sm:text-xs font-semibold tabular-nums whitespace-nowrap">
						{$t.roundLabel} {room.round || 1}
					</span>

					{#if turnRemainingSec !== null}
						<span
							class="px-2.5 py-1 rounded-full border text-[11px] sm:text-xs font-bold tabular-nums whitespace-nowrap
							{turnRemainingSec <= 10
								? 'bg-red-950/80 border-red-400/70 text-red-200 animate-pulse'
								: 'bg-[#0B1B15] border-sky-400/35 text-sky-300'}"
							title={$t.turnTimeLimitLabel}
						>
							⏱ {formatDuration(turnRemainingSec)}
						</span>
					{/if}

					{#if room.phase === 'FINAL_ROUND'}
						<span class="hidden md:inline text-[11px] px-2 py-0.5 rounded-full bg-amber-500/20 border border-amber-400/40 text-amber-300 font-semibold whitespace-nowrap">
							{$t.finalRound}
						</span>
					{/if}
				</div>

				<!-- Akhiri Game (di kanan baris 1 pada mobile) -->
				{#if room.phase !== 'FINISHED'}
					<button
						type="button"
						disabled={voteCooldownSec > 0 && !isVoteActive}
						onclick={() => voteTerminate(true)}
						title={$t.voteTerminateTitle}
						class="sm:hidden text-[11px] px-2.5 py-1 rounded-md bg-amber-950/60 border border-amber-500/35 text-amber-200 whitespace-nowrap tabular-nums cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
					>
						{$t.endGameBtn}{voteCooldownSec > 0 && !isVoteActive ? ` (${voteCooldownSec}s)` : ''}
					</button>
				{:else}
					<div class="sm:hidden w-10"></div>
				{/if}
			</div>

			<!-- Baris 2 Mobile / Kanan Desktop: Timer, Suara, Bahasa, Room Code, Salin Link, Akhiri, Keluar -->
			<div class="flex items-center justify-between sm:justify-end gap-1.5 sm:gap-2 shrink-0 border-t border-white/5 pt-1 sm:border-none sm:pt-0">
				{#if room.started_at}
					<span
						class="text-[11px] sm:text-xs px-2 py-0.5 sm:py-1 rounded-md bg-[#0B1B15] border border-white/15 font-mono tabular-nums text-emerald-300 whitespace-nowrap"
						title={$t.gameDurationLabel}
					>
						⏱ {formatDuration(gameDurationSec)}
					</span>
				{:else}
					<span class="sm:hidden"></span>
				{/if}
				<div class="flex items-center gap-1.5 sm:gap-2">
					<button
						type="button"
						onclick={toggleSound}
						title={$soundEnabled ? 'Mute sound' : 'Unmute sound'}
						class="p-1.5 rounded-md bg-[#0B1B15] hover:bg-white/10 border border-white/15 text-zinc-200 transition cursor-pointer"
					>
						{#if $soundEnabled}
							<svg class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
								<polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5" />
								<path d="M15.54 8.46a5 5 0 0 1 0 7.07" />
								<path d="M19.07 4.93a10 10 0 0 1 0 14.14" />
							</svg>
						{:else}
							<svg class="w-3.5 h-3.5 text-zinc-500" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
								<polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5" />
								<line x1="23" y1="9" x2="17" y2="15" />
								<line x1="17" y1="9" x2="23" y2="15" />
							</svg>
						{/if}
					</button>
					<LangToggle />
					<span class="hidden md:inline-block text-xs px-2.5 py-1 rounded-md bg-[#0B1B15] border border-white/15 font-mono text-zinc-300">
						{room.code}
					</span>
					<button
						type="button"
						onclick={copyRoomLink}
						title={$t.copyLink}
						class="text-[11px] sm:text-xs px-2.5 py-1 rounded-md bg-[#0B1B15] hover:bg-white/10 border border-white/15 text-zinc-200 transition whitespace-nowrap cursor-pointer"
					>
						{copied ? $t.copied : $t.copyLink}
					</button>
					{#if room.phase !== 'FINISHED'}
						<button
							type="button"
							disabled={voteCooldownSec > 0 && !isVoteActive}
							onclick={() => voteTerminate(true)}
							title={$t.voteTerminateTitle}
							class="hidden sm:inline-block text-xs px-2.5 py-1 rounded-md bg-amber-950/60 hover:bg-amber-900/70 border border-amber-500/35 text-amber-200 transition whitespace-nowrap tabular-nums cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
						>
							{$t.endGameBtn}{voteCooldownSec > 0 && !isVoteActive ? ` (${voteCooldownSec}s)` : ''}
						</button>
					{/if}
					<button
						type="button"
						onclick={handleLeaveRoom}
						class="hidden sm:inline-block text-xs px-2.5 py-1 rounded-md bg-red-950/60 hover:bg-red-900/70 border border-red-500/35 text-red-200 transition cursor-pointer"
					>
						{$t.leave}
					</button>
				</div>
			</div>
		</header>

		<!-- Toast Error -->
		{#if $gameStore.error}
			<div class="fixed top-14 left-1/2 -translate-x-1/2 z-50 rounded-lg bg-red-900/95 border border-red-400/60 px-4 py-2 text-xs font-medium text-white shadow-xl">
				{$gameStore.error}
			</div>
		{/if}

		<!-- Konten Tengah (Scrollable di Mobile agar Board, Pemain, & Logs bisa digulir di atas Tray Chip) -->
		<div class="flex-1 min-h-0 overflow-y-auto lg:overflow-hidden thin-scroll">
			<div class="max-w-[1180px] w-full mx-auto grid grid-cols-1 lg:grid-cols-[1fr_290px] gap-4 sm:gap-6 px-3 sm:px-6 py-3 lg:h-full items-start lg:items-stretch">
				<!-- Kolom Kiri: Nobles (kiri di desktop, atas di mobile) + 3x5 Grid Kartu -->
				<div class="flex flex-col items-center lg:items-start justify-center min-h-0">
					<div class="w-full max-w-[560px] lg:max-w-[740px] flex flex-col lg:flex-row lg:items-start gap-2.5 sm:gap-3.5">
						<!-- Bangsawan (Nobles): Horizontal di mobile, Vertikal di kiri pada desktop (2 kolom jika > 5) -->
						<div
							class="shrink-0 flex flex-row lg:flex-col items-center gap-2 overflow-x-auto lg:overflow-visible pb-0.5 lg:pb-0
							{room.nobles.length > 5 ? 'lg:grid lg:grid-cols-2' : ''}"
						>
							{#each room.nobles as noble (noble.id)}
								<div
									animate:flip={{ duration: 280 }}
									out:fly={{ y: 20, duration: 220, easing: cubicOut }}
									class="w-[74px] h-[72px] shrink-0 rounded-lg bg-gradient-to-br from-[#F3E6C3] via-[#DFC88E] to-[#C2A45E] border border-[#FFF4D2]/70 p-1.5 flex flex-col justify-between shadow-md select-none"
									title={noble.name}
								>
									<div class="flex items-start justify-between">
										<span class="font-display font-extrabold text-base leading-none text-[#2B2110]">
											{noble.points}
										</span>
										<GemIcon gem="crown" size={16} />
									</div>
									<div class="flex items-center gap-1 flex-wrap">
										{#each STANDARD_GEMS as g}
											{@const req = noble.requirements[g] || 0}
											{#if req > 0}
												<div
													class="w-4 h-4 rounded-full flex items-center justify-center text-[10px] font-extrabold tabular-nums border {GEM_META[g].bg} {GEM_META[g].text} {GEM_META[g].border} shadow-sm"
												>
													{req}
												</div>
											{/if}
										{/each}
									</div>
								</div>
							{/each}
						</div>

						<!-- Grid 3x5 (Dek Tertutup ramping di mobile + 4 Kartu Terbuka lebih lega) -->
						<div class="flex-1 w-full flex flex-col gap-2 sm:gap-2.5">
							{#each tiers as tierInfo}
								{@const remaining = getDeckRemaining(tierInfo.tier)}
								{@const boardRow = getBoardRow(tierInfo.tier)}
								<div class="grid grid-cols-[50px_repeat(4,minmax(0,1fr))] sm:grid-cols-5 gap-1.5 sm:gap-2.5">
									<!-- Dek Tertutup berpola -->
									<button
										type="button"
										data-deck-tier={tierInfo.tier}
										disabled={!canAct || remaining === 0 || (myPlayer?.reserved_count ?? 3) >= 3}
										onclick={() => {
											activeSelection = {
												kind: 'DECK',
												tier: tierInfo.tier,
												roman: tierInfo.roman,
												remaining,
												pattern: tierInfo.pattern,
												border: tierInfo.border
											};
										}}
										title={canAct && remaining > 0 ? `${$t.clickToReserveDeck} ${tierInfo.roman}` : `${$t.deckTier} ${tierInfo.roman}`}
										class="h-full sm:aspect-[5/7] w-full rounded-xl border sm:border-2 {tierInfo.pattern} {tierInfo.border} shadow-[0_6px_16px_rgba(0,0,0,0.45)] flex flex-col items-center justify-center gap-1.5 p-1 transition select-none
										{canAct && remaining > 0 && (myPlayer?.reserved_count ?? 3) < 3
											? 'cursor-pointer hover:brightness-110 hover:-translate-y-0.5'
											: 'opacity-90 cursor-default'}"
									>
										<span class="font-display text-lg sm:text-2xl font-extrabold text-white/95 drop-shadow">{tierInfo.roman}</span>
										<span class="text-[10px] sm:text-[11px] font-bold tabular-nums px-1.5 sm:px-2 py-0.5 rounded-full bg-black/50 text-white/90">
											{remaining}<span class="hidden sm:inline"> {$t.leftSuffix}</span>
										</span>
									</button>

									<!-- 4 Kartu Terbuka -->
									{#each [0, 1, 2, 3] as slotIdx}
										{@const card = boardRow[slotIdx]}
										{#if card}
											<div class="relative aspect-[5/7] w-full" data-board-slot={`${tierInfo.tier}-${slotIdx}`}>
												{#key card.id}
													<div
														class="absolute inset-0"
														in:fly={{ x: -36 * (slotIdx + 1), y: 0, duration: 520, easing: cubicOut }}
														out:fade={{ duration: 140 }}
													>
														<CardComponent
															{card}
															player={myPlayer}
															{canAct}
															onSelect={() => {
																activeSelection = {
																	kind: 'CARD',
																	card,
																	source: 'BOARD',
																	tier: tierInfo.tier,
																	slotIndex: slotIdx
																};
															}}
														/>
													</div>
												{/key}
											</div>
										{:else}
											<div class="aspect-[5/7] w-full rounded-xl border border-white/10 bg-[#081510]/40 flex items-center justify-center text-[10px] sm:text-xs text-zinc-600">
												{$t.emptySlot}
											</div>
										{/if}
									{/each}
								</div>
							{/each}
						</div>
					</div>
				</div>

				<!-- Kolom Kanan: Pemain & Moves (Desktop juga menampilkan Bank di sini) -->
				<div class="flex flex-col gap-3 min-h-0 h-full">
					<div class="flex-1 min-h-[200px] lg:min-h-0 flex flex-col">
						<PlayerSidebar
							players={room.players}
							turnIndex={room.turn_index}
							myPlayerID={$gameStore.myPlayerID}
							logs={room.logs}
							chats={room.chats || []}
							phase={room.phase}
							turnStartedAt={room.turn_started_at || 0}
							{nowSec}
							hideChips={room.hide_opponent_chips}
							onSendChat={(text) => sendChat(text)}
						/>
					</div>
					<div class="hidden lg:block">
						<TokenStack
							bank={room.bank}
							{canAct}
							onConfirmTake={(tokens) => takeTokens(tokens)}
						/>
					</div>
				</div>
			</div>
		</div>

		<!-- Tray Chip & Player Sticky di Bawah (Mobile Only) -->
		<div class="lg:hidden shrink-0 bg-[#07140F]/95 border-t border-amber-400/50 px-2.5 py-2 flex flex-col gap-1.5 shadow-[0_-10px_30px_rgba(0,0,0,0.6)]">
			<TokenStack
				bank={room.bank}
				{canAct}
				compact={true}
				onConfirmTake={(tokens) => takeTokens(tokens)}
			/>
			<PlayerDock
				player={myPlayer}
				myReserved={$gameStore.myReserved}
				{isMyTurn}
				phase={room.phase}
				targetPoints={room.target_points || 15}
				turnStartedAt={room.turn_started_at || 0}
				{nowSec}
				compact={true}
				onSelectReserved={(card, slotIndex) => {
					activeSelection = {
						kind: 'CARD',
						card,
						source: 'RESERVED',
						tier: 0,
						slotIndex
					};
				}}
				onDiscardTokens={(tokens) => discardTokens(tokens)}
			/>
		</div>

		<!-- Dock Bawah Terpusat (Desktop Only) -->
		<div class="hidden lg:block">
			<PlayerDock
				player={myPlayer}
				myReserved={$gameStore.myReserved}
				{isMyTurn}
				phase={room.phase}
				targetPoints={room.target_points || 15}
				turnStartedAt={room.turn_started_at || 0}
				{nowSec}
				onSelectReserved={(card, slotIndex) => {
					activeSelection = {
						kind: 'CARD',
						card,
						source: 'RESERVED',
						tier: 0,
						slotIndex
					};
				}}
				onDiscardTokens={(tokens) => discardTokens(tokens)}
			/>
		</div>
	</div>

	<!-- Modal Aksi Kartu & Konfirmasi Reserve Dek Tertutup -->
	{#if activeSelection && canAct}
		{#if activeSelection.kind === 'CARD'}
			<CardModal
				card={activeSelection.card}
				player={myPlayer}
				isReserved={activeSelection.source === 'RESERVED'}
				bankGold={room.bank.gold || 0}
				onBuy={() => {
					if (activeSelection?.kind !== 'CARD') return;
					const fromSel =
						activeSelection.source === 'BOARD'
							? `[data-board-slot="${activeSelection.tier}-${activeSelection.slotIndex}"]`
							: `[data-reserved-slot="${activeSelection.slotIndex}"]`;
					launchFlyingCard(fromSel, '[data-target="my-deck"]', { card: activeSelection.card });
					buyCard(activeSelection.source, activeSelection.tier, activeSelection.slotIndex);
					activeSelection = null;
				}}
				onReserve={activeSelection.source === 'BOARD'
					? () => {
							if (activeSelection?.kind !== 'CARD') return;
							launchFlyingCard(
								`[data-board-slot="${activeSelection.tier}-${activeSelection.slotIndex}"]`,
								'[data-target="my-reserved"]',
								{ card: activeSelection.card }
							);
							reserveCard('BOARD', activeSelection.tier, activeSelection.slotIndex);
							activeSelection = null;
						}
					: undefined}
				onClose={() => (activeSelection = null)}
			/>
		{:else}
			<CardModal
				deck={{
					tier: activeSelection.tier,
					roman: activeSelection.roman,
					remaining: activeSelection.remaining,
					pattern: activeSelection.pattern,
					border: activeSelection.border
				}}
				player={myPlayer}
				bankGold={room.bank.gold || 0}
				onReserve={() => {
					if (activeSelection?.kind !== 'DECK') return;
					launchFlyingCard(
						`[data-deck-tier="${activeSelection.tier}"]`,
						'[data-target="my-reserved"]',
						{
							deck: {
								roman: activeSelection.roman,
								pattern: activeSelection.pattern,
								border: activeSelection.border
							}
						}
					);
					reserveCard('DECK', activeSelection.tier, 0);
					activeSelection = null;
				}}
				onClose={() => (activeSelection = null)}
			/>
		{/if}
	{/if}

	<!-- Popup Peringatan Koneksi Terputus (Butuh Refresh / Reconnect) -->
	{#if $gameStore.disconnected && !needsUsername}
		<div
			transition:fade={{ duration: 150 }}
			class="fixed inset-0 z-[70] bg-black/75 backdrop-blur-xs flex items-center justify-center p-4"
		>
			<div
				transition:scale={{ start: 0.92, duration: 200, easing: backOut }}
				class="w-full max-w-sm bg-[#1A0E10] border-2 border-red-500/70 rounded-2xl p-6 text-center shadow-[0_24px_60px_rgba(0,0,0,0.8)]"
			>
				<div class="w-11 h-11 mx-auto mb-3 rounded-full bg-red-500/20 border border-red-400/50 flex items-center justify-center text-red-300">
					<svg class="w-6 h-6" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
						<path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z" />
						<line x1="12" y1="9" x2="12" y2="13" />
						<line x1="12" y1="17" x2="12.01" y2="17" />
					</svg>
				</div>
				<h3 class="font-display text-lg font-extrabold text-red-300 mb-1.5">
					{$t.disconnectedTitle}
				</h3>
				<p class="text-xs text-zinc-200 leading-relaxed mb-5">
					{$t.disconnectedDesc}
				</p>
				<div class="flex flex-col gap-2">
					<button
						type="button"
						onclick={() => window.location.reload()}
						class="w-full rounded-lg py-2.5 px-4 bg-red-600 hover:bg-red-500 text-white font-bold text-xs transition shadow cursor-pointer"
					>
						{$t.refreshBrowserBtn}
					</button>
					<button
						type="button"
						onclick={() => {
							const saved = getSavedUsername();
							if (saved) connectAndJoin(roomCode, saved);
						}}
						class="w-full rounded-lg py-2 px-4 bg-white/10 hover:bg-white/15 border border-white/15 text-zinc-200 font-semibold text-xs transition cursor-pointer"
					>
						{$t.reconnectBtn}
					</button>
				</div>
			</div>
		</div>
	{/if}

	<!-- Popup Voting Akhiri Permainan (Terpusat) -->
	{#if isVoteActive}
		<div
			transition:fade={{ duration: 150 }}
			class="fixed inset-0 z-50 bg-black/70 backdrop-blur-xs flex items-center justify-center p-4"
		>
			<div
				transition:scale={{ start: 0.92, duration: 200, easing: backOut }}
				class="w-full max-w-sm bg-[#0E221A] border border-amber-400/50 rounded-2xl p-5 shadow-[0_24px_60px_rgba(0,0,0,0.75)] text-center"
			>
				<h3 class="font-display text-lg font-extrabold text-amber-300 mb-1">
					{$t.voteTerminateTitle}
				</h3>
				<div class="flex items-center justify-center gap-2 mb-4">
					<p class="text-xs text-zinc-300 tabular-nums">
						{terminateVotes.length} / {room.players.length} {$t.agreeEnd}
					</p>
					{#if room.terminate_vote_expires_at}
						<span class="px-2 py-0.5 rounded-full bg-red-500/20 border border-red-400/45 text-[11px] font-bold text-red-200 tabular-nums">
							⏱ {voteRemainingSec}s
						</span>
					{/if}
				</div>

				<!-- Status tiap pemain -->
				<div class="flex flex-wrap items-center justify-center gap-1.5 mb-5">
					{#each room.players as p}
						{@const agreed = terminateVotes.includes(p.id)}
						<span
							class="px-2.5 py-1 rounded-full text-[11px] font-semibold border
							{agreed
								? 'bg-emerald-600/25 border-emerald-400/60 text-emerald-200'
								: 'bg-[#07120E] border-white/15 text-zinc-400'}"
						>
							{agreed ? '✓' : '…'} {p.username}
						</span>
					{/each}
				</div>

				<div class="flex flex-col gap-2">
					{#if !hasVotedTerminate}
						<button
							type="button"
							onclick={() => voteTerminate(true)}
							class="w-full rounded-lg py-2.5 px-4 bg-gradient-to-b from-[#E5C158] to-[#B89027] hover:brightness-110 text-[#121814] font-bold text-xs transition shadow cursor-pointer"
						>
							{$t.agreeEnd}
						</button>
					{:else}
						<div class="text-xs text-amber-300/90 py-1 font-medium">
							{$t.waitingVotes}
						</div>
					{/if}
					<button
						type="button"
						onclick={() => voteTerminate(false)}
						class="w-full rounded-lg py-2 px-4 bg-red-950/60 hover:bg-red-900/70 border border-red-500/40 text-red-200 font-semibold text-xs transition cursor-pointer"
					>
						{$t.rejectEnd}
					</button>
				</div>
			</div>
		</div>
	{/if}

	<!-- Popup Animasi Giliran Anda -->
	{#if showTurnPopup}
		<div class="fixed inset-0 pointer-events-none z-50 flex items-center justify-center p-4">
			<div
				in:scale={{ start: 0.78, duration: 300, easing: backOut }}
				out:fly={{ y: -24, duration: 280, easing: cubicOut }}
				class="bg-[#0B1E17]/95 border-2 border-amber-400/80 rounded-2xl px-7 py-4 text-center shadow-[0_0_50px_rgba(229,193,88,0.45)] backdrop-blur-xs"
			>
				<div class="flex items-center justify-center gap-2 mb-1">
					<GemIcon gem="gold" size={24} />
					<span class="font-display text-2xl sm:text-3xl font-extrabold tracking-wider text-amber-300 drop-shadow">
						{$t.yourTurnPopupTitle}
					</span>
					<GemIcon gem="gold" size={24} />
				</div>
				<p class="text-xs sm:text-sm text-zinc-200 font-medium">
					{$t.yourTurnPopupSub}
				</p>
			</div>
		</div>
	{/if}

	<!-- Layer Animasi Kartu Terbang (Board -> Deck / Reserved) -->
	{#if flyingGhosts.length > 0}
		<div class="fixed inset-0 pointer-events-none z-[60] overflow-hidden">
			{#each flyingGhosts as ghost (ghost.id)}
				<div
					class="fixed transition-all duration-[780ms] ease-[cubic-bezier(0.25,1,0.3,1)] will-change-transform"
					style="
						left: {ghost.left}px;
						top: {ghost.top}px;
						width: {ghost.width}px;
						height: {ghost.height}px;
						transform: {ghost.active
							? `translate3d(${ghost.dx}px, ${ghost.dy}px, 0) scale(0.55)`
							: 'translate3d(0, 0, 0) scale(1)'};
						opacity: {ghost.active ? 0.25 : 1};
					"
				>
					{#if ghost.card}
						<CardComponent card={ghost.card} canAct={false} showAffordableDot={false} />
					{:else if ghost.deck}
						<div
							class="w-full h-full rounded-xl border-2 {ghost.deck.pattern} {ghost.deck.border} shadow-2xl flex items-center justify-center"
						>
							<span class="font-display text-2xl font-extrabold text-white/95">{ghost.deck.roman}</span>
						</div>
					{/if}
				</div>
			{/each}
		</div>
	{/if}

	<!-- Modal Pemenang -->
	{#if room.phase === 'FINISHED' && winner}
		<div class="fixed inset-0 z-50 bg-black/75 backdrop-blur-xs flex items-center justify-center p-4">
			<div class="w-full max-w-md bg-[#0B1B15] border border-amber-400/50 rounded-2xl p-6 text-center shadow-2xl">
				<div class="flex justify-center mb-2">
					<GemIcon gem="crown" size={40} />
				</div>
				<h2 class="font-display text-2xl font-extrabold text-amber-400 mb-1">{$t.gameOverTitle}</h2>
				<p class="text-sm text-zinc-300 mb-1">
					{$t.winnerLabel} <strong class="text-white">{winner.username}</strong> ({winner.score} {$t.ptsLabel.toLowerCase()})
				</p>
				<p class="text-xs text-emerald-300/90 font-mono tabular-nums mb-4">
					{$t.gameDurationLabel}: {formatDuration(gameDurationSec)}
				</p>

				<div class="space-y-1.5 text-left mb-5">
					{#each [...room.players].sort((a, b) => b.score - a.score || a.card_count - b.card_count) as p, idx}
						<div class="flex items-center justify-between rounded-lg bg-[#07120E] px-3 py-2 text-xs gap-3">
							<div class="flex items-center gap-1.5 min-w-0">
								<span class="font-semibold text-zinc-200 truncate">#{idx + 1} {p.username}</span>
								{#if (p.nobles?.length || 0) > 0}
									<span class="inline-flex items-center gap-0.5 text-[10px] px-1.5 py-0.5 rounded bg-amber-500/20 border border-amber-400/40 text-amber-300 font-bold tabular-nums shrink-0">
										<GemIcon gem="crown" size={10} />
										<span>{p.nobles.length}</span>
									</span>
								{/if}
							</div>
							<div class="flex flex-col items-end tabular-nums shrink-0 leading-tight">
								<span class="font-semibold text-zinc-200">
									{p.score} {$t.ptsLabel.toLowerCase()} • {p.card_count} {$t.cardsUnit}
								</span>
								<span class="text-[11px] font-mono text-emerald-300/85 mt-0.5">
									⏱ {formatDuration(p.play_time_sec || 0)}
								</span>
							</div>
						</div>
					{/each}
				</div>

				<button
					type="button"
					onclick={handleLeaveRoom}
					class="w-full rounded-lg bg-gradient-to-b from-[#E5C158] to-[#B89027] hover:brightness-110 text-[#121814] font-bold text-sm py-2.5 transition cursor-pointer"
				>
					{$t.backToMainLobby}
				</button>
			</div>
		</div>
	{/if}
{/if}
