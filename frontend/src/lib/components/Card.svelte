<script lang="ts">
	import GemIcon from './GemIcon.svelte';
	import { t } from '$lib/i18n';
	import {
		type Card,
		type Player,
		type GemColor,
		STANDARD_GEMS,
		GEM_META,
		calculatePaymentPreview
	} from '$lib/stores/game';

	interface Props {
		card: Card;
		player?: Player;
		canAct: boolean;
		isReserved?: boolean;
		showAffordableDot?: boolean;
		onSelect?: () => void;
	}

	let {
		card,
		player,
		canAct,
		isReserved = false,
		showAffordableDot = true,
		onSelect
	}: Props = $props();

	const preview = $derived(calculatePaymentPreview(player, card));

	const cardTheme: Record<
		GemColor,
		{ bg: string; border: string; headerBg: string; pointText: string }
	> = {
		emerald: {
			bg: 'bg-gradient-to-br from-[#23884D] via-[#176437] to-[#0E4023]',
			border: 'border-[#52B77B]/50',
			headerBg: 'bg-black/15',
			pointText: 'text-white'
		},
		sapphire: {
			bg: 'bg-gradient-to-br from-[#2B6BE4] via-[#1C4EB3] to-[#113175]',
			border: 'border-[#60A5FA]/50',
			headerBg: 'bg-black/15',
			pointText: 'text-white'
		},
		ruby: {
			bg: 'bg-gradient-to-br from-[#D93838] via-[#A92323] to-[#6E1414]',
			border: 'border-[#F87171]/50',
			headerBg: 'bg-black/15',
			pointText: 'text-white'
		},
		onyx: {
			bg: 'bg-gradient-to-br from-[#3C414C] via-[#272A32] to-[#17191E]',
			border: 'border-[#9CA3AF]/40',
			headerBg: 'bg-black/20',
			pointText: 'text-white'
		},
		diamond: {
			bg: 'bg-gradient-to-br from-[#F7F4EC] via-[#E8E2D4] to-[#CFC7B5]',
			border: 'border-white/70',
			headerBg: 'bg-black/5',
			pointText: 'text-[#1F242D]'
		},
		gold: {
			bg: 'bg-gradient-to-br from-[#EAB308] to-[#A16207]',
			border: 'border-amber-200/60',
			headerBg: 'bg-black/15',
			pointText: 'text-white'
		}
	};

	const theme = $derived(cardTheme[card.discount] || cardTheme.onyx);

	const costEntries = $derived(
		STANDARD_GEMS.filter((g) => (card.cost[g] || 0) > 0).map((g) => ({
			gem: g as GemColor,
			amount: card.cost[g] || 0
		}))
	);
</script>

<div
	class="relative group rounded-xl border {theme.bg} {theme.border} shadow-[0_6px_16px_rgba(0,0,0,0.45)] transition-all duration-150 select-none flex flex-col justify-between overflow-hidden aspect-[5/7] w-full
	{canAct ? 'cursor-pointer hover:-translate-y-0.5 hover:ring-2 hover:ring-amber-300/85 active:scale-[0.98]' : 'opacity-95'}"
	role={canAct ? 'button' : undefined}
	tabindex={canAct ? 0 : -1}
	onclick={() => {
		if (canAct && onSelect) onSelect();
	}}
	onkeydown={(e) => {
		if (canAct && onSelect && (e.key === 'Enter' || e.key === ' ')) {
			e.preventDefault();
			onSelect();
		}
	}}
>
	<!-- Watermark Gem Besar di tengah-kanan -->
	<div class="pointer-events-none absolute -right-1.5 bottom-1.5 opacity-20">
		<GemIcon gem={card.discount} size={isReserved ? 36 : 56} />
	</div>

	<!-- Header kartu: Poin Prestise kiri & Ikon Diskon kanan -->
	<div
		class="relative z-[1] flex items-start justify-between {isReserved
			? 'px-1.5 pt-1 pb-0.5'
			: 'px-1.5 sm:px-2.5 pt-1 sm:pt-1.5 pb-0.5 sm:pb-1'} {theme.headerBg}"
	>
		<span
			class="font-display font-bold tabular-nums leading-none drop-shadow-sm {isReserved
				? 'text-sm'
				: 'text-base sm:text-xl'} {card.points > 0 ? theme.pointText : 'text-transparent'}"
		>
			{card.points > 0 ? card.points : '0'}
		</span>
		<div
			class="flex items-center justify-center drop-shadow"
			title="{$t.permanentDiscount}: {$t.gems[card.discount]}"
		>
			<GemIcon gem={card.discount} size={isReserved ? 13 : 18} />
		</div>
	</div>

	<!-- Biaya Kartu (Lingkaran vertikal di pojok kiri bawah) -->
	<div
		class="relative z-[1] mt-auto {isReserved
			? 'p-1 gap-0.5'
			: 'p-1 sm:p-2 gap-0.5 sm:gap-1'} flex flex-col items-start"
	>
		{#each costEntries as item}
			<div
				class="{isReserved
					? 'w-4 h-4 text-[9px] border'
					: 'w-4 h-4 sm:w-5.5 sm:h-5.5 text-[10px] sm:text-xs border sm:border-2'} rounded-full flex items-center justify-center font-extrabold tabular-nums shadow-md
				{GEM_META[item.gem].bg} {GEM_META[item.gem].text} {GEM_META[item.gem].border}"
				title="{item.amount} {$t.gems[item.gem]}"
			>
				{item.amount}
			</div>
		{/each}
	</div>

	<!-- Titik hijau kecil di kanan bawah jika kartu dapat dibeli -->
	{#if canAct && showAffordableDot && preview.affordable}
		<div
			class="absolute bottom-1.5 right-1.5 w-2 h-2 sm:w-2.5 sm:h-2.5 rounded-full bg-emerald-300 ring-2 ring-emerald-950/60 shadow-[0_0_8px_rgba(110,231,183,0.9)]"
			title={$t.affordableTip}
		></div>
	{/if}
</div>
