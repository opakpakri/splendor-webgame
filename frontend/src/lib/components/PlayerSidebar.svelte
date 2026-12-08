<script lang="ts">
	import { fly } from 'svelte/transition';
	import { cubicOut } from 'svelte/easing';
	import GemIcon from './GemIcon.svelte';
	import { t } from '$lib/i18n';
	import {
		type Player,
		type RoomPhase,
		ALL_GEMS,
		STANDARD_GEMS,
		GEM_META
	} from '$lib/stores/game';

	interface Props {
		players: Player[];
		turnIndex: number;
		myPlayerID: string;
		logs: string[];
		phase: RoomPhase;
		turnStartedAt?: number;
		nowSec: number;
		hideChips?: boolean;
	}

	let {
		players,
		turnIndex,
		myPlayerID,
		logs,
		phase,
		turnStartedAt = 0,
		nowSec,
		hideChips = false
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

	$effect(() => {
		if (logs && logContainer) {
			logContainer.scrollTop = logContainer.scrollHeight;
		}
	});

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
				<div class="flex items-center justify-between gap-2 {!hideChips && (isTurn || player.reserved_count > 0 || (player.nobles?.length || 0) > 0) ? 'mb-1' : hideChips && (isTurn || (player.nobles?.length || 0) > 0) ? 'mb-1' : hideChips ? '' : 'mb-2'}">
					<div class="flex items-center gap-1.5 min-w-0">
						<span
							class="w-2 h-2 rounded-full shrink-0 {player.connected ? 'bg-emerald-400' : 'bg-zinc-600'}"
						></span>
						<span class="font-semibold text-sm truncate text-[#F4F4F0]">{player.username}</span>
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

				{#if isTurn || (!hideChips && player.reserved_count > 0) || (player.nobles?.length || 0) > 0}
					<div class="flex flex-wrap items-center gap-1.5 {hideChips ? '' : 'mb-2'}">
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

	<!-- Panel MOVES / LOG AKSI -->
	<div class="flex-1 min-h-0 flex flex-col bg-[#0B1B15]/85 border border-white/10 rounded-xl p-3 overflow-hidden shadow">
		<div class="text-[11px] font-semibold uppercase tracking-widest text-zinc-400 mb-2">
			{$t.movesTitle}
		</div>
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
	</div>
</div>
