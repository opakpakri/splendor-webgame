<script lang="ts">
	import { fade, scale } from 'svelte/transition';
	import { cubicOut } from 'svelte/easing';
	import CardComponent from './Card.svelte';
	import { t } from '$lib/i18n';
	import {
		type Card,
		type Player,
		type GemColor,
		STANDARD_GEMS,
		calculatePaymentPreview
	} from '$lib/stores/game';

	export interface DeckInfo {
		tier: number;
		roman: string;
		remaining: number;
		pattern: string;
		border: string;
	}

	interface Props {
		card?: Card;
		deck?: DeckInfo;
		player?: Player;
		isReserved?: boolean;
		bankGold?: number;
		onBuy?: () => void;
		onReserve?: () => void;
		onClose: () => void;
	}

	let {
		card,
		deck,
		player,
		isReserved = false,
		bankGold = 0,
		onBuy,
		onReserve,
		onClose
	}: Props = $props();

	const preview = $derived(card ? calculatePaymentPreview(player, card) : { affordable: false, payment: {} });
	const canReserve = $derived(!isReserved && (player?.reserved_count ?? 3) < 3);

	const paymentText = $derived.by(() => {
		const parts: string[] = [];
		for (const g of [...STANDARD_GEMS, 'gold' as GemColor]) {
			const amt = preview.payment[g];
			if (amt && amt > 0) {
				parts.push(`${amt} ${$t.gems[g]}`);
			}
		}
		return parts.length > 0 ? `${$t.payPrefix}: ${parts.join(', ')}` : $t.freeDiscount;
	});
</script>

<!-- svelte-ignore a11y_click_events_have_key_events -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div
	transition:fade={{ duration: 150 }}
	class="fixed inset-0 z-50 bg-black/70 backdrop-blur-xs flex items-center justify-center p-4"
	onclick={onClose}
>
	<div
		transition:scale={{ start: 0.93, duration: 200, easing: cubicOut }}
		class="w-full max-w-[460px] bg-[#0E221A] border border-white/15 rounded-2xl p-5 shadow-[0_24px_60px_rgba(0,0,0,0.75)] flex flex-col sm:flex-row items-center gap-5"
		onclick={(e) => e.stopPropagation()}
	>
		<!-- Pratinjau Kartu atau Dek Tertutup -->
		{#if card}
			<div class="w-36 shrink-0">
				<CardComponent {card} {player} canAct={false} showAffordableDot={false} />
			</div>
		{:else if deck}
			<div
				class="w-36 aspect-[5/7] shrink-0 rounded-xl border-2 {deck.pattern} {deck.border} shadow-[0_6px_16px_rgba(0,0,0,0.45)] flex flex-col items-center justify-center gap-2 select-none"
			>
				<span class="font-display text-4xl font-extrabold text-white/95 drop-shadow">{deck.roman}</span>
				<span class="text-xs font-bold tabular-nums px-2.5 py-0.5 rounded-full bg-black/50 text-white/90">
					{deck.remaining} {$t.leftSuffix}
				</span>
			</div>
		{/if}

		<!-- Detail & Tombol Aksi -->
		<div class="flex-1 w-full flex flex-col">
			{#if card}
				<div class="text-xs font-bold uppercase tracking-widest text-amber-300">
					{$t.levelLabel} {card.tier} · {$t.gems[card.discount]} · {card.points} {$t.ptsLabel}
				</div>

				<p class="text-xs text-zinc-300 mt-1.5 mb-4 leading-relaxed">
					{#if preview.affordable}
						{paymentText}
					{:else}
						{$t.cannotAfford}
					{/if}
				</p>
			{:else if deck}
				<div class="text-xs font-bold uppercase tracking-widest text-amber-300">
					{$t.levelLabel} {deck.tier} · {$t.hiddenDeck}
				</div>

				<p class="text-xs text-zinc-300 mt-1.5 mb-4 leading-relaxed">
					{$t.deckReserveDesc.replace('{tier}', String(deck.tier))}
				</p>
			{/if}

			<div class="flex flex-col gap-2">
				{#if card && onBuy}
					<button
						type="button"
						disabled={!preview.affordable}
						onclick={onBuy}
						class="w-full rounded-lg py-2.5 px-4 text-xs font-bold transition
						{preview.affordable
							? 'bg-gradient-to-b from-[#E5C158] to-[#B89027] hover:brightness-110 text-[#121814] shadow cursor-pointer'
							: 'bg-[#2C2F27]/70 text-zinc-500 border border-white/5 cursor-not-allowed'}"
					>
						{$t.buyCard}
					</button>
				{/if}

				{#if !isReserved && onReserve}
					<button
						type="button"
						disabled={!canReserve}
						onclick={onReserve}
						class="w-full rounded-lg py-2.5 px-4 text-xs font-semibold border transition
						{canReserve
							? deck
								? 'bg-gradient-to-b from-[#E5C158] to-[#B89027] hover:brightness-110 border-transparent text-[#121814] font-bold shadow cursor-pointer'
								: 'bg-[#132E24] hover:bg-[#193C2F] border-white/15 text-[#F4F4F0] cursor-pointer'
							: 'bg-zinc-900/60 border-white/5 text-zinc-500 cursor-not-allowed'}"
					>
						{#if !canReserve}
							{$t.reservedFull}
						{:else if bankGold > 0}
							{$t.reserveWithGold}
						{:else}
							{$t.reserveNoGold}
						{/if}
					</button>
				{/if}

				<button
					type="button"
					onclick={onClose}
					class="w-full rounded-lg py-2 px-4 text-xs font-medium text-zinc-300 hover:text-white border border-white/10 hover:bg-white/5 transition cursor-pointer"
				>
					{$t.cancel}
				</button>
			</div>
		</div>
	</div>
</div>
