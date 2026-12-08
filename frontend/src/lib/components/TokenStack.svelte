<script lang="ts">
	import { fly, scale } from 'svelte/transition';
	import { cubicOut } from 'svelte/easing';
	import GemIcon from './GemIcon.svelte';
	import { t } from '$lib/i18n';
	import {
		type GemColor,
		type GemSet,
		ALL_GEMS,
		STANDARD_GEMS,
		GEM_META
	} from '$lib/stores/game';

	interface Props {
		bank: GemSet;
		canAct: boolean;
		compact?: boolean;
		onConfirmTake: (tokens: GemColor[]) => void;
	}

	let { bank, canAct, compact = false, onConfirmTake }: Props = $props();

	let staged = $state<GemColor[]>([]);

	$effect(() => {
		if (!canAct && staged.length > 0) {
			staged = [];
		}
	});

	const availableStandardColors = $derived(
		STANDARD_GEMS.filter((g) => (bank[g] || 0) > 0).length
	);

	function canStageGem(gem: GemColor): boolean {
		if (!canAct || gem === 'gold') return false;
		const stock = bank[gem] || 0;
		const countInStaged = staged.filter((s) => s === gem).length;
		if (stock - countInStaged <= 0) return false;

		if (staged.length === 0) return true;
		if (staged.length === 1) {
			if (staged[0] === gem) {
				return stock >= 4;
			}
			return true;
		}
		if (staged.length === 2) {
			if (staged[0] === staged[1]) return false;
			return !staged.includes(gem);
		}
		return false;
	}

	const canConfirm = $derived.by(() => {
		if (!canAct || staged.length === 0) return false;
		if (staged.length === 2 && staged[0] === staged[1]) return true;
		if (staged.length === 3) return true;
		if (staged.length < 3 && staged.length === availableStandardColors) return true;
		return false;
	});

	function stageGem(gem: GemColor) {
		if (!canStageGem(gem)) return;
		staged = [...staged, gem];
	}

	function removeStagedAt(idx: number) {
		staged = staged.filter((_, i) => i !== idx);
	}

	function confirm() {
		if (!canConfirm) return;
		onConfirmTake([...staged]);
		staged = [];
	}

	function clearStaged() {
		staged = [];
	}
</script>

<div
	class={compact
		? 'flex flex-col gap-2'
		: 'bg-[#0B1B15]/85 border border-white/10 rounded-xl p-3 flex flex-col gap-2.5 shrink-0 shadow-lg'}
>
	<!-- Baris 6 Chip Bank Horizontal -->
	<div class="flex items-center gap-2 {compact ? 'justify-center' : ''}">
		<span
			class="text-[9px] font-bold uppercase tracking-widest text-zinc-400 [writing-mode:vertical-rl] rotate-180 select-none"
		>
			BANK
		</span>

		<div class="grid grid-cols-6 {compact ? 'gap-1.5 max-w-[270px] flex-1' : 'gap-1.5 flex-1'}">
			{#each ALL_GEMS as gem}
				{@const stock = bank[gem] || 0}
				{@const stagedCount = staged.filter((s) => s === gem).length}
				{@const remaining = stock - stagedCount}
				{@const clickable = canStageGem(gem)}

				<button
					type="button"
					disabled={!clickable}
					onclick={() => stageGem(gem)}
					title={gem === 'gold'
						? $t.goldHint
						: `${$t.gems[gem]} (${$t.stockLabel}: ${stock})`}
					class="relative aspect-square rounded-full border-[3px] flex items-center justify-center transition-all duration-200 ease-out shadow-md
					{GEM_META[gem].bg} {GEM_META[gem].border}
					{stagedCount > 0 ? 'ring-2 ring-amber-400 -translate-y-1 scale-105 shadow-[0_8px_16px_rgba(251,191,36,0.28)]' : ''}
					{clickable
						? 'cursor-pointer hover:-translate-y-1.5 hover:scale-105 hover:shadow-[0_10px_18px_rgba(0,0,0,0.6)] active:translate-y-0 active:scale-95'
						: 'opacity-70 cursor-default'}"
				>
					<span
						class="text-xs font-extrabold tabular-nums px-1.5 py-0.5 rounded-full bg-black/30 {gem === 'diamond'
							? 'text-[#181A1F] bg-white/75'
							: gem === 'gold'
								? 'text-[#181A1F] bg-amber-200/75'
								: 'text-white'}"
					>
						{remaining}
					</span>
				</button>
			{/each}
		</div>
	</div>

	{#if compact}
		<!-- Baris Kontrol Ringkas Mobile: Petunjuk/Staging di kiri, Batal & Ambil di kanan -->
		<div class="flex items-center justify-between gap-2">
			<div class="flex items-center gap-1 min-w-0">
				{#if staged.length === 0}
					<span class="text-[11px] text-zinc-400 leading-tight">
						{canAct ? $t.pickHint : $t.waitingTurn}
					</span>
				{:else}
					{#each staged as gem, idx (`${gem}-${idx}`)}
						<button
							type="button"
							in:fly={{ y: 10, duration: 180, easing: cubicOut }}
							out:scale={{ start: 0.75, duration: 120 }}
							onclick={() => removeStagedAt(idx)}
							title={$t.clickToRemove}
							class="w-5 h-5 rounded-full border flex items-center justify-center {GEM_META[gem].bg} {GEM_META[gem].border} cursor-pointer transition-transform hover:scale-110"
						>
							<GemIcon {gem} size={11} />
						</button>
					{/each}
				{/if}
			</div>

			<div class="flex items-center gap-1.5 shrink-0">
				<button
					type="button"
					disabled={staged.length === 0}
					onclick={clearStaged}
					class="px-2.5 py-1.5 rounded-lg text-[11px] font-medium border border-white/10 transition
					{staged.length > 0 ? 'text-zinc-200 hover:bg-white/10 cursor-pointer' : 'text-zinc-600 cursor-default'}"
				>
					{$t.cancel}
				</button>
				<button
					type="button"
					disabled={!canConfirm}
					onclick={confirm}
					class="px-3.5 py-1.5 rounded-lg text-[11px] font-bold transition
					{canConfirm
						? 'bg-gradient-to-b from-[#D4AF37] to-[#A6821F] text-[#121814] shadow cursor-pointer'
						: 'bg-[#2A2E25]/60 text-zinc-500 border border-white/5 cursor-not-allowed'}"
				>
					{$t.takeShort} {staged.length > 0 ? `(${staged.length})` : ''}
				</button>
			</div>
		</div>
	{:else}
		<!-- Mode Desktop Sidebar -->
		<div class="flex items-center justify-center gap-1.5 min-h-5">
			{#if staged.length === 0}
				<span class="text-[11px] text-zinc-400 text-center">
					{canAct ? $t.pickHintDesktop : $t.waitingOtherTurn}
				</span>
			{:else}
				<span class="text-[11px] text-amber-300/90 mr-1">{$t.selectedLabel}</span>
				{#each staged as gem, idx (`d-${gem}-${idx}`)}
					<button
						type="button"
						in:fly={{ y: 10, duration: 180, easing: cubicOut }}
						out:scale={{ start: 0.75, duration: 120 }}
						onclick={() => removeStagedAt(idx)}
						title={$t.clickToRemove}
						class="w-5 h-5 rounded-full border flex items-center justify-center {GEM_META[gem].bg} {GEM_META[gem].border} hover:scale-110 transition cursor-pointer"
					>
						<GemIcon {gem} size={11} />
					</button>
				{/each}
			{/if}
		</div>

		<div class="flex items-center gap-2">
			<button
				type="button"
				disabled={staged.length === 0}
				onclick={clearStaged}
				class="px-3 py-1.5 rounded-lg text-xs font-medium border border-white/10 transition
				{staged.length > 0
					? 'text-zinc-200 hover:bg-white/10 cursor-pointer'
					: 'text-zinc-600 cursor-default'}"
			>
				{$t.cancel}
			</button>
			<button
				type="button"
				disabled={!canConfirm}
				onclick={confirm}
				class="flex-1 py-1.5 px-3 rounded-lg text-xs font-bold transition
				{canConfirm
					? 'bg-gradient-to-b from-[#D4AF37] to-[#A6821F] hover:brightness-110 text-[#121814] shadow cursor-pointer'
					: 'bg-[#2A2E25]/60 text-zinc-500 border border-white/5 cursor-not-allowed'}"
			>
				{$t.takeChips} {staged.length > 0 ? `(${staged.length})` : ''}
			</button>
		</div>
	{/if}
</div>
