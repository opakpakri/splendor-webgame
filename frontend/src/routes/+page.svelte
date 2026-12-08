<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import GemIcon from '$lib/components/GemIcon.svelte';
	import LangToggle from '$lib/components/LangToggle.svelte';
	import { getSavedUsername, saveUsername, STANDARD_GEMS } from '$lib/stores/game';
	import { t } from '$lib/i18n';

	let username = $state('');
	let targetPoints = $state(15);
	let maxPlayers = $state(4);
	let hideOpponentChips = $state(false);
	let turnTimeLimit = $state(false);
	let roomCodeInput = $state('');
	let creating = $state(false);
	let joining = $state(false);
	let errorMsg = $state('');

	const deckMultiplier = $derived.by(() => {
		const p = Math.max(4, Math.min(8, Math.max(2, Number(maxPlayers) || 4)));
		const pts = Math.min(50, Math.max(15, Number(targetPoints) || 15));
		return Math.max(1, Math.ceil((p * pts) / 60));
	});

	onMount(() => {
		username = getSavedUsername();
	});

	async function handleCreateRoom() {
		errorMsg = '';
		const cleanName = username.trim();
		if (!cleanName) {
			errorMsg = $t.errEnterName;
			return;
		}
		creating = true;
		try {
			saveUsername(cleanName);
			const clampedTarget = Math.min(50, Math.max(15, Number(targetPoints) || 15));
			const clampedPlayers = Math.min(8, Math.max(2, Number(maxPlayers) || 4));
			const res = await fetch('/api/rooms', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					target_points: clampedTarget,
					max_players: clampedPlayers,
					hide_opponent_chips: hideOpponentChips,
					turn_time_limit_sec: turnTimeLimit ? 60 : 0
				})
			});
			if (!res.ok) throw new Error($t.errCreateRoom);
			const data = await res.json();
			await goto(`/room/${data.room_code}`);
		} catch (e) {
			errorMsg = e instanceof Error ? e.message : $t.errCreateRoom;
		} finally {
			creating = false;
		}
	}

	async function handleJoinRoom(e: SubmitEvent) {
		e.preventDefault();
		errorMsg = '';
		const cleanName = username.trim();
		const cleanCode = roomCodeInput.trim().toUpperCase();
		if (!cleanName) {
			errorMsg = $t.errEnterName;
			return;
		}
		if (!cleanCode) {
			errorMsg = $t.errEnterCode;
			return;
		}
		joining = true;
		try {
			saveUsername(cleanName);
			const res = await fetch(`/api/rooms/${encodeURIComponent(cleanCode)}`);
			if (!res.ok) {
				errorMsg = $t.errRoomNotFound;
				return;
			}
			const data = await res.json();
			await goto(`/room/${data.room_code}`);
		} catch {
			errorMsg = $t.errCheckRoom;
		} finally {
			joining = false;
		}
	}
</script>

<main class="min-h-screen tabletop-surface flex items-center justify-center p-4">
	<div class="relative w-full max-w-md bg-[#0B1B15]/90 border border-amber-400/25 rounded-2xl p-6 shadow-[0_20px_50px_rgba(0,0,0,0.65)]">
		<div class="absolute top-4 right-4">
			<LangToggle />
		</div>
		<!-- Header -->
		<div class="text-center mb-6">
			<div class="flex items-center justify-center gap-2 mb-3">
				{#each STANDARD_GEMS as gem}
					<GemIcon {gem} size={22} />
				{/each}
			</div>
			<h1 class="font-display text-3xl font-extrabold tracking-widest text-amber-300">SPLENDOR</h1>
			<p class="text-xs text-zinc-400 mt-1">{$t.lobbySubtitle}</p>
		</div>

		{#if errorMsg}
			<div class="mb-4 rounded-lg bg-red-950/60 border border-red-500/40 px-3 py-2 text-xs text-red-200">
				{errorMsg}
			</div>
		{/if}

		<!-- Input Username -->
		<div class="mb-4">
			<label for="username" class="block text-xs font-semibold uppercase tracking-wider text-zinc-400 mb-1.5">
				{$t.playerNameLabel}
			</label>
			<input
				id="username"
				type="text"
				maxlength={20}
				bind:value={username}
				placeholder={$t.playerNamePlaceholder}
				class="w-full rounded-lg bg-[#07120E] border border-white/15 px-3.5 py-2.5 text-sm text-[#F4F4F0] placeholder-zinc-500 focus:outline-none focus:border-amber-400"
			/>
		</div>

		<!-- Target Poin Menang (Custom) -->
		<div class="mb-5">
			<div class="flex items-center justify-between mb-1.5">
				<label for="target-points" class="text-xs font-semibold uppercase tracking-wider text-zinc-400">
					{$t.targetPointsLabel}
				</label>
				<span class="text-[11px] text-zinc-500">{$t.targetPointsHint}</span>
			</div>
			<div class="flex items-center gap-2">
				{#each [15, 20, 25] as preset}
					<button
						type="button"
						onclick={() => (targetPoints = preset)}
						class="px-3 py-2 rounded-lg text-xs font-bold tabular-nums border transition cursor-pointer
						{targetPoints === preset
							? 'bg-amber-400/20 border-amber-400 text-amber-300'
							: 'bg-[#07120E] border-white/15 text-zinc-300 hover:bg-white/5'}"
					>
						{preset}
					</button>
				{/each}
				<input
					id="target-points"
					type="number"
					min={15}
					max={50}
					bind:value={targetPoints}
					class="flex-1 min-w-0 rounded-lg bg-[#07120E] border border-white/15 px-3 py-2 text-sm text-center font-bold tabular-nums text-[#F4F4F0] focus:outline-none focus:border-amber-400"
				/>
			</div>
			<div class="mt-1.5 text-[11px] text-emerald-300/90 tabular-nums">
				{$t.deckScaleInfo}: <strong>{deckMultiplier}×</strong> ({deckMultiplier * 90} {$t.cardsUnit})
			</div>
		</div>

		<!-- Maksimal Pemain (Custom 2-8) -->
		<div class="mb-5">
			<div class="flex items-center justify-between mb-1.5">
				<label for="max-players" class="text-xs font-semibold uppercase tracking-wider text-zinc-400">
					{$t.maxPlayersLabel}
				</label>
				<span class="text-[11px] text-zinc-500">{$t.maxPlayersHint}</span>
			</div>
			<div class="flex items-center gap-2">
				{#each [2, 4, 6, 8] as preset}
					<button
						type="button"
						onclick={() => (maxPlayers = preset)}
						class="px-3 py-2 rounded-lg text-xs font-bold tabular-nums border transition cursor-pointer
						{maxPlayers === preset
							? 'bg-amber-400/20 border-amber-400 text-amber-300'
							: 'bg-[#07120E] border-white/15 text-zinc-300 hover:bg-white/5'}"
					>
						{preset}
					</button>
				{/each}
				<input
					id="max-players"
					type="number"
					min={2}
					max={8}
					bind:value={maxPlayers}
					class="flex-1 min-w-0 rounded-lg bg-[#07120E] border border-white/15 px-3 py-2 text-sm text-center font-bold tabular-nums text-[#F4F4F0] focus:outline-none focus:border-amber-400"
				/>
			</div>
		</div>

		<!-- Opsi Sembunyikan Chip Lawan -->
		<label
			class="mb-2.5 flex items-center justify-between gap-3 rounded-xl bg-[#07120E] border border-white/15 px-3.5 py-2.5 cursor-pointer hover:border-amber-400/40 transition select-none"
		>
			<div class="min-w-0">
				<div class="text-xs font-semibold text-[#F4F4F0]">{$t.hideChipsLabel}</div>
				<div class="text-[11px] text-zinc-400 leading-snug">{$t.hideChipsHint}</div>
			</div>
			<input
				type="checkbox"
				bind:checked={hideOpponentChips}
				class="w-4 h-4 accent-amber-400 rounded shrink-0 cursor-pointer"
			/>
		</label>

		<!-- Opsi Batas Waktu Giliran 1 Menit/Ronde -->
		<label
			class="mb-5 flex items-center justify-between gap-3 rounded-xl bg-[#07120E] border border-white/15 px-3.5 py-2.5 cursor-pointer hover:border-amber-400/40 transition select-none"
		>
			<div class="min-w-0">
				<div class="text-xs font-semibold text-[#F4F4F0]">{$t.turnTimeLimitLabel}</div>
				<div class="text-[11px] text-zinc-400 leading-snug">{$t.turnTimeLimitHint}</div>
			</div>
			<input
				type="checkbox"
				bind:checked={turnTimeLimit}
				class="w-4 h-4 accent-amber-400 rounded shrink-0 cursor-pointer"
			/>
		</label>

		<!-- Buat Room Baru -->
		<button
			type="button"
			disabled={creating}
			onclick={handleCreateRoom}
			class="w-full rounded-lg bg-gradient-to-b from-[#E5C158] to-[#B89027] hover:brightness-110 disabled:opacity-60 text-[#121814] font-bold text-sm py-2.5 px-4 transition shadow cursor-pointer"
		>
			{creating ? $t.creatingRoom : $t.createRoom}
		</button>

		<div class="relative my-5 flex items-center">
			<div class="flex-grow border-t border-white/10"></div>
			<span class="mx-3 text-[11px] uppercase tracking-wider text-zinc-500">{$t.orJoinRoom}</span>
			<div class="flex-grow border-t border-white/10"></div>
		</div>

		<!-- Gabung Room -->
		<form onsubmit={handleJoinRoom} class="flex items-center gap-2">
			<input
				type="text"
				bind:value={roomCodeInput}
				placeholder={$t.roomCodePlaceholder}
				class="flex-1 min-w-0 rounded-lg bg-[#07120E] border border-white/15 px-3 py-2 text-sm uppercase tracking-wider text-[#F4F4F0] placeholder-zinc-500 focus:outline-none focus:border-amber-400"
			/>
			<button
				type="submit"
				disabled={joining}
				class="shrink-0 rounded-lg bg-emerald-600 hover:bg-emerald-500 disabled:opacity-60 text-white font-semibold text-sm px-4 py-2 transition cursor-pointer"
			>
				{joining ? '...' : $t.join}
			</button>
		</form>
	</div>
</main>
