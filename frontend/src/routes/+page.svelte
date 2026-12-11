<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import GemIcon from '$lib/components/GemIcon.svelte';
	import LangToggle from '$lib/components/LangToggle.svelte';
	import { getSavedUsername, saveRoomPassword, saveUsername, STANDARD_GEMS } from '$lib/stores/game';
	import { t } from '$lib/i18n';

	interface RoomSummary {
		room_code: string;
		host_name: string;
		player_count: number;
		max_players: number;
		target_points: number;
		hide_opponent_chips: boolean;
		turn_time_limit_sec: number;
		has_password: boolean;
		last_updated_at: number;
	}

	let viewMode = $state<'menu' | 'create' | 'join'>('menu');
	let joinTab = $state<'code' | 'list'>('code');

	let username = $state('');
	let targetPoints = $state(15);
	let maxPlayers = $state(4);
	let hideOpponentChips = $state(false);
	let turnTimeLimit = $state(false);
	let usePassword = $state(false);
	let createPassword = $state('');

	let roomCodeInput = $state('');

	let availableRooms = $state<RoomSummary[]>([]);
	let loadingRooms = $state(false);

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

	function openCreateView() {
		errorMsg = '';
		viewMode = 'create';
	}

	function openJoinView() {
		errorMsg = '';
		viewMode = 'join';
		void fetchAvailableRooms();
	}

	async function fetchAvailableRooms() {
		loadingRooms = true;
		try {
			const res = await fetch('/api/rooms');
			if (!res.ok) return;
			const data = await res.json();
			availableRooms = Array.isArray(data.rooms) ? data.rooms : [];
		} catch {
			// Abaikan jika gagal memuat daftar
		} finally {
			loadingRooms = false;
		}
	}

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
			const cleanPw = usePassword ? createPassword.trim() : '';
			if (usePassword && !cleanPw) {
				errorMsg = $t.errEnterPassword;
				return;
			}
			const res = await fetch('/api/rooms', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					target_points: clampedTarget,
					max_players: clampedPlayers,
					hide_opponent_chips: hideOpponentChips,
					turn_time_limit_sec: turnTimeLimit ? 60 : 0,
					password: cleanPw
				})
			});
			if (!res.ok) {
				const errBody = await res.json().catch(() => null);
				throw new Error(errBody?.error || $t.errCreateRoom);
			}
			const data = await res.json();
			saveRoomPassword(data.room_code, cleanPw);
			await goto(`/room/${data.room_code}`);
		} catch (e) {
			errorMsg = e instanceof Error ? e.message : $t.errCreateRoom;
		} finally {
			creating = false;
		}
	}

	async function handleJoinByCode(e: SubmitEvent) {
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
			saveRoomPassword(data.room_code, '');
			await goto(`/room/${data.room_code}`);
		} catch {
			errorMsg = $t.errCheckRoom;
		} finally {
			joining = false;
		}
	}

	async function handleSelectRoomFromList(room: RoomSummary) {
		errorMsg = '';
		const cleanName = username.trim();
		if (!cleanName) {
			errorMsg = $t.errEnterName;
			return;
		}
		saveUsername(cleanName);
		saveRoomPassword(room.room_code, '');
		await goto(`/room/${room.room_code}`);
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

		<!-- Input Username (selalu tampil di atas) -->
		<div class="mb-5">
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

		{#if viewMode === 'menu'}
			<!-- 2 Pilihan Utama: Buat Room atau Gabung Room -->
			<div class="space-y-3">
				<button
					type="button"
					onclick={openCreateView}
					class="w-full text-left rounded-xl bg-gradient-to-br from-amber-500/20 to-amber-700/10 hover:from-amber-500/30 hover:to-amber-700/20 border border-amber-400/45 px-4 py-3.5 transition shadow cursor-pointer group"
				>
					<div class="flex items-center justify-between">
						<div>
							<div class="text-sm font-bold text-amber-300 group-hover:text-amber-200">{$t.menuCreateBtn}</div>
							<div class="text-[11px] text-zinc-300 mt-0.5">{$t.menuCreateDesc}</div>
						</div>
						<span class="text-amber-300 text-lg font-bold">→</span>
					</div>
				</button>

				<button
					type="button"
					onclick={openJoinView}
					class="w-full text-left rounded-xl bg-[#07120E] hover:bg-white/5 border border-white/15 hover:border-emerald-400/45 px-4 py-3.5 transition shadow cursor-pointer group"
				>
					<div class="flex items-center justify-between">
						<div>
							<div class="text-sm font-bold text-[#F4F4F0] group-hover:text-emerald-300">{$t.menuJoinBtn}</div>
							<div class="text-[11px] text-zinc-400 mt-0.5">{$t.menuJoinDesc}</div>
						</div>
						<span class="text-zinc-400 group-hover:text-emerald-300 text-lg font-bold">→</span>
					</div>
				</button>
			</div>
		{:else if viewMode === 'create'}
			<div class="mb-4">
				<button
					type="button"
					onclick={() => {
						errorMsg = '';
						viewMode = 'menu';
					}}
					class="text-xs font-semibold text-zinc-400 hover:text-amber-300 transition cursor-pointer"
				>
					{$t.backBtn}
				</button>
			</div>

			<!-- Target Poin Menang (Custom) -->
			<div class="mb-4">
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
			<div class="mb-4">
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
				class="mb-4 flex items-center justify-between gap-3 rounded-xl bg-[#07120E] border border-white/15 px-3.5 py-2.5 cursor-pointer hover:border-amber-400/40 transition select-none"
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

			<!-- Opsi Gunakan Password Room -->
			<label
				class="{usePassword ? 'mb-3' : 'mb-5'} flex items-center justify-between gap-3 rounded-xl bg-[#07120E] border border-white/15 px-3.5 py-2.5 cursor-pointer hover:border-amber-400/40 transition select-none"
			>
				<div class="min-w-0">
					<div class="text-xs font-semibold text-[#F4F4F0]">{$t.usePasswordLabel}</div>
					<div class="text-[11px] text-zinc-400 leading-snug">{$t.usePasswordHint}</div>
				</div>
				<input
					type="checkbox"
					bind:checked={usePassword}
					class="w-4 h-4 accent-amber-400 rounded shrink-0 cursor-pointer"
				/>
			</label>

			{#if usePassword}
				<!-- Password Room -->
				<div class="mb-5">
					<label for="create-password" class="block text-xs font-semibold uppercase tracking-wider text-zinc-400 mb-1.5">
						{$t.roomPasswordLabel}
					</label>
					<input
						id="create-password"
						type="password"
						inputmode="numeric"
						pattern="[0-9]*"
						maxlength={6}
						value={createPassword}
						oninput={(e) => {
							const clean = e.currentTarget.value.replace(/\D/g, '').slice(0, 6);
							e.currentTarget.value = clean;
							createPassword = clean;
						}}
						placeholder={$t.roomPasswordPlaceholder}
						class="w-full rounded-lg bg-[#07120E] border border-white/15 px-3.5 py-2.5 text-sm tracking-widest text-[#F4F4F0] placeholder-zinc-500 placeholder:tracking-normal focus:outline-none focus:border-amber-400"
					/>
				</div>
			{/if}

			<!-- Tombol Buat Room Baru -->
			<button
				type="button"
				disabled={creating}
				onclick={handleCreateRoom}
				class="w-full rounded-lg bg-gradient-to-b from-[#E5C158] to-[#B89027] hover:brightness-110 disabled:opacity-60 text-[#121814] font-bold text-sm py-2.5 px-4 transition shadow cursor-pointer"
			>
				{creating ? $t.creatingRoom : $t.createRoom}
			</button>
		{:else}
			<div class="mb-3 flex items-center justify-between">
				<button
					type="button"
					onclick={() => {
						errorMsg = '';
						viewMode = 'menu';
					}}
					class="text-xs font-semibold text-zinc-400 hover:text-amber-300 transition cursor-pointer"
				>
					{$t.backBtn}
				</button>
				{#if joinTab === 'list'}
					<button
						type="button"
						onclick={fetchAvailableRooms}
						disabled={loadingRooms}
						class="text-xs font-semibold text-emerald-300 hover:text-emerald-200 disabled:opacity-50 transition cursor-pointer"
					>
						↻ {$t.refreshRoomsBtn}
					</button>
				{/if}
			</div>

			<!-- 2 Pilihan Join: Via Kode atau Daftar Room -->
			<div class="grid grid-cols-2 gap-2 mb-4 p-1 rounded-xl bg-[#07120E] border border-white/10">
				<button
					type="button"
					onclick={() => {
						errorMsg = '';
						joinTab = 'code';
					}}
					class="py-2 rounded-lg text-xs font-bold transition cursor-pointer
					{joinTab === 'code'
						? 'bg-amber-400/20 text-amber-300 border border-amber-400/40'
						: 'text-zinc-400 hover:text-zinc-200'}"
				>
					{$t.joinViaCodeTab}
				</button>
				<button
					type="button"
					onclick={() => {
						errorMsg = '';
						joinTab = 'list';
						void fetchAvailableRooms();
					}}
					class="py-2 rounded-lg text-xs font-bold transition cursor-pointer
					{joinTab === 'list'
						? 'bg-amber-400/20 text-amber-300 border border-amber-400/40'
						: 'text-zinc-400 hover:text-zinc-200'}"
				>
					{$t.joinViaListTab}
				</button>
			</div>

			{#if joinTab === 'code'}
				<form onsubmit={handleJoinByCode} class="space-y-3">
					<div>
						<label for="room-code" class="block text-xs font-semibold uppercase tracking-wider text-zinc-400 mb-1.5">
							{$t.roomCodeLabel}
						</label>
						<input
							id="room-code"
							type="text"
							bind:value={roomCodeInput}
							placeholder={$t.roomCodePlaceholder}
							class="w-full rounded-lg bg-[#07120E] border border-white/15 px-3.5 py-2.5 text-sm uppercase tracking-wider text-[#F4F4F0] placeholder-zinc-500 focus:outline-none focus:border-amber-400"
						/>
					</div>
					<button
						type="submit"
						disabled={joining}
						class="w-full rounded-lg bg-gradient-to-b from-[#E5C158] to-[#B89027] hover:brightness-110 disabled:opacity-60 text-[#121814] font-bold text-sm py-2.5 px-4 transition shadow cursor-pointer"
					>
						{$t.join}
					</button>
				</form>
			{:else}
				<div class="space-y-2 max-h-64 overflow-y-auto pr-1">
					{#if loadingRooms}
						<div class="py-8 text-center text-xs text-zinc-400">{$t.loadingRooms}</div>
					{:else if availableRooms.length === 0}
						<div class="py-8 text-center text-xs text-zinc-400 rounded-xl bg-[#07120E] border border-white/10">
							{$t.noRoomsAvailable}
						</div>
					{:else}
						{#each availableRooms as r}
							<button
								type="button"
								onclick={() => handleSelectRoomFromList(r)}
								class="w-full text-left rounded-xl bg-[#07120E] hover:bg-white/5 border border-white/15 hover:border-amber-400/45 px-3.5 py-2.5 transition cursor-pointer"
							>
								<div class="flex items-center justify-between gap-2">
									<div class="flex items-center gap-2 min-w-0">
										<span class="font-display font-bold text-sm tracking-wider text-amber-300">{r.room_code}</span>
										<span class="text-xs text-zinc-300 truncate">• {r.host_name}</span>
									</div>
									<span class="text-xs font-bold tabular-nums text-emerald-300 shrink-0">
										{r.player_count}/{r.max_players}
									</span>
								</div>
								<div class="mt-1.5 flex flex-wrap items-center gap-1.5 text-[10px]">
									<span class="px-2 py-0.5 rounded-full bg-amber-500/15 border border-amber-400/30 text-amber-200 tabular-nums">
										{r.target_points} {$t.ptsLabel}
									</span>
									{#if r.has_password}
										<span class="px-2 py-0.5 rounded-full bg-red-500/15 border border-red-400/30 text-red-200">
											🔒 {$t.lockedBadge}
										</span>
									{:else}
										<span class="px-2 py-0.5 rounded-full bg-emerald-500/15 border border-emerald-400/30 text-emerald-200">
											{$t.openBadge}
										</span>
									{/if}
									{#if r.turn_time_limit_sec > 0}
										<span class="px-2 py-0.5 rounded-full bg-sky-500/15 border border-sky-400/30 text-sky-200 tabular-nums">
											⏱ {r.turn_time_limit_sec}s
										</span>
									{/if}
								</div>
							</button>
						{/each}
					{/if}
				</div>
			{/if}
		{/if}
	</div>
</main>
