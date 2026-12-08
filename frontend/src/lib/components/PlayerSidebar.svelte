<script lang="ts">
	import { fly } from 'svelte/transition';
	import { cubicOut } from 'svelte/easing';
	import GemIcon from './GemIcon.svelte';
	import { t } from '$lib/i18n';
	import {
		type Player,
		type RoomPhase,
		type ChatMessage,
		ALL_GEMS,
		STANDARD_GEMS,
		GEM_META
	} from '$lib/stores/game';

	interface Props {
		players: Player[];
		turnIndex: number;
		myPlayerID: string;
		logs: string[];
		chats: ChatMessage[];
		phase: RoomPhase;
		turnStartedAt?: number;
		nowSec: number;
		hideChips?: boolean;
		onSendChat: (text: string) => void;
	}

	let {
		players,
		turnIndex,
		myPlayerID,
		logs,
		chats,
		phase,
		turnStartedAt = 0,
		nowSec,
		hideChips = false,
		onSendChat
	}: Props = $props();

	function formatTime(sec: number): string {
		const s = Math.max(0, Math.floor(sec));
		const m = Math.floor(s / 60);
		const rem = s % 60;
		return `${String(m).padStart(2, '0')}:${String(rem).padStart(2, '0')}`;
	}

	function getLiveTime(player: Player, isTurn: boolean): number {
		const base = player.play_time_sec || 0;
		if (isTurn && phase !== 'FINISHED' && turnStartedAt > 0 && nowSec >= turnStartedAt) {
			return base + (nowSec - turnStartedAt);
		}
		return base;
	}

	let logContainer: HTMLDivElement | undefined = $state();
	let chatContainer: HTMLDivElement | undefined = $state();
	let activeTab = $state<'moves' | 'chat'>('moves');
	let chatInput = $state('');
	let seenChatCount = $state(0);

	const unreadChats = $derived(
		activeTab === 'chat' ? 0 : Math.max(0, chats.length - seenChatCount)
	);

	$effect(() => {
		if (activeTab === 'chat') {
			seenChatCount = chats.length;
		}
	});

	$effect(() => {
		if (logs && logContainer && activeTab === 'moves') {
			logContainer.scrollTop = logContainer.scrollHeight;
		}
	});

	$effect(() => {
		if (chats && chatContainer && activeTab === 'chat') {
			chatContainer.scrollTop = chatContainer.scrollHeight;
		}
	});

	function submitChat(e: SubmitEvent) {
		e.preventDefault();
		const clean = chatInput.trim();
		if (!clean) return;
		onSendChat(clean);
		chatInput = '';
	}

	// Tampilkan pemain lawan di sidebar (atau semua jika ingin pantau lengkap, tapi di dock sudah ada "Anda")
	const opponents = $derived(players.filter((p) => p.id !== myPlayerID));
	const displayPlayers = $derived(opponents.length > 0 ? opponents : players);
</script>

<div class="flex flex-col gap-2.5 flex-1 min-h-0">
	<!-- Daftar Lawan -->
	<div class="flex flex-col gap-2 shrink-0">
		{#each displayPlayers as player}
			{@const idx = players.findIndex((p) => p.id === player.id)}
			{@const isTurn = idx === turnIndex}
			<div
				class="rounded-xl border px-3 py-2.5 transition-colors bg-[#0B1B15]/85 shadow
				{isTurn ? 'border-amber-400/70 ring-1 ring-amber-400/25' : 'border-white/10'}"
			>
				<div class="flex items-center justify-between gap-2 {!hideChips && (isTurn || !player.connected || player.reserved_count > 0 || (player.nobles?.length || 0) > 0) ? 'mb-1' : hideChips && (isTurn || !player.connected || (player.nobles?.length || 0) > 0) ? 'mb-1' : hideChips ? '' : 'mb-2'}">
					<div class="flex items-center gap-1.5 min-w-0">
						<span
							class="w-2 h-2 rounded-full shrink-0 {player.connected ? 'bg-emerald-400' : 'bg-red-500 animate-pulse'}"
						></span>
						<span class="font-semibold text-sm truncate text-[#F4F4F0]">{player.username}</span>
						{#if player.is_bot}
							<span class="text-[9px] px-1.5 py-0.5 rounded bg-sky-500/15 border border-sky-400/35 text-sky-300 font-bold uppercase tracking-wider shrink-0">
								{$t.botBadge}{player.bot_difficulty ? ` · ${player.bot_difficulty}` : ''}
							</span>
						{/if}
					</div>
					<div class="flex items-center gap-2 shrink-0">
						<span class="text-[11px] font-mono tabular-nums whitespace-nowrap {isTurn ? 'text-amber-300 font-semibold' : 'text-zinc-400'}">
							⏱ {formatTime(getLiveTime(player, isTurn))}
						</span>
						<span class="font-display text-xl font-bold tabular-nums text-amber-400 leading-none">
							{player.score}
						</span>
					</div>
				</div>

				{#if isTurn || !player.connected || (!hideChips && player.reserved_count > 0) || (player.nobles?.length || 0) > 0}
					<div class="flex flex-wrap items-center gap-1.5 {hideChips ? '' : 'mb-2'}">
						{#if !player.connected}
							<span class="text-[10px] px-1.5 py-0.5 rounded bg-red-500/20 border border-red-400/40 text-red-300 font-semibold whitespace-nowrap">
								{$t.offlineBadge}
							</span>
						{/if}
						{#if isTurn}
							<span class="text-[10px] px-1.5 py-0.5 rounded bg-amber-500/20 text-amber-300 font-semibold whitespace-nowrap">
								{$t.turnTag}
							</span>
						{/if}
						{#if !hideChips && player.reserved_count > 0}
							<span class="text-[10px] px-1.5 py-0.5 rounded bg-white/10 text-zinc-300 tabular-nums whitespace-nowrap">
								Res {player.reserved_count}
							</span>
						{/if}
						{#if (player.nobles?.length || 0) > 0}
							<span
								class="inline-flex items-center gap-0.5 text-[10px] px-1.5 py-0.5 rounded bg-amber-500/20 border border-amber-400/40 text-amber-300 font-bold tabular-nums whitespace-nowrap"
								title={player.nobles.map((n) => n.name).join(', ')}
							>
								<GemIcon gem="crown" size={11} />
								<span>{player.nobles.length}</span>
							</span>
						{/if}
					</div>
				{/if}

				{#if !hideChips}
					<!-- Baris 5 Kartu Diskon (sejajar 6 kolom dengan token di bawah) -->
					<div class="grid grid-cols-6 gap-1.5 w-fit mb-1.5">
						{#each STANDARD_GEMS as gem}
							{@const bon = player.bonuses[gem] || 0}
							<div
								class="w-8 h-8 rounded-md border flex flex-col items-center justify-center text-xs font-bold tabular-nums
								{bon > 0
									? `${GEM_META[gem].bg} ${GEM_META[gem].text} ${GEM_META[gem].border}`
									: 'bg-[#08130F] border-white/15 text-zinc-400'}"
								title="{GEM_META[gem].label}: {bon} diskon"
							>
								<GemIcon {gem} size={10} class="opacity-80" />
								<span class="leading-none mt-0.5">{bon}</span>
							</div>
						{/each}
						<div class="w-8 h-8" aria-hidden="true"></div>
					</div>

					<!-- Baris 6 Token Lingkaran (sejajar tepat di bawah kotak warna di atas) -->
					<div class="grid grid-cols-6 gap-1.5 w-fit">
						{#each ALL_GEMS as gem}
							{@const tok = player.tokens[gem] || 0}
							<div
								class="w-8 h-7 rounded-full border flex items-center justify-center text-xs font-bold tabular-nums
								{tok > 0
									? `${GEM_META[gem].bg} ${GEM_META[gem].text} ${GEM_META[gem].border}`
									: 'bg-[#08130F] border-white/15 text-zinc-500'}"
								title="{GEM_META[gem].label}: {tok} token"
							>
								{tok}
							</div>
						{/each}
					</div>
				{/if}
			</div>
		{/each}
	</div>

	<!-- Panel MOVES & CHAT (Tab) -->
	<div class="h-[240px] lg:h-auto lg:flex-1 lg:min-h-0 flex flex-col bg-[#0B1B15]/85 border border-white/10 rounded-xl p-3 overflow-hidden shadow">
		<div class="flex items-center gap-1.5 border-b border-white/10 pb-2 mb-2 shrink-0">
			<button
				type="button"
				onclick={() => (activeTab = 'moves')}
				class="px-2.5 py-1 rounded-md text-[11px] font-semibold uppercase tracking-wider transition cursor-pointer
				{activeTab === 'moves'
					? 'bg-white/10 text-amber-300'
					: 'text-zinc-400 hover:text-zinc-200'}"
			>
				{$t.movesTitle}
			</button>
			<button
				type="button"
				onclick={() => {
					activeTab = 'chat';
					seenChatCount = chats.length;
				}}
				class="px-2.5 py-1 rounded-md text-[11px] font-semibold uppercase tracking-wider transition cursor-pointer flex items-center gap-1.5
				{activeTab === 'chat'
					? 'bg-white/10 text-amber-300'
					: 'text-zinc-400 hover:text-zinc-200'}"
			>
				<span>{$t.chatTab}</span>
				{#if unreadChats > 0}
					<span class="min-w-4 h-4 px-1 rounded-full bg-amber-400 text-[#121814] text-[10px] font-extrabold tabular-nums flex items-center justify-center">
						{unreadChats}
					</span>
				{/if}
			</button>
		</div>

		{#if activeTab === 'moves'}
			<div bind:this={logContainer} class="flex-1 overflow-y-auto thin-scroll space-y-1.5 text-xs text-zinc-300">
				{#if logs.length === 0}
					<div class="border-l-2 border-emerald-500/40 pl-2 text-zinc-400">{$t.gameBegins}</div>
				{:else}
					{#each logs as entry, idx (`${idx}-${entry}`)}
						<div
							in:fly={{ x: 10, duration: 200, easing: cubicOut }}
							class="border-l-2 border-emerald-500/35 pl-2 leading-snug text-zinc-300"
						>
							{entry}
						</div>
					{/each}
				{/if}
			</div>
		{:else}
			<div bind:this={chatContainer} class="flex-1 overflow-y-auto thin-scroll space-y-2 text-xs mb-2">
				{#if chats.length === 0}
					<p class="text-zinc-500 italic">{$t.noChatsYet}</p>
				{:else}
					{#each chats as msg, idx (`${msg.sent_at}-${msg.player_id}-${idx}`)}
						{@const isMe = msg.player_id === myPlayerID}
						<div in:fly={{ y: 8, duration: 180, easing: cubicOut }} class="leading-snug">
							<span class="font-semibold {isMe ? 'text-amber-300' : 'text-emerald-300'}">
								{msg.username}:
							</span>
							<span class="text-zinc-200 break-words">{msg.text}</span>
						</div>
					{/each}
				{/if}
			</div>

			<form onsubmit={submitChat} class="flex items-center gap-1.5 shrink-0 pt-1 border-t border-white/10">
				<input
					type="text"
					maxlength={200}
					bind:value={chatInput}
					placeholder={$t.chatPlaceholder}
					class="flex-1 min-w-0 rounded-lg bg-[#07120E] border border-white/15 px-2.5 py-1.5 text-xs text-[#F4F4F0] placeholder-zinc-500 focus:outline-none focus:border-amber-400"
				/>
				<button
					type="submit"
					disabled={!chatInput.trim()}
					class="shrink-0 rounded-lg px-2.5 py-1.5 text-xs font-bold transition
					{chatInput.trim()
						? 'bg-amber-500 hover:bg-amber-400 text-[#121814] cursor-pointer'
						: 'bg-zinc-800 text-zinc-500 cursor-not-allowed'}"
				>
					{$t.sendBtn}
				</button>
			</form>
		{/if}
	</div>
</div>
