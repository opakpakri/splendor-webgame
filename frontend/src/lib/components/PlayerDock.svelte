<script lang="ts">
	import { fly, scale } from 'svelte/transition';
	import { cubicOut } from 'svelte/easing';
	import GemIcon from './GemIcon.svelte';
	import CardComponent from './Card.svelte';
	import { t } from '$lib/i18n';
	import {
		type Card,
		type GemColor,
		type Player,
		type RoomPhase,
		ALL_GEMS,
		STANDARD_GEMS,
		GEM_META,
		totalTokens
	} from '$lib/stores/game';

	interface Props {
		player: Player | undefined;
		myReserved: Card[];
		isMyTurn: boolean;
		phase: RoomPhase;
		targetPoints?: number;
		turnStartedAt?: number;
		nowSec?: number;
		compact?: boolean;
		onSelectReserved: (card: Card, slotIndex: number) => void;
		onDiscardTokens: (tokens: GemColor[]) => void;
	}

	let {
		player,
		myReserved,
		isMyTurn,
		phase,
		targetPoints = 15,
		turnStartedAt = 0,
		nowSec = 0,
		compact = false,
		onSelectReserved,
		onDiscardTokens
	}: Props = $props();

	function formatTime(sec: number): string {
		const s = Math.max(0, Math.floor(sec));
		const m = Math.floor(s / 60);
		const rem = s % 60;
		return `${String(m).padStart(2, '0')}:${String(rem).padStart(2, '0')}`;
	}

	const myLivePlayTime = $derived.by(() => {
		const base = player?.play_time_sec || 0;
		if (isMyTurn && phase !== 'FINISHED' && turnStartedAt > 0 && nowSec >= turnStartedAt) {
			return base + (nowSec - turnStartedAt);
		}
		return base;
	});

	let discardStaged = $state<GemColor[]>([]);

	const tokenCount = $derived(player ? totalTokens(player.tokens) : 0);
	const mustDiscard = $derived(isMyTurn && phase === 'DISCARD_EXCESS' && tokenCount > 10);
	const discardNeeded = $derived(Math.max(0, tokenCount - 10));

	$effect(() => {
		if (!mustDiscard && discardStaged.length > 0) {
			discardStaged = [];
		}
	});

	function stageDiscard(gem: GemColor) {
		if (!mustDiscard || !player) return;
		if (discardStaged.length >= discardNeeded) return;
		const owned = player.tokens[gem] || 0;
		const already = discardStaged.filter((g) => g === gem).length;
		if (owned - already <= 0) return;
		discardStaged = [...discardStaged, gem];
	}

	function unstageDiscard(idx: number) {
		discardStaged = discardStaged.filter((_, i) => i !== idx);
	}

	function confirmDiscard() {
		if (discardStaged.length !== discardNeeded) return;
		onDiscardTokens([...discardStaged]);
		discardStaged = [];
	}

	const canActOnCards = $derived(isMyTurn && (phase === 'PLAYING' || phase === 'FINAL_ROUND'));
	const pointsToGo = $derived(Math.max(0, targetPoints - (player?.score || 0)));
</script>

{#if compact}
	<!-- Tampilan Mobile Tray Bawah (Sticky) -->
	<div class="flex flex-col gap-1.5 pt-1.5 border-t border-white/10">
		<!-- Baris Skor & Batas Chips -->
		<div class="flex items-center justify-between text-xs">
			<div class="flex items-baseline gap-1.5">
				<span class="font-display text-lg font-extrabold tabular-nums text-amber-400 leading-none">
					{player?.score ?? 0}
				</span>
				<span class="text-[11px] text-zinc-400 tabular-nums">/ {targetPoints}</span>
				<span class="ml-1 text-[11px] text-zinc-300 font-medium truncate max-w-[90px]">
					{player?.username || ''}
				</span>
				{#if (player?.nobles?.length || 0) > 0}
					<span
						class="inline-flex items-center gap-0.5 text-[10px] px-1.5 py-0.5 rounded bg-amber-500/20 border border-amber-400/40 text-amber-300 font-bold tabular-nums"
						title={player?.nobles.map((n) => n.name).join(', ')}
					>
						<GemIcon gem="crown" size={10} />
						<span>{player?.nobles.length}</span>
					</span>
				{/if}
				<span class="text-[11px] font-mono tabular-nums {isMyTurn ? 'text-amber-300 font-semibold' : 'text-zinc-400'}">
					⏱ {formatTime(myLivePlayTime)}
				</span>
			</div>
			<span class="text-[11px] tabular-nums {tokenCount > 10 ? 'text-red-400 font-bold' : 'text-zinc-300'}">
				{tokenCount}/10 chips
			</span>
		</div>

		<!-- Panel Buang Token jika DISCARD_EXCESS -->
		{#if mustDiscard}
			<div class="flex items-center justify-between gap-2 bg-red-950/60 border border-red-500/50 rounded-lg px-2.5 py-1.5">
				<span class="text-[11px] font-semibold text-red-200">
					{$t.discardLabel} {discardNeeded} ({discardStaged.length}/{discardNeeded})
				</span>
				<div class="flex items-center gap-1">
					{#each discardStaged as gem, idx}
						<button
							type="button"
							onclick={() => unstageDiscard(idx)}
							class="w-5 h-5 rounded-full border flex items-center justify-center {GEM_META[gem].bg} {GEM_META[gem].border} cursor-pointer"
						>
							<GemIcon {gem} size={11} />
						</button>
					{/each}
					<button
						type="button"
						disabled={discardStaged.length !== discardNeeded}
						onclick={confirmDiscard}
						class="ml-1 rounded px-2 py-0.5 text-[11px] font-semibold
						{discardStaged.length === discardNeeded
							? 'bg-red-600 text-white cursor-pointer'
							: 'bg-zinc-800 text-zinc-500 cursor-not-allowed'}"
					>
						{$t.discardAction}
					</button>
				</div>
			</div>
		{/if}

		<!-- Baris Chips (kiri) & Reserved Slots (kanan) -->
		<div class="flex items-end justify-between gap-2">
			{#if player}
				<div class="flex flex-col gap-1.5" data-target="my-deck">
					<div class="grid grid-cols-6 gap-1.5 w-fit">
						{#each STANDARD_GEMS as gem}
							{@const bon = player.bonuses[gem] || 0}
							<div
								class="w-9 h-9 rounded-lg border flex flex-col items-center justify-center text-sm font-bold tabular-nums
								{bon > 0
									? `${GEM_META[gem].bg} ${GEM_META[gem].text} ${GEM_META[gem].border} shadow`
									: 'bg-[#07120E] border-white/15 text-zinc-400'}"
							>
								<GemIcon {gem} size={13} class="opacity-85" />
								<span class="leading-none mt-0.5">{bon}</span>
							</div>
						{/each}
						<div class="w-9 h-9" aria-hidden="true"></div>
					</div>
					<div class="grid grid-cols-6 gap-1.5 w-fit">
						{#each ALL_GEMS as gem}
							{@const owned = player.tokens[gem] || 0}
							{@const stagedCount = discardStaged.filter((g) => g === gem).length}
							{@const remaining = owned - stagedCount}
							<button
								type="button"
								disabled={!mustDiscard || remaining <= 0 || discardStaged.length >= discardNeeded}
								onclick={() => stageDiscard(gem)}
								class="w-9 h-8 rounded-full border flex items-center justify-center text-sm font-extrabold tabular-nums
								{mustDiscard && remaining > 0 && discardStaged.length < discardNeeded
									? 'border-red-400 ring-1 ring-red-400/50 cursor-pointer'
									: 'cursor-default'}
								{remaining > 0
									? `${GEM_META[gem].bg} ${GEM_META[gem].text} ${GEM_META[gem].border} shadow`
									: 'bg-[#07120E] border-white/15 text-zinc-500'}"
							>
								{remaining}
							</button>
						{/each}
					</div>
				</div>
			{/if}

			<!-- 3 Slot Reserved Kompak -->
			<div class="flex items-center gap-1 shrink-0" data-target="my-reserved">
				{#each [0, 1, 2] as slotIdx}
					{@const resCard = myReserved[slotIdx]}
					{#if resCard}
						{#key resCard.id}
							<div
								class="w-10"
								data-reserved-slot={slotIdx}
								in:fly={{ y: -20, duration: 480, easing: cubicOut }}
								out:scale={{ start: 0.85, duration: 220 }}
							>
								<CardComponent
									card={resCard}
									{player}
									canAct={canActOnCards}
									isReserved={true}
									onSelect={() => onSelectReserved(resCard, slotIdx)}
								/>
							</div>
						{/key}
					{:else}
						<div class="w-10 h-14 rounded-md border border-dashed border-white/20 bg-[#07120E]/50"></div>
					{/if}
				{/each}
			</div>
		</div>
	</div>
{:else}
	<!-- Tampilan Desktop Dock Terpusat -->
	<div class="shrink-0 flex justify-center pb-3 px-4">
		<div
			class="bg-[#0B1B15]/92 border rounded-2xl px-5 py-2.5 flex items-center justify-between gap-5 shadow-[0_10px_30px_rgba(0,0,0,0.55)]
			{isMyTurn ? 'border-amber-400/60' : 'border-white/15'}"
		>
			<!-- Kiri: Nama, Mahkota, & Skor -->
			<div class="flex flex-col items-start pr-3 border-r border-white/10 min-w-[70px]">
				<div class="flex items-center gap-1.5">
					<span class="text-xs font-semibold text-zinc-200 truncate max-w-[85px]">
						{player?.username || $t.youBadge}
					</span>
					{#if (player?.nobles?.length || 0) > 0}
						<span
							class="inline-flex items-center gap-0.5 text-[10px] px-1.5 py-0.5 rounded bg-amber-500/20 border border-amber-400/40 text-amber-300 font-bold tabular-nums"
							title={player?.nobles.map((n) => n.name).join(', ')}
						>
							<GemIcon gem="crown" size={10} />
							<span>{player?.nobles.length}</span>
						</span>
					{/if}
				</div>
				<span class="font-display text-3xl font-extrabold tabular-nums text-amber-400 leading-none my-0.5">
					{player?.score ?? 0}
				</span>
				<span class="text-[10px] text-zinc-400 tabular-nums">
					{pointsToGo > 0 ? `${pointsToGo} ${$t.toGo}` : $t.reachedTarget}
				</span>
				<span class="mt-0.5 text-[11px] font-mono tabular-nums {isMyTurn ? 'text-amber-300 font-semibold' : 'text-zinc-400'}">
					⏱ {formatTime(myLivePlayTime)}
				</span>
			</div>

			<!-- Tengah: Chips & Bonus -->
			{#if player}
				<div class="flex flex-col gap-1.5" data-target="my-deck">
					<div class="flex items-center gap-2">
						<span class="text-[10px] font-semibold uppercase tracking-widest text-zinc-400">
							CHIPS · <span class="tabular-nums {tokenCount > 10 ? 'text-red-400 font-bold' : 'text-zinc-200'}">{tokenCount}/10</span>
						</span>
					</div>

					<div class="grid grid-cols-6 gap-2 w-fit">
						{#each STANDARD_GEMS as gem}
							{@const bon = player.bonuses[gem] || 0}
							<div
								class="w-10 h-10 rounded-lg border flex flex-col items-center justify-center text-sm font-bold tabular-nums
								{bon > 0
									? `${GEM_META[gem].bg} ${GEM_META[gem].text} ${GEM_META[gem].border} shadow`
									: 'bg-[#07120E] border-white/15 text-zinc-400'}"
								title="Diskon {GEM_META[gem].label}: {bon}"
							>
								<GemIcon {gem} size={14} class="opacity-85" />
								<span class="leading-none mt-0.5">{bon}</span>
							</div>
						{/each}
						<div class="w-10 h-10" aria-hidden="true"></div>
					</div>

					<div class="grid grid-cols-6 gap-2 w-fit">
						{#each ALL_GEMS as gem}
							{@const owned = player.tokens[gem] || 0}
							{@const stagedCount = discardStaged.filter((g) => g === gem).length}
							{@const remaining = owned - stagedCount}
							<button
								type="button"
								disabled={!mustDiscard || remaining <= 0 || discardStaged.length >= discardNeeded}
								onclick={() => stageDiscard(gem)}
								class="w-10 h-8 rounded-full border flex items-center justify-center text-sm font-extrabold tabular-nums transition
								{mustDiscard && remaining > 0 && discardStaged.length < discardNeeded
									? 'border-red-400 ring-1 ring-red-400/50 cursor-pointer hover:scale-105'
									: 'cursor-default'}
								{remaining > 0
									? `${GEM_META[gem].bg} ${GEM_META[gem].text} ${GEM_META[gem].border} shadow`
									: 'bg-[#07120E] border-white/15 text-zinc-500'}"
								title="Token {GEM_META[gem].label}: {owned}"
							>
								{remaining}
							</button>
						{/each}
					</div>
				</div>
			{/if}

			{#if mustDiscard}
				<div class="flex flex-col gap-1 bg-red-950/50 border border-red-500/50 rounded-xl px-3 py-2">
					<div class="text-[11px] font-semibold text-red-200">
						{$t.discardLabel} {discardNeeded} ({discardStaged.length}/{discardNeeded})
					</div>
					<div class="flex items-center gap-1">
						{#each discardStaged as gem, idx}
							<button
								type="button"
								onclick={() => unstageDiscard(idx)}
								class="w-5 h-5 rounded-full border flex items-center justify-center {GEM_META[gem].bg} {GEM_META[gem].border} cursor-pointer"
								title={$t.cancel}
							>
								<GemIcon {gem} size={11} />
							</button>
						{/each}
						<button
							type="button"
							disabled={discardStaged.length !== discardNeeded}
							onclick={confirmDiscard}
							class="ml-auto rounded px-2 py-0.5 text-[11px] font-semibold transition cursor-pointer
							{discardStaged.length === discardNeeded
								? 'bg-red-600 hover:bg-red-500 text-white'
								: 'bg-zinc-800 text-zinc-500 cursor-not-allowed'}"
						>
							{$t.discardAction}
						</button>
					</div>
				</div>
			{/if}

			<!-- Kanan: Reserved 0/3 -->
			<div class="flex flex-col gap-1 pl-3 border-l border-white/10" data-target="my-reserved">
				<span class="text-[10px] font-semibold uppercase tracking-widest text-zinc-400">
					RESERVED · <span class="tabular-nums text-zinc-200">{myReserved.length}/3</span>
				</span>
				<div class="flex items-center gap-1.5">
					{#if myReserved.length === 0}
						<div
							class="w-14 h-16 rounded-lg border border-dashed border-white/15 bg-[#07120E]/60 flex items-center justify-center text-[11px] text-zinc-500"
						>
							{$t.emptyReserved}
						</div>
					{:else}
						{#each myReserved as resCard, slotIdx (resCard.id)}
							<div
								class="w-13"
								data-reserved-slot={slotIdx}
								in:fly={{ y: -24, duration: 480, easing: cubicOut }}
								out:scale={{ start: 0.85, duration: 220 }}
							>
								<CardComponent
									card={resCard}
									{player}
									canAct={canActOnCards}
									isReserved={true}
									onSelect={() => onSelectReserved(resCard, slotIdx)}
								/>
							</div>
						{/each}
					{/if}
				</div>
			</div>
		</div>
	</div>
{/if}
